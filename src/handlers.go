package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"golang.org/x/sync/errgroup"
)

func (s *Server) baseHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(s.metadata); err != nil {
		http.Error(w, "Backend server error", http.StatusInternalServerError)
	}
}

func (s *Server) storeChunks(part io.Reader, fileName string) (int, error) {
	numChunks := 0
	chunkSize := s.config.Chunksize << 20
	bufPool := make(chan []byte, s.config.MaxConcurrency)
	for range s.config.MaxConcurrency {
		bufPool <- make([]byte, chunkSize)
	}
	var readErr error
	g, ctx := errgroup.WithContext(context.Background())
	loop: 
		for {
			select {
				case <- ctx.Done():
					break loop
				default:
			}
			buf := <-bufPool 
			n, err := io.ReadFull(part, buf)
			if err != io.EOF && err != io.ErrUnexpectedEOF && err != nil {
				fmt.Printf("%v\n", err)
				bufPool <- buf
				readErr = err
				break loop	
			}
			if n == 0 {
				bufPool <- buf
				break
			}
			chunkPath := fmt.Sprintf("%v/%v.%v", s.config.Store, fileName, numChunks)
			b, nn, c := buf, n, chunkPath
			g.Go(func() error {
				defer func() { bufPool <- b}() 
				chunk, err := os.Create(c)
				if err != nil {
					return err
				}
				defer chunk.Close()
				_, err = chunk.Write(b[:nn])
				if err != nil {
					return err
				}
				return nil
			})
			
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
