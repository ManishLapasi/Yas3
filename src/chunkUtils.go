package main

import (
	"fmt"
	"io"
	"os"
	"sync"
	"context"
	"github.com/cespare/xxhash"
	"github.com/google/uuid"
)

func (s *Server) writeChunk(bufPool chan[]byte, buf []byte, numBytes int, index int, chunkPath string, chunkName string, fileId uuid.UUID, chunkInfo *[]Chunk, mu *sync.Mutex) error {
	fmt.Printf("Starting chunk %v, will be in store %v\n", index, chunkPath)
	defer func() { bufPool <- buf}() 
	chunk, err := os.Create(chunkPath)
	if err != nil {
		return err
	}
	defer chunk.Close()
	h := xxhash.New()
	mw := io.MultiWriter(chunk, h)
	if _, err := mw.Write(buf[:numBytes]); err != nil {
		return err
	}
	checksum := h.Sum64()
	mu.Lock()
	*chunkInfo = append(*chunkInfo, Chunk{
		FileId: fileId,
		ChunkIndex: index,
		ChunkSize: numBytes,
		StoreLoc: chunkPath,
		Checksum: checksum,
	})
	mu.Unlock()
	return nil
}

func (s *Server) readChunk(ctx context.Context, cache chan[]byte, chunk Chunk) error {
	fmt.Printf("Starting chunk %v at %v\n", chunk.ChunkIndex, chunk.StoreLoc)
	file, err := os.Open(chunk.StoreLoc)
	if err != nil {
		fmt.Printf("%v\n", err)
		return fmt.Errorf("Error while reading chunk")
	} else {
		fmt.Println("file read successfully")
	}
	defer file.Close()
	buf := make([]byte, s.config.Chunksize << 20)
	bytesRead, err := file.Read(buf)
	if err != nil && err != io.EOF {
		fmt.Printf("%v", err)
		return fmt.Errorf("Unexpected error while reading chunk")
	}
	fmt.Printf("Expected: %v Read: %v\n", chunk.ChunkSize, bytesRead)
	if bytesRead != chunk.ChunkSize {
		fmt.Printf("%v", err)
		return fmt.Errorf("Unexpected number of bytes read - possible data corruption")
	}
	buf = buf[:bytesRead]
	select {
		case cache <- buf:
			return nil
		case <- ctx.Done():
			return ctx.Err()
	}
}
