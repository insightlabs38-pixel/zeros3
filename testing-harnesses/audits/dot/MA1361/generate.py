from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'recovery-df7172/src/zeros3.go').read_text()
a=s.index('func decodeCompactManifest(');b=s.index('\n}',a)+2
orig=s[a:b]
v=orig.replace('decodeCompactManifest','ma1361Compact',1)
i=v.index('\t\tfor i := range n {',v.index('var digests strings.Builder'))
j=v.index('\n\t}',i)
assert 'Length: int64(binary.LittleEndian.Uint32(rows' in v[i:j]
v=v[:i]+'''        var h [2*sha256.Size]byte
        rest:=rows
        for i:=range n{
           row:=rest[:manifestBinChunk:manifestBinChunk]
           rest=rest[manifestBinChunk:]
           hex.Encode(h[:],row[:sha256.Size])
           digests.Write(h[:])
           m.Chunks[i].Length=int64(binary.LittleEndian.Uint32(row[sha256.Size:]))
        }
        all:=digests.String()
        for i:=range n{
           m.Chunks[i].SHA256=all[i*2*sha256.Size:(i+1)*2*sha256.Size]
        }'''+v[j:]
(p/'src/ma1361_trial_linux_test.go').write_text('package main\nimport("bytes";"crypto/sha256";"encoding/binary";"encoding/hex";"errors";"math";"strings";"time")\n'+v+'\n')
