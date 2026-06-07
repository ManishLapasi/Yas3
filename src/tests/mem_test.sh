#!/bin/bash

snap() { grep -E 'pgpgout|pswpout|allocstall|pgsteal' /proc/vmstat; }

echo "Non mem-constrained test"

#snap > before.txt
#go test -bench=BenchmarkStoreChunk -benchmem -count=3
#snap > after.txt
#paste before.txt after.txt | awk '{print $1, $(NF)-$2}'
#echo "Overall mem-constrained test"

snap > before.txt
systemd-run --scope -p MemoryMax=2G go test -bench=BenchmarkStoreChunk -benchmem -memprofile=mem.out
snap > after.txt
#go tool pprof -alloc_space mem.out
paste before.txt after.txt | awk '{print $1, $(NF)-$2}'

echo "Go runtime mem-constrained test"

snap > before.txt
systemd-run --scope -p MemoryMax=2G -E GOGC=75 go test -bench=BenchmarkStoreChunk -benchmem -memprofile=mem.out
systemd-run --scope -p MemoryMax=2G -E GOGC=100 go test -bench=BenchmarkStoreChunk -benchmem -memprofile=mem.out
systemd-run --scope -p MemoryMax=2G -E GOGC=25 go test -bench=BenchmarkStoreChunk -benchmem -memprofile=mem.out
systemd-run --scope -p MemoryMax=2G -E GOGC=200 go test -bench=BenchmarkStoreChunk -benchmem -memprofile=mem.out
snap > after.txt
#go tool pprof -alloc_space mem.out
paste before.txt after.txt | awk '{print $1, $(NF)-$2}'
