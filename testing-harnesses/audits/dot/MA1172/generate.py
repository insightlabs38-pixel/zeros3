from pathlib import Path
p=Path(__file__).resolve().parent
s=(p/'src/zeros3.go').read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
one('type packCompressor struct {','type packCompressor struct {\n ma1172Scratch ma1172CoverWork')
one('func coverPackDict(recs [][]byte, budget int) []byte {','''type ma1172CoverWork struct{freq,last []uint16;buf []byte}
func coverPackDict(recs [][]byte, budget int) []byte {
 return coverPackDictWithWork(recs,budget,nil)
}
func coverPackDictWithWork(recs [][]byte,budget int,w *ma1172CoverWork)[]byte{''')
one('''freq := make([]uint16, 1<<hbits) // records holding the d-mer (a record counts once)
	last := make([]uint16, 1<<hbits) // last record to count it, plus one
	buf := make([]byte, 0, n)''','''var freq,last []uint16
 var buf []byte
 if w!=nil&&hbits==20&&n<=1<<20{
  if cap(w.freq)<1<<hbits{
   w.freq=make([]uint16,1<<hbits);w.last=make([]uint16,1<<hbits)
  }else{clear(w.freq);clear(w.last)}
  if cap(w.buf)<n{w.buf=make([]byte,0,n)}
  freq,last,buf=w.freq,w.last,w.buf[:0]
  ma1172Calls.Add(1)
  ma1172Bytes.Store(int64(2*cap(w.freq)+2*cap(w.last)+cap(w.buf)))
 }else{
  freq=make([]uint16,1<<hbits);last=make([]uint16,1<<hbits);buf=make([]byte,0,n)
 }''')
one('data := coverPackDict(sample(train, smallContextSample), smallContextBytes)','''var w *ma1172CoverWork
 if ma1172On.Load(){w=&comp.ma1172Scratch}
 data:=coverPackDictWithWork(sample(train,smallContextSample),smallContextBytes,w)''')
(p/'src/zeros3.go').write_text(s)
