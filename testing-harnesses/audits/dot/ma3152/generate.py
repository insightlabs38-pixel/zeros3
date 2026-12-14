#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func verifyPackFileSeed(")
b=s.index("// verifyPackExact gates",a)
v=s[a:b]
needle="""func verifyPackFileSeed(path string, accept func(packEntry, []byte, []byte) bool, damaged func(string, int, packEntry, error), seed bool) (packInfo, []packEntry, error) {
"""
assert v.startswith(needle)
v=v.replace(needle,needle+"""	return verifyPackFileSeedScratch(path, accept, damaged, seed, nil)
}

type scrubProofScratch struct {
	payload, decoded []byte
}

func verifyPackFileSeedScratch(path string, accept func(packEntry, []byte, []byte) bool, damaged func(string, int, packEntry, error), seed bool, scratch *scrubProofScratch) (packInfo, []packEntry, error) {
	if accept != nil {
		scratch = nil
	}
""",1)
def in_v(old,new):
    global v
    assert v.count(old)==1
    v=v.replace(old,new,1)
in_v("""	payload := make([]byte, maxPackedChunkBytes)
	var decoded []byte
""","""	var payload, decoded []byte
	if scratch != nil {
		if scratch.payload == nil {
			scratch.payload = make([]byte, maxPackedChunkBytes)
		}
		payload, decoded = scratch.payload, scratch.decoded
	} else {
		payload = make([]byte, maxPackedChunkBytes)
	}
""")
in_v("""			decoded = make([]byte, maxPackedChunkBytes)
""","""			decoded = make([]byte, maxPackedChunkBytes)
			if scratch != nil {
				scratch.decoded = decoded
			}
""")
s=s[:a]+v+s[b:]
a=s.index("func scrubSealedPacks(");b=s.index("func listPackInventory(",a)
old=s[a:b];v=old
assert v.count("parallelFor(len(files), workers, 1, func(i int) {")==1
v=v.replace("parallelFor(len(files), workers, 1, func(i int) {","parallelForState(len(files), workers, 1, func() *scrubProofScratch { return new(scrubProofScratch) }, func(*scrubProofScratch) {}, func(scratch *scrubProofScratch, i int) {",1)
assert v.count("verifyPackFileReport(p.path, nil, report)")==1
v=v.replace("verifyPackFileReport(p.path, nil, report)","verifyPackFileSeedScratch(p.path, nil, report, false, scratch)",1)
Path(sys.argv[2]).write_text(s[:a]+v+s[b:])
if len(sys.argv)>3:
    old=old.replace("func scrubSealedPacks(","func ma3152StockScrub(",1)
    Path(sys.argv[3]).write_text('package main\nimport ("cmp";"encoding/hex";"errors";"fmt";"os";"slices";"sync")\n'+old)
