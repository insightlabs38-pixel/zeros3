package main
import ("testing";"math/rand";"bytes";"io";"errors";"sync/atomic";"slices";"fmt")
var ma1049Mode atomic.Int64
type ma1049Reads struct {r *bytes.Reader; calls [][2]int64; shortAt int64}
func (m *ma1049Reads) ReadAt(b []byte,off int64)(int,error) {
 m.calls=append(m.calls,[2]int64{off,int64(len(b))})
 if m.shortAt>=0&&off>=m.shortAt {return 0,io.ErrUnexpectedEOF}
 return m.r.ReadAt(b,off)
}
func ma1049Positions(k string,size int) [][2]int64 {
 r:=rand.New(rand.NewSource(72994))
 const pg=16<<10
 var out [][2]int64
 for i:=range 32768 {
  var at,n int
  switch k {
  case "same-page":at=(i/64%128)*pg+i%64*71;n=211
  case "churn":at=(i*71)%253*pg+i%89;n=197
  case "random":at=r.Intn(size-2048);n=1+r.Intn(2048)
  case "linear":at=i*779%size;n=min(413,size-at)
  }
  out=append(out,[2]int64{int64(at),int64(n)})
 }
 return out
}
func TestMA1049PageOrderExact(t *testing.T) {
 raw:=make([]byte,4<<20+87);r:=rand.New(rand.NewSource(7101));r.Read(raw)
 for _,k:=range []string{"same-page","churn","random","linear"} {
  trace:=ma1049Positions(k,len(raw))
  for _,cap:=range []int{2,13,32,128} {
   var ref [][2]int64
   var reads int64
   for _,mode:=range []int64{0,1,2,4,7} {
    ma1049Mode.Store(mode)
    r:=&ma1049Reads{r:bytes.NewReader(raw),shortAt:-1}
    v:=dwDcore_newPageView(r,int64(len(raw)),16<<10,cap)
    buf:=make([]byte,4096)
    for _,a:=range trace {
     if e:=v.copyTo(a[0],buf[:a[1]]);e!=nil||!bytes.Equal(buf[:a[1]],raw[a[0]:a[0]+a[1]]){t.Fatalf("%s mode=%d copy differs %v",k,mode,e)}
    }
    if mode==0 {ref,reads=r.calls,v.Reads} else if reads!=v.Reads||!slices.Equal(ref,r.calls){t.Fatalf("%s cap=%d mode=%d I/O changes",k,cap,mode)}
   }
  }
 }
 for _,mode:=range []int64{0,7} {
  ma1049Mode.Store(mode)
  const pg=16<<10
  r:=&ma1049Reads{r:bytes.NewReader(raw),shortAt:2*pg}
  v:=dwDcore_newPageView(r,int64(len(raw)),pg,2)
  // Last visited and FIFO victim can be different; a failed read must not
  // leave a pointer to the evicted buffer visible as a cached first page.
  for _,p:=range []int64{0,1,0} {if q:=v.page(p);!bytes.Equal(q,raw[p*pg:(p+1)*pg]){t.Fatal("read mismatch")}}
  if p:=v.page(2);p!=nil||!errors.Is(v.err,io.ErrUnexpectedEOF){t.Fatal("short read not preserved")}
  if v.page(0)!=nil {t.Fatal("evicted page remained reachable")}
  if p:=v.page(1);!bytes.Equal(p,raw[pg:2*pg]){t.Fatal("retained page lost")}
 }
}

var ma1049Byte byte
func BenchmarkMA1049(b *testing.B) {
 bts:=make([]byte,4<<20+87);r:=rand.New(rand.NewSource(7369));r.Read(bts)
 for _,f:=range []string{"same-page","churn","random","linear"}{
  trace:=ma1049Positions(f,len(bts))[:4096];src:=bytes.NewReader(bts)
  for j,mode:=range []int64{0,1,2,4,7,0}{
   b.Run(fmt.Sprintf("%s/%d-mode%d",f,j,mode),func(b *testing.B){
    ma1049Mode.Store(mode);b.ReportAllocs()
    buf:=make([]byte,4096)
    for b.Loop(){
     v:=dwDcore_newPageView(src,int64(len(bts)),16<<10,32)
     for _,a:=range trace {if e:=v.copyTo(a[0],buf[:a[1]]);e!=nil{b.Fatal(e)};ma1049Byte^=buf[0]}
    }
   })
  }
 }
}
