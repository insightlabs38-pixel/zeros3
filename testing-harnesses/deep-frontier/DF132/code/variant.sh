#!/bin/bash
# variant.sh LABEL [sed expr]: engine + read lab binaries of the working tree with a source edit
S=$(dirname $(readlink -f $0)); l=$1; shift; mkdir -p $S/rl-$l; cd $S/rl-$l; cp /home/user/zeros3/go.mod .; cp $S/rl-base/read_test.go .; cp $S/rl-n1/p_test.go .
sed "${1:-;}" /home/user/zeros3/zeros3.go > zeros3.go
CGO_ENABLED=0 go build -o $S/bin/zeros3-$l zeros3.go && CGO_ENABLED=0 go test -c -o $S/bin/read-$l .
