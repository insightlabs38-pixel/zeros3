#!/usr/bin/env python3
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
lo=s.index('func decodeBinaryManifest(')
hi=s.index('func unmarshalManifest(',lo)
f=s[lo:hi]
i=f.index('\n\tif flags&1 == 0 {')
head=f[:i]
head=head.replace('func decodeBinaryManifest(data []byte) (manifestV1, error)', 'func lr18BinaryView(data []byte) (manifestV1, []byte, error)')
head=head.replace('return m,','return m, nil,')
tail='''
	var total int64
	for i := range n {
		row := rows[i*manifestBinChunk:]
		length := int64(binary.LittleEndian.Uint32(row[32:]))
		if length == 0 || length > cdcMaxChunkSize {
			return m, nil, errors.New("manifest binary: invalid chunk length")
		}
		total += length
	}
	if total != m.TotalLength {
		return m, nil, errors.New("manifest binary: chunk lengths disagree with total")
	}
	return m, rows, nil
}
'''
Path('lr18_binary.go').write_text('package main\n\nimport ("bytes";"crypto/sha256";"encoding/binary";"encoding/hex";"errors";"math")\n\n'+head+tail)
