package main

import (
	"fmt"
	"io"
	"os"
	"sync"

	"github.com/cespare/xxhash"
)

func (s *Server) writeChunk (bufPool chan[]byte, buf []byte, numBytes int, index int, chunkPath string, chunkName string, fileName string, chunkInfo *[]Chunk, mu *sync.Mutex) error {
	fmt.Printf("Starting chunk %v\n", index)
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
		filename: fileName,
		chunkindex: index,
		chunkpath: chunkPath,
		chunkname: chunkName,
		chunksize: numBytes,
		checksum: checksum,
	})
	mu.Unlock()
	return nil
}
