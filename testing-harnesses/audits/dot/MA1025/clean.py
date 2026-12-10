from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func detachedDeflateCellKey(');b=s.index('func detachedDeflateOffsets',a)
r=s[a:b]
x=r.index('func (c *detachedDeflateCatalog) cell(')
y=r.index('func detachedDeflatePacket(')
oracle=r[:x].replace('func detachedDeflateCellKey','func ma1025OldCellKey')+r[y:].replace('func detachedDeflatePacket','func ma1025OldPacket')
(p/'source'/'ma1025_oracle_test.go').write_text('package main\nimport ("encoding/binary";"crypto/sha256";"math/bits")\n'+oracle)
def edit(o,n):
 global r
 assert r.count(o)==1,o
 r=r.replace(o,n)
edit('''	data := make([]byte, 1, 2*len(tokens)+1)
	data[0] = 1''','''
 // Each uint32 token needs at most five bytes as a uvarint.
 var scratch [1+5*detachedDeflateCellTokens]byte
 data:=scratch[:1]
 if len(tokens)>detachedDeflateCellTokens{data=make([]byte,1,2*len(tokens)+1)}
 data[0]=1''')
edit('''	packet := []byte{1}
	for _, use := range block.uses {''','''
 packet:=[]byte{1}
 var events []byte
 for _,use:=range block.uses{''')
edit('''		var events []byte
		var eventCount, gap, priorDelta int''','''
        events=events[:0]
        var eventCount,gap,priorDelta int''')
(p/'source'/'zeros3.go').write_text(s[:a]+r+s[b:])
