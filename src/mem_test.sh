#!/bin/bash

snap() { grep -E 'pgpgout|pswpout|allocstall|pgsteal' /proc/vmstat; }

echo "Non mem-constrained test"

snap() { grep -E 'pgpgout|pswpout|allocstall|pgsteal' /proc/vmstat; }
snap > before.txt
go test -bench=BenchmarkStoreChunk -benchmem -count=3
snap > after.txt
paste before.txt after.txt | awk '{print $1, $(NF)-$2}'

echo "Overall mem-constrained test"

snap > before.txt
systemd-run --scope -p MemoryMax=512M go test -bench=BenchmarkStoreChunk -benchmem -count=3
snap > after.txt
paste before.txt after.txt | awk '{print $1, $(NF)-$2}'

echo "Go runtime mem-constrained test"

snap > before.txt
systemd-run --scope -p MemoryMax=512M -E GOMEMLIMIT=200MiB go test -bench=BenchmarkStoreChunk -benchmem -count=3
snap > after.txt
paste before.txt after.txt | awk '{print $1, $(NF)-$2}'
