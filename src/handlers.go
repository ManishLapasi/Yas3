package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"

	"golang.org/x/sync/errgroup"
)

func (s *Server) baseHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(s.metadata); err != nil {
		http.Error(w, "Backend server error", http.StatusInternalServerError)
	}
}

func (s *Server) storeChunks(part io.Reader, fileName string) (int, error) {
	id, err := initializeFile(context.Background(), fileName)
	if err != nil {
		return 0, err
	}
	numChunks := 0
	chunkSize := s.config.Chunksize << 20
	bufPool := make(chan []byte, s.config.MaxConcurrency)
	for range s.config.MaxConcurrency {
		bufPool <- make([]byte, chunkSize)
	}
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
			b, n, i, p, c, f := buf, numBytes, numChunks, chunkPath, chunkName, fileName 
			g.Go(func() error { return s.writeChunk(bufPool, b, n, i, p, c, f, &chunkInfo, &m) })
			numChunks += 1
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				fmt.Println("Reached end of input!")
				break
			}
		}
	if err := g.Wait(); err != nil{
		return numChunks, err
	}
	if readErr != nil {
		return numChunks, readErr
	}
	err = addChunks(context.Background(), id, &chunkInfo)
	if err != nil {
		return numChunks, err
	}
	fileSize := int64(0)
	for _, x := range chunkInfo {
		fileSize += int64(x.chunksize)
	}
	err = updateFileStatus(context.Background(), id, "complete", fileSize, numChunks)
	if err != nil {
		return numChunks, err
	}
	return numChunks, nil
}

func (s *Server) storeHandler(w http.ResponseWriter, r *http.Request) {
	reader, err := r.MultipartReader()
	if err != nil {
		http.Error(w, "Failed to read multipart", http.StatusBadRequest)
		fmt.Printf("%v\n", err)
		return
	}
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			http.Error(w, "Failed to read part", http.StatusBadRequest)
			return
		}
		fmt.Printf("Reading part %v\n", part.FileName())
		_, err = s.storeChunks(part, part.FileName())
		if err != nil {
			errString := fmt.Sprintf("Error while storing %v", err)
			http.Error(w, errString, http.StatusInternalServerError)
			return
		}
	}
	fmt.Fprintf(w, "Successfully uploaded file!")
}
