package server 

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"slices"
	"cmp"
	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"yas/types"
	"yas/utils"
	"yas/dbops"
	"yas/shared"
)

func (s *Server) BaseHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(s.Metadata); err != nil {
		http.Error(w, "Backend server error", http.StatusInternalServerError)
	}
}

func (s *Server) FileInfoHandler(w http.ResponseWriter, r *http.Request) {
	req := struct {
		FileId uuid.UUID `json:"fileId"`
	}{}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	file, err := dbops.GetFileStatus(context.Background(), req.FileId)
	if err != nil {
		slog.Error("Error", "err", err)
		http.Error(w, "Backend server error", http.StatusInternalServerError)
		return
	}
	if err := json.NewEncoder(w).Encode(file); err != nil {
		slog.Error("Error", "err", err)
		http.Error(w, "Backend server error", http.StatusInternalServerError)
		return
	}
}

func (s *Server) StoreChunks(part io.Reader, id uuid.UUID, fileName string, chunkInfo *[]types.Chunk) (int, int64, error) {
	numChunks := 0
	var readErr error
	var m sync.Mutex
	g, ctx := errgroup.WithContext(context.Background())
	slog.Info("Starting chunk stores")
	loop: 
		for {
			select {
				case <- ctx.Done():
					break loop
				default:
			}
			buf := <-shared.BufPool 
			numBytes, err := io.ReadFull(part, buf)
			if err != io.EOF && err != io.ErrUnexpectedEOF && err != nil {
				slog.Error("Error", "err", err)
				shared.BufPool <- buf
				readErr = err
				break loop	
			}
			if numBytes == 0 {
				shared.BufPool <- buf
				break
			}
			chunkName := fmt.Sprintf("%v.%v", fileName, numChunks)
			chunkPath := fmt.Sprintf("%v/%v", shared.StoreManager.GetNextStore(), chunkName)
			b, n, i, p := buf, numBytes, numChunks, chunkPath 
			g.Go(func() error {
				slog.Info("Spawning write for", "chunk", i)
				return utils.WriteChunk(shared.BufPool, b, n, i, p, id, chunkInfo, &m) 
			})
			numChunks += 1
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				slog.Info("Reached end of input!")
				break
			}
		}

	fileSize := int64(0)
	if err := g.Wait(); err != nil{
		slog.Error("Error while writing chunk", "err", err)
		slog.Info("Cleaning up...")
		for _, chunk := range *chunkInfo {
			delErr := utils.DeleteChunk(chunk)
			if delErr != nil {err = fmt.Errorf("%v, %v", err, delErr)}
		}
		return numChunks, fileSize, err
	}
	if readErr != nil {
		return numChunks, fileSize, readErr
	}
	for _, x := range *chunkInfo {
		fileSize += int64(x.ChunkSize)
	}
	return numChunks, fileSize, nil 
}

func (s *Server) RetrieveChunks(w http.ResponseWriter, filename string, chunkInfo *[]types.Chunk) {
	numChunks := len(*chunkInfo)
	queue := make(chan chan []byte, s.ConcurrencyConfig.MaxDownloadConcurrencyPerFile)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error {
		defer close(queue)
		for i := range numChunks {
			res := make(chan []byte, 1)
			select {
				case queue <- res:
				case <- ctx.Done():
					return ctx.Err()
			}
			g.Go(func() error { 
				defer close(res)
				return utils.ReadChunk(ctx, res, (*chunkInfo)[i]) 
			})
		}
		return nil
	})
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%v", filename))
	for res := range(queue) {
		data, ok := <- res
		if !ok {
			break
		}
		if _, err := w.Write(data); err != nil {
			return
		}
	}
	if err := g.Wait(); err != nil{
		http.Error(w, "Stream disconnected", http.StatusInternalServerError)
		return
	}
}

func (s *Server) UploadHandler(w http.ResponseWriter, r *http.Request) {
	reader, err := r.MultipartReader()
	if err != nil {
		http.Error(w, "Failed to read multipart", http.StatusBadRequest)
		slog.Error("Error", "err", err)
		return
	}
	var overwrite bool
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			http.Error(w, "Failed to read part", http.StatusBadRequest)
			return
		}
		switch part.FormName() {
			case "overwrite":
				buf := new(strings.Builder)
				_, err := io.Copy(buf, part)
				if err != nil {
					http.Error(w, "Error while reading flag", http.StatusInternalServerError)
					return
				}
				res, err := strconv.ParseBool(buf.String())
				if err != nil {
					http.Error(w, "Error while parsing flag", http.StatusBadRequest)
					return
				}
				overwrite = res
			case "file":
				slog.Info("Reading part", "filename", part.FileName())
				id, err := dbops.CheckFileExists(context.Background(), part.FileName())			
				if err != nil {
					slog.Error("Error", "err", err)
					http.Error(w, "Backend server error", http.StatusInternalServerError)
					return
				}
				if id != uuid.Nil && !overwrite{
					http.Error(w, "File already exists!", http.StatusBadRequest)
					return
				}
				if id == uuid.Nil {
					id, err = dbops.InitializeFile(context.Background(), part.FileName())
					if err != nil {
						slog.Error("Error", "err", err)
						http.Error(w, "Error while initializing file", http.StatusBadRequest)
						return
					}
				}
				oldChunkInfo := []types.Chunk{}
				dbops.RetrieveChunkRecords(context.Background(), id, &oldChunkInfo)
				chunkInfo := []types.Chunk{}
				numChunks, fileSize, err := s.StoreChunks(part, id, part.FileName(), &chunkInfo)
				if err != nil {
					slog.Error("Error", "err", err)
					http.Error(w, "Error while storing chunks", http.StatusInternalServerError)
					return
				}
				err = dbops.AddChunkRecords(context.Background(), &chunkInfo)
				if err != nil {
					slog.Error("Error", "err", err)
					http.Error(w, "Error while adding chunk records to db", http.StatusInternalServerError)
					return
				}
				err = dbops.UpdateFileStatus(context.Background(), id, "complete", fileSize, numChunks)
				if err != nil {
					slog.Error("Error", "err", err)
					http.Error(w, "Error while updating file status", http.StatusInternalServerError)
					return
				}
				slog.Info("Chunk counts", "previous", len(oldChunkInfo), "new", len(chunkInfo))
				slices.SortFunc(oldChunkInfo, func(a, b types.Chunk) int { return cmp.Compare(a.ChunkIndex, b.ChunkIndex) })
				slices.SortFunc(chunkInfo, func(a, b types.Chunk) int { return cmp.Compare(a.ChunkIndex, b.ChunkIndex) })
				for i:=0;i<len(oldChunkInfo);i++{
					if i >= len(chunkInfo) {
						utils.DeleteChunk(oldChunkInfo[i])
					} else if oldChunkInfo[i].StoreLoc != chunkInfo[i].StoreLoc {
						utils.DeleteChunk(oldChunkInfo[i])
					}
				}
				
			}
	}
	fmt.Fprintf(w, "Successfully uploaded file!")
}

func (s *Server) DownloadHandler(w http.ResponseWriter, r *http.Request) {
	req := struct {
		FileId uuid.UUID `json:"fileId"`
	}{}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	file, err := dbops.GetFileStatus(context.Background(), req.FileId)
	if err != nil {
		slog.Error("Error", "err", err)
		http.Error(w, "Backend server error", http.StatusInternalServerError)
		return
	}
	var chunkInfo []types.Chunk
	err = dbops.RetrieveChunkRecords(context.Background(), file.FileId, &chunkInfo)
	if err != nil {
		slog.Error("Error", "err", err)
		http.Error(w, "Backend server error", http.StatusInternalServerError)
		return
	}
	s.RetrieveChunks(w, file.Name, &chunkInfo)
}
