from pathlib import Path
import sys
p=Path(sys.argv[1]);p.mkdir(exist_ok=True)
s=Path(sys.argv[2]).read_text().split('func(c *ckCut) host')[0]
if 'func (c *ckCut) host' in s:s=s.split('func (c *ckCut) host')[0]
assert 'func parseCheckpointCut' in s and 'ckCutOpen' not in s
head='package main\nimport("bytes";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"io";"math";"path";"strings";"unicode/utf8")\n'
tail='''func decodeHexSHA256(s string)([32]byte,error){var v [32]byte;b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{return v,fmt.Errorf("digest")};copy(v[:],b);return v,nil}\n'''
(p/'main.go').write_text(head+s+tail)
