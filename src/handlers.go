package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"
)

func (s *Server) baseHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(s.metadata); err != nil {
		http.Error(w, "Backend server error", http.StatusInternalServerError)
	}
}

func (s *Server) fileInfoHandler(w http.ResponseWriter, r *http.Request) {
	req := struct {
		FileId uuid.UUID `json:"fileId"`
	}{}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	file, err := getFileStatus(context.Background(), req.FileId)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "Backend server error", http.StatusInternalServerError)
		return
	}
	if err := json.NewEncoder(w).Encode(file); err != nil {
		fmt.Println(err)
		http.Error(w, "Backend server error", http.StatusInternalServerError)
		return
	}
}

func (s *Server) storeChunks(part io.Reader, id uuid.UUID, fileName string) (*[]Chunk, int, int64, error) {
	numChunks := 0
	var readErr error
	var chunkInfo []Chunk
	var m sync.Mutex
	g, ctx := errgroup.WithContext(context.Background())
	fmt.Println("Starting chunk stores")
	loop: 
		for {
			select {
				case <- ctx.Done():
					break loop
				default:
			}
			buf := <-bufPool 
			numBytes, err := io.ReadFull(part, buf)
			if err != io.EOF && err != io.ErrUnexpectedEOF && err != nil {
				fmt.Printf("%v\n", err)
				bufPool <- buf
				readErr = err
				break loop	
			}
			if numBytes == 0 {
				bufPool <- buf
				break
			}
			chunkName := fmt.Sprintf("%v.%v", fileName, numChunks)
			chunkPath := fmt.Sprintf("%v/%v", s.config.Store, chunkName)
			b, n, i, p, c := buf, numBytes, numChunks, chunkPath, chunkName
			g.Go(func() error {
				fmt.Printf("Spawning write for chunk %v\n", i)
				return s.writeChunk(bufPool, b, n, i, p, c, id, &chunkInfo, &m) 
			})
			numChunks += 1
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				fmt.Println("Reached end of input!")
				break
			}
		}

	fileSize := int64(0)
	for _, x := range chunkInfo {
		fileSize += int64(x.ChunkSize)
	}
	if err := g.Wait(); err != nil{
		return &chunkInfo, numChunks, fileSize, err
	}
	if readErr != nil {
		return &chunkInfo, numChunks, fileSize, readErr
	}

	return &chunkInfo, numChunks, fileSize, nil 
}

func (s *Server) retrieveChunks(w http.ResponseWriter, filename string, chunkInfo *[]Chunk) {
	numChunks := len(*chunkInfo)
	queue := make(chan chan []byte, s.config.MaxDownloadConcurrencyPerFile)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(s.config.MaxDownloadConcurrencyPerFile + 1)
	g.Go(func() error {
		defer close(queue)
		for i := 0; i < numChunks; i++ {
			res := make(chan []byte, 1)
			select {
				case queue <- res:
				case <- ctx.Done():
					return ctx.Err()
			}
			g.Go(func() error { 
				defer close(res)
				return s.readChunk(ctx, res, (*chunkInfo)[i]) 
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

func (s *Server) uploadHandler(w http.ResponseWriter, r *http.Request) {
	reader, err := r.MultipartReader()
	if err != nil {
		http.Error(w, "Failed to read multipart", http.StatusBadRequest)
		fmt.Printf("%v\n", err)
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
				fmt.Printf("Reading part %v\n", part.FileName())
				if !overwrite{
					exists, err := checkFileExists(context.Background(), part.FileName())			
					if err != nil {
						errString := "Backend server error"
						http.Error(w, errString, http.StatusInternalServerError)
						return
					}
					if exists {
						errString := fmt.Sprintf("File already exists!")
						http.Error(w, errString, http.StatusBadRequest)
						return
					}
				}
				id, err := initializeFile(context.Background(), part.FileName())
				if err != nil {
					errString := fmt.Sprintf("Error while initializing file")
					http.Error(w, errString, http.StatusBadRequest)
					return
				}
				chunkInfo, numChunks, fileSize, err := s.storeChunks(part, id, part.FileName())
				if err != nil {
					errString := fmt.Sprintf("Error while storing - %v", err)
					http.Error(w, errString, http.StatusInternalServerError)
					return
				}
				err = addChunkRecords(context.Background(), chunkInfo)
				if err != nil {
					errString := fmt.Sprintf("Error while adding chunk records to db - %v", err)
					http.Error(w, errString, http.StatusInternalServerError)
					return
				}
				err = updateFileStatus(context.Background(), id, "complete", fileSize, numChunks)
				if err != nil {
					errString := fmt.Sprintf("Error while updating file status - %v", err)
					http.Error(w, errString, http.StatusInternalServerError)
					return
				}
			}
	}
	fmt.Fprintf(w, "Successfully uploaded file!")
}

func (s *Server) downloadHandler(w http.ResponseWriter, r *http.Request) {
	req := struct {
		FileId uuid.UUID `json:"fileId"`
	}{}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	file, err := getFileStatus(context.Background(), req.FileId)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "Backend server error", http.StatusInternalServerError)
		return
	}
	var chunkInfo []Chunk
	err = retrieveChunkRecords(context.Background(), file.FileId, &chunkInfo)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "Backend server error", http.StatusInternalServerError)
		return
	}
	s.retrieveChunks(w, file.Name, &chunkInfo)
}
