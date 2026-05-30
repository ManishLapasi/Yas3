package main

import (
	"bytes"
	"testing"
)

func BenchmarkStoreChunk(b *testing.B) {
	data := bytes.Repeat([]byte("x"), 1000<<20)
	s := &Server{config: Config{Store: b.TempDir(), Chunksize: 10, MaxConcurrency: 4}}

	b.ResetTimer()
	b.SetBytes(int64(len(data)))

	for b.Loop(){
		r := bytes.NewReader(data)
		if _, err := s.storeChunks(r, "bench"); err != nil {
			b.Fatal(err)
		}
	}
}
