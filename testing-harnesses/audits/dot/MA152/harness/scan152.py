#!/usr/bin/env python3
from pathlib import Path
import sys

src, dst, mode = Path(sys.argv[1]), Path(sys.argv[2]), sys.argv[3]
s=src.read_text()
start=s.index("func packLooksCompressible(")
end=s.index("// deferred",start)
base=s[start:end]

def variant(mode):
    q=base
    assert mode in ('base','single','lean','lazy','all')
    if mode in ('single','lean','all'):
        a='''	_, entries, err := loadPackFile(p.path)
	if err != nil || len(entries) == 0 {
		return false
	}
	f, err := openPackScan(p.path)
	if err != nil {
		return false
	}
	defer f.Close()
'''
        assert a in q
        b='''	f, err := openPackScan(p.path)
	if err != nil {
		return false
	}
	defer f.Close()
'''
        if mode=='single':
            b+='''	info, entries, err := statOpenedPack(p.path, f)
	if err != nil || len(entries) == 0 || filepath.Base(p.path) != info.id+packFileSuffix {
		return false
	}
'''
        else:
            b+='''	// Keep exactly the old ordinal sample, but still validate every
	// index entry and reject repeated chunk digests before sampling.
	var entries [8]packEntry
	var picks [8]uint64
	var count, at int
	var seen map[[32]byte]struct{}
	st, err := f.Stat()
	if err != nil {
		return false
	}
	sum, err := scanPackLayout(f, st.Size(), nil, func(n uint64) {
		count = int(min(8, n))
		seen = make(map[[32]byte]struct{}, n)
		for i := range count {
			picks[i] = uint64(i) * n / uint64(count)
		}
	}, func(i uint64, e *packEntry) error {
		if _, dup := seen[e.sha]; dup {
			return fmt.Errorf("pack: index entry %d repeats chunk %x", i, e.sha)
		}
		seen[e.sha] = struct{}{}
		if at < count && i == picks[at] {
			entries[at] = *e
			at++
		}
		return nil
	})
	if err != nil || count == 0 || filepath.Base(p.path) != hex.EncodeToString(sum[:])+packFileSuffix {
		return false
	}
'''
            orig='''	n := min(8, len(entries))
	for i := range n {
		e := entries[i*len(entries)/n]'''
            replace='''	for _, e := range entries[:count] {'''
            assert q.count(orig)==1
            q=q.replace(orig,replace)
        q=q.replace(a,b)
    if mode in ('lazy','all'):
        old='buf := make([]byte, 16<<10)'
        assert q.count(old)==1
        q=q.replace(old,'var buf []byte')
        old='b := buf[:min(len(buf), int(e.stored))]'
        assert q.count(old)==1
        q=q.replace(old,'''if buf == nil {
			buf = make([]byte, 16<<10)
		}
		'''+old)
    return q

if mode=='lab':
    dst.write_text('''package main

import (
	"encoding/hex"
	"fmt"
	"path/filepath"
)

'''+''.join(variant(v).replace("func packLooksCompressible(","func looks152"+v+"(") for v in ('base','single','lean','lazy','all')))
else:
    dst.write_text(s[:start]+variant(mode)+s[end:])
