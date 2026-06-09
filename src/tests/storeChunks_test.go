package main

import (
	"io"
	"testing"
	"sync/atomic"
	"github.com/google/uuid"

	"yas3/types"
	"yas3/server"
	"yas3/shared"
)

type fakeReader struct {
	remaining int
}

func (r *fakeReader) Read(p []byte) (int, error) {
	if r.remaining <= 0 {
		return 0, io.EOF
	}
	n := min(len(p), r.remaining)
	for i := range(n) {
		p[i] = 'x'
	}
	r.remaining -= n
	return n, nil
}

func BenchmarkStoreChunk(b *testing.B) {
	const size = 1000<<20
	s := &server.Server{
	Config: types.Config{
		Chunksize: 10,
	},
	ConcurrencyConfig: types.ConcurrencyConfig{
		MaxUploadConcurrency: 5,
		MaxDownloadConcurrencyPerFile: 1,
	}}
	shared.StoreManager = types.StoreManager{
		Stores: []string{b.TempDir()},
		Seed: atomic.Int64{},
	}
	b.ResetTimer()
	b.SetBytes(int64(size))
	shared.BufPool = make(chan []byte, s.ConcurrencyConfig.MaxUploadConcurrency)
	for range s.ConcurrencyConfig.MaxUploadConcurrency {
		shared.BufPool <- make([]byte, s.Config.Chunksize << 20)
	}

	for b.Loop(){
		r := &fakeReader{remaining: size}
		var chunkInfo []types.Chunk
		if _, _, err := s.StoreChunks(r, uuid.Nil, "bench", &chunkInfo); err != nil {
			b.Fatal(err)
		}
	}
}
