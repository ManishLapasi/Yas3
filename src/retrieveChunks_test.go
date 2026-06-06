package main

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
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
	return len(p), nil
}

func BenchmarkRetrieveChunk(b *testing.B) {
	dir := b.TempDir()
	const numChunks = 12
	const chunkBytes = 64 << 10

	chunks := make([]Chunk, numChunks)
	for i:= range(numChunks) {
		body := bytes.Repeat([]byte{byte('A'+i)}, chunkBytes)
		path := filepath.Join(dir, fmt.Sprintf("%v.%v", "chunk", i))
		if err := os.WriteFile(path, body, 0o600); err != nil {
			b.Fatal(fmt.Errorf("Error while setting up benchmark - %v", err))
		}
		chunks[i] = Chunk{ChunkIndex: i, ChunkSize: chunkBytes, StoreLoc: path}
	}

	s := &Server{config: Config{Store: b.TempDir(), Chunksize: 10, MaxUploadConcurrency: 1, MaxDownloadConcurrencyPerFile: 1}}
	b.SetBytes(int64(numChunks)*chunkBytes)
	b.ResetTimer()
	for b.Loop() {
		s.retrieveChunks(&fakeWriter{}, "chunk", &chunks)
	}
}
