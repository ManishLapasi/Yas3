#!/bin/bash

dd if=/dev/urandom of=test.bin bs=1M count=1000
curl -X POST localhost:8090/upload -F "file=@test.bin"

cat ../store/test.bin.* > reassembled.bin
diff test.bin reassembled.bin && echo "MATCH"
