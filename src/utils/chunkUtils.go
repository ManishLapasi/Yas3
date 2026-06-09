package utils 

import (
	"context"
	"errors"
	"log/slog"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"github.com/cespare/xxhash"
	"github.com/google/uuid"
	"yas3/types"
)

func WriteChunk(bufPool chan[]byte, buf []byte, numBytes int, index int, chunkPath string, fileId uuid.UUID, chunkInfo *[]types.Chunk, mu *sync.Mutex) error {
	slog.Info("Starting chunk", "index", index, "location", chunkPath)
	defer func() { bufPool <- buf}()
	dir := filepath.Dir(chunkPath)

	err := os.MkdirAll(dir, 0755)
	if err != nil {
		slog.Error("Error", "err", err)
		return err
	}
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
	*chunkInfo = append(*chunkInfo, types.Chunk{
		FileId: fileId,
		ChunkIndex: index,
		ChunkSize: numBytes,
		StoreLoc: chunkPath,
		Checksum: checksum,
	})
	mu.Unlock()
	return nil
}

func ReadChunk(ctx context.Context, cache chan[]byte, chunk types.Chunk) error {
	slog.Info("Starting chunk", "index ", chunk.ChunkIndex, "location", chunk.StoreLoc)
	file, err := os.Open(chunk.StoreLoc)
	if err != nil {
		slog.Error("Error", "err", err)
		return fmt.Errorf("Error while reading chunk")
	} else {
		slog.Info("file read successfully")
	}
	defer file.Close()
	buf := make([]byte, chunk.ChunkSize)
	bytesRead, err := file.Read(buf)
	if err != nil && err != io.EOF {
		slog.Error("Error", "err", err)
		return fmt.Errorf("Unexpected error while reading chunk")
	}
	slog.Info("Bytes read", "expected", chunk.ChunkSize, "read", bytesRead)
	buf = buf[:bytesRead]
	if chunk.Checksum != xxhash.Sum64(buf) {
		return fmt.Errorf("Checksum mismatch when reading chunk %v", chunk.ChunkIndex)
	}
	select {
		case cache <- buf:
			return nil
		case <- ctx.Done():
			return ctx.Err()
	}
}

func DeleteChunk(chunk types.Chunk) error {
	slog.Info("Deleting chunk", "index", chunk.ChunkIndex, "location", chunk.StoreLoc)
	err := os.Remove(chunk.StoreLoc)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			slog.Info("File never written to disk, nothing to do")
		} else {
			return fmt.Errorf("Error while deleting file %v", err)
		}
	}
	return nil
}
