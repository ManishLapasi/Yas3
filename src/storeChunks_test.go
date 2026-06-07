package main

import (
	"io"
	"testing"
	"sync/atomic"
	"github.com/google/uuid"
)

type fakeReader struct {
	remaining int
}

func (r *fakeReader) Read(p []byte) (int, error) {
	if r.remaining <= 0 {
		return 0, io.EOF
	}
	n := len(p)
	if n > r.remaining {
		n = r.remaining
	}
	for i := 0; i < n; i++ {
		p[i] = 'x'
	}
	r.remaining -= n
	return n, nil
}

func BenchmarkStoreChunk(b *testing.B) {
	const size = 1000<<20
	s := &Server{
	config: Config{
		Chunksize: 10,
	},
	concurrencyConfig: ConcurrencyConfig{
		MaxUploadConcurrency: 5,
		MaxDownloadConcurrencyPerFile: 1,
	}}
	storeManager = StoreManager{
		stores: []string{b.TempDir()},
		counter: atomic.Int64{},
	}
	b.ResetTimer()
	b.SetBytes(int64(size))
	bufPool = make(chan []byte, s.concurrencyConfig.MaxUploadConcurrency)
	for range s.concurrencyConfig.MaxUploadConcurrency {
		bufPool <- make([]byte, s.config.Chunksize << 20)
	}

	for b.Loop(){
		r := &fakeReader{remaining: size}
		if _, _, _, err := s.storeChunks(r, uuid.Nil, "bench"); err != nil {
			b.Fatal(err)
		}
	}
}
