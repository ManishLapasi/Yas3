package main

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"yas3/types"
	"yas3/server"
)

type fakeWriter struct {
	hdr http.Header
}

func (w *fakeWriter) Header() http.Header {
	if w.hdr == nil {
		w.hdr = make(http.Header)
	}
	return w.hdr
}

func (w *fakeWriter) WriteHeader(int) {}
func (w *fakeWriter) Write(p []byte) (int, error) {
	time.Sleep(20*time.Millisecond)
	return len(p), nil
}

func BenchmarkRetrieveChunk(b *testing.B) {
	dir := b.TempDir()
	const numChunks = 12
	const chunkSize = 10
	const chunkBytes = chunkSize << 20

	chunks := make([]types.Chunk, numChunks)
	for i:= range(numChunks) {
		body := bytes.Repeat([]byte{byte('A'+i)}, chunkBytes)
		path := filepath.Join(dir, fmt.Sprintf("%v.%v", "chunk", i))
		if err := os.WriteFile(path, body, 0o600); err != nil {
			b.Fatal(fmt.Errorf("Error while setting up benchmark - %v", err))
		}
		chunks[i] = types.Chunk{ChunkIndex: i, ChunkSize: chunkBytes, StoreLoc: path}
	}
	s := &server.Server{
	Config: types.Config{
		Chunksize: chunkSize,
	},
	ConcurrencyConfig: types.ConcurrencyConfig{
		MaxUploadConcurrency: 5,
		MaxDownloadConcurrencyPerFile: 10,
	}}

	b.SetBytes(int64(numChunks)*chunkBytes)
	b.ResetTimer()
	for b.Loop() {
		s.RetrieveChunks(&fakeWriter{}, "chunk", &chunks)
	}
}
