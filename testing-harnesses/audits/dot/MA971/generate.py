from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
a=s.index('type repChanWriter');b=s.index('// openObjectReader',a);r=s[a:b]
def edit(a,b):
 global r
 assert r.count(a)==1,a
 r=r.replace(a,b)
edit('r   *repStreamReader\n\tbuf []byte','r *repStreamReader\n buf []byte\n chunkCap int')
edit('w.buf = make([]byte, 0, repStreamPiece)','w.buf = make([]byte,0,w.chunkCap)')
edit('func startRepStream(src *storeRepSource, produce func(w io.Writer) error) *repStreamReader {','''func startRepStream(src *storeRepSource, produce func(w io.Writer)error)*repStreamReader{
 return startRepStreamSized(src,produce,repStreamPiece)
}
func startRepStreamSized(src *storeRepSource,produce func(w io.Writer)error,chunkCap int)*repStreamReader{''')
edit('w := &repChanWriter{r: r}','w := &repChanWriter{r:r,chunkCap:chunkCap}')
edit('var produce func(w io.Writer) error\n\tif whole {','var produce func(w io.Writer)error\n chunkCap:=repStreamPiece\n if whole {')
edit('if wc := s.win.Load(); winCached(wc, call, rng.end-rng.start+1) {','''if ma971Mode.Load()&&call.Rep.Kind==repKindSQLite{
  length:=rng.end-rng.start+1
  if 0<length&&length<int64(repStreamPiece){chunkCap=int(length)+1}
 }
 if wc := s.win.Load(); winCached(wc, call, rng.end-rng.start+1) {''')
edit('rd := startRepStream(src, produce)','rd := startRepStreamSized(src,produce,chunkCap)')
(p/'src/zeros3.go').write_text(s[:a]+r+s[b:])
q=(p.parent/'ma967/src/ma967_test.go').read_text().replace('MA967','MA971').replace('ma967','ma971')
q=q.replace('ma971Mode atomic.Int64','ma971Mode atomic.Bool').replace('modes := []int64{0, 1, 2, 4, 7}','modes := []bool{false,true}').replace('arm=%d','arm=%v').replace('mode=%d','mode=%v').replace('ma971Mode.Store(0)','ma971Mode.Store(false)').replace('../data/','../../ma967/data/')
a='''	"crypto/sha256"'''
assert q.count(a)==1
q=q.replace(a,a+'\n "errors"\n "io"')
q+='''

func TestMA971ShortStreamProof(t *testing.T){
 sentinel:=errors.New("local proof ended without success")
 for _,n:=range []int{1,4096,64<<10,repStreamPiece-2}{
  for _,limit:=range []int{repStreamPiece,n+1}{
   for _,fail:=range []bool{false,true}{
    b:=bytes.Repeat([]byte{71},n)
    q:=startRepStreamSized(&storeRepSource{},func(w io.Writer)error{
      if _,e:=w.Write(b[:len(b)/2]);e!=nil{return e}
      if _,e:=w.Write(b[len(b)/2:]);e!=nil{return e}
      if fail{return sentinel};return nil
    },limit)
    got,e:=q.next();q.close()
    if fail{
      if len(got)!=0||!errors.Is(e,sentinel){t.Fatal("unverified small result was visible",n,limit,len(got),e)}
    }else if e!=nil||!bytes.Equal(got,b){t.Fatal("exact small stream differed",n,limit,e)}
   }
  }
 }
}
'''
(p/'src'/'ma971_test.go').write_text(q)
