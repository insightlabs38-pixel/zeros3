#!/bin/bash
# matchbench.sh ZEROS3.GO OUTDIR: cut the matcher out of the engine and build matchbench.go.txt over it
mkdir -p $2; a=$(grep -n "^// Op is one COPY (Base >= 0" $1 | head -1 | cut -d: -f1); b=$(grep -n "^// Candidate is one possible set of delta bases" $1 | head -1 | cut -d: -f1)
{ cat <<'E'
package main
import ("encoding/binary";"errors";"math/bits";"slices";"sync";"sync/atomic")
const (
	dwDcore_posBits  = 40
	dwDcore_posMask  = 1<<dwDcore_posBits - 1
	dwDcore_maxTotal = int64(1)<<dwDcore_posBits - 2
	dwDcore_maxBases = 1 << 16
	dwDcore_sampleK  = 0xd6e8feb86659fd93
)
var dwDcoreErrTooLarge, dwDcoreErrParams = errors.New("too large"), errors.New("params")
var rgParallelOrder func(n int) []int
E
sed -n '/^func rgParallel(/,/^}/p' $1; sed -n "${a},$((b-1))p" $1; } > $2/matcher.go
cp $(dirname $0)/matchbench.go.txt $2/main.go; printf 'module mb\ngo 1.27\n' > $2/go.mod; cd $2 && go build -o mb .
