from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('type repTCReader struct {');b=s.index('\n}',a)
s=s[:b]+'\n auditChunkN, auditChunkStart, auditChunkMax, auditCreditUsed int\n auditChunkActive bool\n auditChunkHist map[int]int\n'+s[b:]
a=s.index('func repPQparseChunk(r *repTCReader) (repPQChunk, error) {')
needle='func repPQparseChunk(r *repTCReader) (repPQChunk, error) {'
assert s.count(needle)==1
s=s.replace(needle,needle+'''
    if r.auditChunkActive {panic("unexpected nested chunk scope")}
    r.auditChunkActive=true;r.auditChunkStart=r.values
    defer func(){
     n:=r.values-r.auditChunkStart;r.auditChunkN++;r.auditChunkActive=false
     r.auditChunkMax=max(n,r.auditChunkMax)
     if r.auditChunkHist==nil{r.auditChunkHist=map[int]int{}}
     r.auditChunkHist[n]++
     if r.auditChunkN<=65536{r.auditCreditUsed+=min(n,64)}
    }()
''')
a=s.index('func (f *repPQFile) parseMeta(raw []byte) error {')
needle='r := repTCNewReader(raw, f.lim.Thrift)'
b=s.index(needle,a)+len(needle)
s=s[:b]+'''
 defer func(){
  auditWork=[5]int{r.values,r.auditChunkN,r.auditChunkMax,r.auditCreditUsed,r.pos}
  auditHistogram=r.auditChunkHist
 }()
'''+s[b:]
s+='\nvar auditWork [5]int\nvar auditHistogram map[int]int\n'
p.write_text(s)
