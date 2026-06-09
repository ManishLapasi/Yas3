package server

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"sync"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"yas3/dbops"
	"yas3/shared"
	"yas3/types"
	"yas3/utils"
	"yas3/yas3pipe"
)

func (s *Server) BaseHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(s.Metadata); err != nil {
		http.Error(w, "Backend server error", http.StatusInternalServerError)
	}
}

func (s *Server) HeadHandler(w http.ResponseWriter, r *http.Request) {
	bucket, object := utils.GetBucketAndKey(r.URL.Path)
	if bucket == "" {
		slog.Info("No bucket specified, listing all buckets")
		_, err := dbops.GetBuckets(context.Background())
		if err != nil {
			slog.Error("Error", "err", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		return
	}
	if object == "" {
		_, err := dbops.ListObjects(context.Background(), bucket)
		if err != nil {
			slog.Error("Error", "err", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
	file, err := dbops.GetObjectStatus(context.Background(), bucket, object)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
    w.Header().Set("Content-Length", strconv.FormatInt(file.Size, 10))
    w.Header().Set("Content-Type", "application/octet-stream")
    w.Header().Set("ETag", "randometag")
    w.Header().Set("Last-Modified", file.CreatedAt.UTC().Format(http.TimeFormat))
    w.WriteHeader(http.StatusOK)
}

func (s *Server) ListHandler(w http.ResponseWriter, r *http.Request) {
	bucket, object := utils.GetBucketAndKey(r.URL.Path)
	if bucket == "" {
		slog.Info("No bucket specified, listing all buckets")
		buckets, err := dbops.GetBuckets(context.Background())
		if err != nil {
			slog.Error("Error", "err", err)
			http.Error(w, "Backend server error", http.StatusInternalServerError)
			return
		}
		switch s.Config.Mode {
			case "s3":
				if err := yas3pipe.EncodeBucketsResponse(w, buckets); err != nil {
					slog.Error("Error", "err", err)
					//http.Error(w, "Backend server error", http.StatusInternalServerError)
					return
				}
			default:
				if err := json.NewEncoder(w).Encode(buckets); err != nil {
					slog.Error("Error", "err", err)
					http.Error(w, "Backend server error", http.StatusInternalServerError)
					return
				}
			}
		return
	}
	if object == "" {
		q := r.URL.Query()
		prefix := q.Get("prefix")
		delimiter := q.Get("delimiter")
		files, err := dbops.ListObjectsWithPrefix(context.Background(), bucket, prefix)
		if err != nil {
			slog.Error("Error", "err", err)
			http.Error(w, "Backend server error", http.StatusInternalServerError)
			return
		}
		switch s.Config.Mode {
			case "s3":
				if err := yas3pipe.EncodeObjectsResponse(w, files, bucket, prefix, delimiter); err != nil {
					slog.Error("Error", "err", err)
					//http.Error(w, "Backend server error", http.StatusInternalServerError)
					return
				}
			default:
				if err := json.NewEncoder(w).Encode(files); err != nil {
					slog.Error("Error", "err", err)
					http.Error(w, "Backend server error", http.StatusInternalServerError)
					return
				}
			}
		return
	}
	file, err := dbops.GetObjectStatus(context.Background(), bucket, object)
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
	slog.Info("file info", "file", file)
	slog.Info("chunk info", "chunks", chunkInfo)
    w.Header().Set("Content-Type", "application/octet-stream")
    w.Header().Set("Content-Length", strconv.FormatInt(file.Size, 10))
    w.Header().Set("ETag", "whatever")
    w.Header().Set("Last-Modified", file.CreatedAt.UTC().Format(http.TimeFormat))
    w.WriteHeader(http.StatusOK)
	s.RetrieveChunks(w, object, &chunkInfo)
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
	bucket, object := utils.GetBucketAndKey(r.URL.Path)
	if bucket == "" {
		slog.Error("Error", "err", "Empty bucket name")
		http.Error(w, "Empty bucket specified", http.StatusBadRequest)
		return
	}
	if object == "" {
		err := dbops.InitializeBucket(context.Background(), bucket)
		if err != nil {
			slog.Error("Error", "err", err)
			http.Error(w, "Backend server error", http.StatusInternalServerError)
			return
		}
		switch s.Config.Mode {
			case types.S3Mode:
				yas3pipe.EncodeCreateBucketsResponse(w, bucket)
			case types.DefaultMode:
				if err := json.NewEncoder(w).Encode(bucket); err != nil {
					slog.Error("Error", "err", err)
					http.Error(w, "Backend server error", http.StatusInternalServerError)
				}
		}
		return
	}
	slog.Info("Reading object", "bucket", bucket, "object", object)
	file, err := dbops.GetObjectStatus(context.Background(), bucket, object)			
	if err != nil {
		slog.Error("Error", "err", err)
		http.Error(w, "Backend server error", http.StatusInternalServerError)
		return
	}
	if file.FileId == uuid.Nil {
		file, err = dbops.InitializeObject(context.Background(), bucket, object)
		if err != nil {
			slog.Error("Error", "err", err)
			http.Error(w, "Error while initializing file", http.StatusBadRequest)
			return
		}
	}
	oldChunkInfo := []types.Chunk{}
	dbops.RetrieveChunkRecords(context.Background(), file.FileId, &oldChunkInfo)
	chunkInfo := []types.Chunk{}
	numChunks, fileSize, err := s.StoreChunks(r.Body, file.FileId, file.Name, &chunkInfo)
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
	err = dbops.UpdateObjectStatus(context.Background(), file.FileId, "complete", fileSize, numChunks)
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
	fmt.Fprintf(w, "Successfully uploaded file!")
}
