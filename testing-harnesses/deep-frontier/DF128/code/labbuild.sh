#!/bin/bash
# labbuild.sh SRC.go LABEL: instrumented binary $S/bin/zeros3-LABEL
mkdir -p $S/lab-$2 && cp go.mod $S/lab-$2/ && python3 -I testing-harnesses/deep-frontier/DF128/code/lab.py $1 $S/lab-$2/zeros3.go && cd $S/lab-$2 && CGO_ENABLED=0 go build -o $S/bin/zeros3-$2 zeros3.go
