from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('type repMerkleDecoder struct{}')
b=s.index('// ---- analysis',a)
f=s[a:b]
old=f.replace('repMerkleDecoder','stockMerkleDecoder1811').replace('merkleDec','stockMerkleDec1811').replace('newMerkleDec','newStockMerkleDec1811')
Path(__file__).with_name('stock_oracle_test.go').write_text('package main\nimport ("encoding/binary";"fmt")\n'+old)
f=f.replace('sha     map[string][32]byte','lastSHA [32]byte // get and the walk callback are synchronous; no per-node history needed')
f=f.replace('sha: map[string][32]byte{}, nodes:', 'nodes:')
f=f.replace('s.sha[id] = sum','s.lastSHA = sum')
f=f.replace('func(id string, _ []byte) error { emit(s.sha[id]); return nil }','func(_ string, _ []byte) error { emit(s.lastSHA); return nil }')
assert 's.sha' not in f
Path(sys.argv[2]).write_text(s[:a]+f+s[b:])
