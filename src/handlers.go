package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
)

func (s *Server) baseHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(s.metadata); err != nil {
		http.Error(w, "Backend server error", http.StatusInternalServerError)
	}
}

func (s *Server) storeChunks(part io.Reader, fileName string) (int, error) {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var Err error = nil
	numChunks := 0
	chunkSize := s.config.Chunksize << 20
	pool := sync.Pool{New: func() any { return make([]byte, chunkSize) }}
	sem := make(chan struct{}, s.config.MaxConcurrency)
	for {
		sem <- struct{}{}
		buf := pool.Get().([]byte) 
		n, err := io.ReadFull(part, buf)
		if err != io.EOF && err != io.ErrUnexpectedEOF && err != nil {
			fmt.Printf("%v\n", err)
			return numChunks, err
		}
		if n == 0 {
			break
		}
		chunkPath := fmt.Sprintf("%v/%v.%v", s.config.Store, fileName, numChunks)
		wg.Add(1)
		go func(chunkPath string, buf []byte, n int) {
			defer wg.Done()
			defer func() { <-sem }()
			defer pool.Put(buf)
			chunk, err := os.Create(chunkPath)
			if err != nil {
				mu.Lock()
				if Err == nil { Err = err }
				mu.Unlock()
				return
			} else {
				fmt.Printf("Successfully created destination chunk %v\n", chunkPath)
			}
			defer chunk.Close()
			_, err = chunk.Write(buf[:n])
			if err != nil {
				mu.Lock()
				if Err == nil { Err = err }
				mu.Unlock()
				return
			}
		}(chunkPath, buf, n)
		numChunks += 1
		
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			fmt.Println("Reached end of input!")
			break
		}
	}
	wg.Wait()
	if Err != nil {
		return numChunks, Err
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
