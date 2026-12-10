from pathlib import Path
p=Path(__file__).resolve().parent
orig=(p.parent/'df6566/pristine/zeros3.go').read_text()
r=(p.parent/'ma1038/replacement.txt').read_text()
a=orig.index('// BuildWIndex indexes base with');b=orig.index('func dwDcore_readFull',a)
baseline=orig[:a]+r+'\n'+orig[b:]
o='''  h:=dwDcore_rollInit(b[:w])
  owned:=min(int64(chunk),size-w+1-start)
  for i:=int64(0);i<owned;i++ {'''
n='''  h:=dwDcore_rollInit(b[:w])
  owned:=min(int64(chunk),size-w+1-start)
  if len(b)>=256 {
   c:=b[0]
   if c==b[1] && c==b[63] && c==b[len(b)/2] && c==b[len(b)-1] && bytes.Count(b,b[:1])==len(b) {
    // Each of these windows has the same full hash. After Slots
    // attempts at its home/tag, the insert-only probe cannot admit it
    // again; a full probe range or exhausted tag limit never reopens.
    if x.sampled(h) {
     for i:=range min(owned,int64(p.Slots)) {a.h=append(a.h,h);a.pos=append(a.pos,uint32(i))}
    }
    return nil
   }
  }
  for i:=int64(0);i<owned;i++ {'''
assert baseline.count(o)==1
(p/'baseline.go.txt').write_text(baseline)
(p/'src'/'zeros3.go').write_text(baseline.replace(o,n,1))
ref=r[r.index('func dwDcoreBuildWIndex('):].replace('dwDcoreBuildWIndex(','ma1050Before(',1)
(p/'src'/'ma1050_ref_test.go').write_text('package main\nimport ("io";"sync";"sync/atomic";"crypto/sha256";"math/bits")\n'+ref)
test=(p.parent/'ma1044/receipt_test.go').read_text().replace('ma1044','ma1050').replace('MA1044','MA1050')
test=test[:test.index('var ma1050R')]
test=test.replace('a,e:=dwDcoreBuildWIndex(','a,e:=ma1050Before(')
test=test.replace('for _,m:=range []int{1,2,3}','for _,m:=range []int{1}').replace('ma1050Build(r,int64(len(b)),p,4,known,m)','dwDcoreBuildWIndex(r,int64(len(b)),p,4,known)')
test=test.replace(' if ma1050Uniform.Load()==0||ma1050Armed.Load()==0{t.Fatal("test missed a branch")}','').replace(';"fmt"','')
(p/'src'/'ma1050_test.go').write_text(test+'''
func TestMA1050SparseRecord(t *testing.T) {
 for _,k:=range []string{"zero","nearly","mixed"}{
  raw:=ma1050Fixture(t,k,9<<20)
  q:=append([]byte(nil),raw...)
  for i:=173;i<len(q);i+=78291 {q[i]^=56}
  h:=sha256.Sum256(raw)
  r,x:=bytes.NewReader(raw),bytes.NewReader(q)
  wp:=dwDcoreDefaultWParams();wp.Window=512<<10;wp.Segment=32<<10;wp.Coded=true;wp.Resid=true;wp.Demote=true;wp.Workers=4;wp.Anchor.MaxAnchors=1<<18
  b,e:=ma1050Before(r,int64(len(raw)),wp.Anchor,4,&h);if e!=nil{t.Fatal(e)}
  c,e:=dwDcoreBuildWIndex(r,int64(len(raw)),wp.Anchor,4,&h);if e!=nil{t.Fatal(e)}
  if !reflect.DeepEqual(b,c){t.Fatal("anchor changed")}
  var x0,x1 bytes.Buffer
  if _,e=dwDcoreWEncode(&x0,x,int64(len(q)),r,int64(len(raw)),b,wp);e!=nil{t.Fatal(e)}
  if _,e=dwDcoreWEncode(&x1,x,int64(len(q)),r,int64(len(raw)),c,wp);e!=nil{t.Fatal(e)}
  if !bytes.Equal(x0.Bytes(),x1.Bytes()){t.Fatal("native coding changed")}
  w,e:=dwDcoreOpenWRecord(bytes.NewReader(x1.Bytes()),int64(x1.Len()));if e!=nil{t.Fatal(e)}
  var d bytes.Buffer
  if _,e=w.Decode(&d,r,wp);e!=nil||!bytes.Equal(d.Bytes(),q){t.Fatal("reconstructed mismatch",e)}
 }
}
''')
