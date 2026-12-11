from pathlib import Path
q=Path(__file__).resolve().parent/'src'
p=q/'zeros3.go';s=p.read_text()
a=s.index('func buildRemoteReadIndex(')
b=s.index('\n// parseRemoteReadIndex',a)
f=s[a:b]
(q/'ma1222_stock_test.go').write_text('package main\nimport("crypto/sha256";"encoding/hex";"encoding/binary";"fmt";"io";"slices")\n'+f.replace('func buildRemoteReadIndex(', 'func ma1222StockBuildRemoteReadIndex(',1))
for x,y in [
('''cited := map[[32]byte]bool{}
	for _, e := range entries {''','''cited := map[[32]byte]bool{}
	var maxRaw uint32
	for _, e := range entries {
		if e.codec == packCodecRaw && e.logical > bs {
			maxRaw = max(maxRaw, e.logical)
		}'''),
('''var data, buf []byte
	count := 0''','''var data, buf []byte
	if maxRaw > 0 && maxRaw <= maxPackedChunkBytes {
		buf = make([]byte, 0, int(maxRaw))
	}
	count := 0'''),
]:
 assert f.count(x)==1,x
 f=f.replace(x,y,1)
p.write_text(s[:a]+f+s[b:])
