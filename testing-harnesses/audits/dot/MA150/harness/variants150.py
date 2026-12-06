#!/usr/bin/env python3
"""Generate independent builder changes (and same-binary bench copies)."""
import pathlib
import sys

src, mode, out = pathlib.Path(sys.argv[1]), sys.argv[2], pathlib.Path(sys.argv[3])
s = src.read_text()
start = s.index('func buildRemoteReadIndex(')
end = s.index('// parseRemoteReadIndex', start)
old = s[start:end]

def transform(mode):
    assert mode in ('base', 'scratch', 'validation', 'flat', 'all')
    q = old
    def repl(a,b):
        nonlocal q
        assert q.count(a)==1, (mode,a)
        q=q.replace(a,b)

    if mode in ('scratch','all'):
        repl('tbl := make([]byte, packBlockHeader+n*packBlockEntry)',
             'tblLen := packBlockHeader+n*packBlockEntry')
        repl('if len(tbl) > int(e.stored) {', 'if tblLen > int(e.stored) {')
        repl('if _, err := f.ReadAt(tbl, int64(e.off));',
             'buf = slices.Grow(buf[:0], tblLen)[:tblLen]\n\t\t\ttbl := buf\n\t\t\tif _, err := f.ReadAt(tbl, int64(e.off));')
        repl('rec := make([]byte, e.stored)',
             'buf = slices.Grow(buf[:0], int(e.stored))[:e.stored]\n\t\t\trec := buf')
    if mode in ('validation','all'):
        repl('parsePackBlocksCodec(e.codec, tbl, int(e.stored), e.logical)',
             'parseBlockRanges148(e.codec, tbl, int(e.stored), e.logical, nil)')
    if mode in ('flat','all'):
        repl('var data, buf []byte\n\tcount := 0', '''// The citation pass is complete. Count the exact directory before any
	// payload grows; the final wire owns both the rows and appended bytes.
	count := 0
	for _, e := range entries {
		if (e.codec == packCodecRaw && e.logical > bs) || isBlockedCodec(e.codec) ||
			((e.codec == packCodecDict || e.codec == packCodecNativeDict) && cited[e.sha]) {
			count++
		}
	}
	if count == 0 {
		return nil, nil
	}
	data := make([]byte, remoteReadIndexHeader+count*remoteReadIndexEntry)
	copy(data, head)
	binary.LittleEndian.PutUint32(data[8:12], uint32(count))
	var buf []byte
	row := remoteReadIndexHeader''')
        repl('''		head = binary.LittleEndian.AppendUint64(head, e.off)
		head = append(head, kind, 0, 0, 0)
		head = binary.LittleEndian.AppendUint32(head, uint32(len(data)-start))
		count++
	}
	if count == 0 {
		return nil, nil
	}
	binary.LittleEndian.PutUint32(head[8:12], uint32(count))
	return append(head, data...), nil''','''		binary.LittleEndian.PutUint64(data[row:], e.off)
		data[row+8] = kind
		binary.LittleEndian.PutUint32(data[row+12:], uint32(len(data)-start))
		row += remoteReadIndexEntry
	}
	return data, nil''')
    return q

if mode == 'lab':
    out.write_text('''package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"slices"
)

'''+''.join(transform(v).replace('func buildRemoteReadIndex(', 'func buildSidecar150'+v+'(') for v in ('base','scratch','validation','flat','all')))
else:
    out.write_text(s[:start]+transform(mode)+s[end:])
