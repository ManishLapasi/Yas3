package main

import (
	"testing"
	"io"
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
	s := &Server{config: Config{Store: b.TempDir(), Chunksize: 10, MaxUploadConcurrency: 1, MaxDownloadConcurrencyPerFile: 1}}

	b.ResetTimer()
	b.SetBytes(int64(size))

	for b.Loop(){
		r := &fakeReader{remaining: size}
		if _, err := s.storeChunks(r, "bench", true); err != nil {
			b.Fatal(err)
		}
	}
}
