from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func buildRemoteReadIndex(');b=s.index('// parseRemoteReadIndex',a)
v=s[a:b]
prefix='''package main

import (
"crypto/sha256"
"encoding/binary"
"encoding/hex"
"fmt"
"io"
"slices"
)

'''
Path(sys.argv[2]).write_text(prefix+v.replace('func buildRemoteReadIndex(','func ma2007BaselineReadIndex(',1))
x=v.index('	cited := map[[32]byte]bool{}');y=v.index('	var data, buf []byte',x)
new='''	// Only packs with dictionaries need the citation pass. When the number
	// of headers is modest, keep that verified metadata for the table pass.
	hasDict, blocked := false, 0
	for _, e := range entries {
		hasDict = hasDict || e.codec == packCodecDict || e.codec == packCodecNativeDict
		if isBlockedCodec(e.codec) && e.stored >= packBlockHeader {
			blocked++
		}
	}
	var cited map[[32]byte]bool
	var headers [][packBlockHeader]byte
	if hasDict && blocked != 0 {
		cited = map[[32]byte]bool{}
		const maxReadIndexCachedHeaders = 4096
		if blocked <= maxReadIndexCachedHeaders {
			headers = make([][packBlockHeader]byte, 0, blocked)
		}
		for _, e := range entries {
			if isBlockedCodec(e.codec) && e.stored >= packBlockHeader {
				var h [packBlockHeader]byte
				if _, err := f.ReadAt(h[:], int64(e.off)); err != nil {
					return nil, err
				}
				cited[[32]byte(h[4:36])] = true
				if headers != nil {
					headers = append(headers, h)
				}
			}
		}
	}
'''
v=v[:x]+new+v[y:]
x=v.index('		case isBlockedCodec(e.codec):');y=v.index('		case (e.codec == packCodecDict',x)
v=v[:x]+'''		case isBlockedCodec(e.codec):
			var bh [packBlockHeader]byte
			if len(headers) != 0 && e.stored >= packBlockHeader {
				bh, headers = headers[0], headers[1:]
			} else if _, err := f.ReadAt(bh[:], int64(e.off)); err != nil {
				return nil, err
			}
			n := int(binary.LittleEndian.Uint16(bh[2:4]))
			tableBytes := packBlockHeader + n*packBlockEntry
			if tableBytes > int(e.stored) {
				return nil, fmt.Errorf("remote: pack %s record %x has a truncated block table", id, e.sha[:6])
			}
			data = slices.Grow(data, tableBytes)
			tbl := data[len(data):len(data)+tableBytes]
			copy(tbl, bh[:])
			if len(tbl) > len(bh) {
				if _, err := f.ReadAt(tbl[len(bh):], int64(e.off)+int64(len(bh))); err != nil {
					return nil, err
				}
			}
			if _, err := parsePackBlocksCodec(e.codec, tbl, int(e.stored), e.logical); err != nil {
				return nil, fmt.Errorf("remote: pack %s record %x: %w", id, e.sha[:6], err)
			}
			data = data[:len(data)+tableBytes]
			kind = remoteReadTable
'''+v[y:]
p.write_text(s[:a]+v+s[b:])
