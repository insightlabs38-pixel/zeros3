package main
import (
 "bytes"
 "crypto/sha256"
 "errors"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "sort"
 "testing"
 "time"
)
type dex77req struct{ off int64; n int }
type dex77trace struct{ r io.ReaderAt; req []dex77req; fail int }
var dex77err=errors.New("fixture reader stopped")
func (r *dex77trace)ReadAt(p []byte, off int64)(int,error){
 r.req=append(r.req,dex77req{off,len(p)})
 if r.fail>0 && len(r.req)==r.fail{return 0,dex77err}
 return r.r.ReadAt(p,off)
}
func TestBacklogDex77(t *testing.T){
 paths,_:=filepath.Glob(filepath.Join(os.Getenv("ZEROS3_DEX77_CORPUS"),"*.dex"))
 if len(paths)<2 {t.Fatal("actual DEX sources required")}
 for _,path:=range paths{t.Run(filepath.Base(path),func(t *testing.T){
  b,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)}
  r:=bytes.NewReader(b);f,e:=repDXParse(r,int64(len(b)),repDXLimits{});if e!=nil{t.Fatal(e)}
  w,e:=repDXWalkAtVisit(f,r,repDXWalkOpts{Offsets:true,Debug:true},func(repDXSlot)error{return nil});if e!=nil{t.Fatal(e)}
  var patches []repIXPatch
  _,e=repDXwalkAtVisit(f,r,repDXWalkOpts{Offsets:true,Debug:true},func(s repDXSlot)error{
   var z [5]byte
   local:=s;local.Off=0;repDXMaskSlot(z[:s.Len],&local)
   patches=append(patches,repIXPatch{Off:s.Off,Len:s.Len,Bytes:z});return nil
  },false)
  if e!=nil{t.Fatal(e)}
  masked,e:=repIXNewWindowView(r,f.Size,nil,patches);if e!=nil{t.Fatal(e)}
  tx,ty:=&dex77trace{r:masked},&dex77trace{r:masked}
  a,e:=dex77oracle(f,w,tx,3);if e!=nil{t.Fatal(e)}
  c,e:=repDXnewOffCoderAt(f,w,ty,3);if e!=nil{t.Fatal(e)}
  if !reflect.DeepEqual(a,c)||!reflect.DeepEqual(tx.req,ty.req){t.Fatal("class or source observation differs")}
  for _,fail:=range []int{1,len(tx.req)/2,len(tx.req)}{
   x,y:=&dex77trace{r:masked,fail:fail},&dex77trace{r:masked,fail:fail}
   _,ex:=dex77oracle(f,w,x,3);_,ey:=repDXnewOffCoderAt(f,w,y,3)
   if !errors.Is(ex,dex77err)||!errors.Is(ey,dex77err)||!reflect.DeepEqual(x.req,y.req){t.Fatalf("ordinary reader failure mismatch at %d: %v %v",fail,ex,ey)}
  }
  for trial:=0;trial<3;trial++{
   runtime.GC();var m,n runtime.MemStats;runtime.ReadMemStats(&m)
   at:=time.Now();q,e:=repDXnewOffCoderAt(f,w,masked,3);elapsed:=time.Since(at)
   runtime.ReadMemStats(&n);if e!=nil||!reflect.DeepEqual(a,q){t.Fatal("class differs",e)}
   t.Logf("offset trial=%d bytes=%d request=%d alloc=%d objects=%d elapsed=%s",trial,len(b),len(tx.req),n.TotalAlloc-m.TotalAlloc,n.Mallocs-m.Mallocs,elapsed)
  }
  for _,cfg:=range []repDXStreamConfig{{K0:2},{K0:3},{K0:3,Auto:65}}{
   cfg.TempDir=t.TempDir();var comps [][]byte
   cfg.Emit=func(p []byte)error{comps=append(comps,bytes.Clone(p));return nil}
   rep,e:=repDXEncodeAt(f,r,cfg);if e!=nil{t.Fatal(e)}
   out,e:=repDXDecode(rep.Meta,comps);if e!=nil||!bytes.Equal(b,out){t.Fatal("full reconstruction differs",e)}
   h:=sha256.New();for _,p:=range comps{q:=sha256.Sum256(p);h.Write(q[:])}
   t.Logf("native source=%x meta=%x ordered-components=%x count=%d k0=%d auto=%d",sha256.Sum256(b),sha256.Sum256(rep.Meta),h.Sum(nil),len(comps),cfg.K0,cfg.Auto)
  }
 })}
}
var _ = fmt.Sprintf

func dex77oracle(f *repDXFile, w *repDXWalked, masked io.ReaderAt, k0 int) (*repDXstreamOffCoder, error) {
	scratch := make([]byte, 64<<10)
	oc := &repDXstreamOffCoder{}
	type tab struct {
		list []int64
		cls  *repIXClassIndex
	}
	byType := map[uint16]*tab{}
	for k := repDXOffKind(1); k < repDXnumOffKinds; k++ {
		t := repDXOffTarget[k]
		tb := byType[t]
		if tb == nil {
			tb = &tab{}
			var end []int64
			for _, it := range w.Items {
				if it.Type == t {
					tb.list = append(tb.list, it.Off)
					end = append(end, it.Off+it.Len)
				}
			}
			if t == repDXTypeStringData {
				for i, o := range w.StrOff {
					tb.list = append(tb.list, int64(o))
					end = append(end, int64(w.StrEnd[i]))
				}
			}
			if !sort.SliceIsSorted(tb.list, func(i, j int) bool { return tb.list[i] < tb.list[j] }) {
				return nil, repDXbad("offset items not sorted")
			}
			hs := make([]int, len(tb.list))
			ids := make([]repDXIdentity, len(tb.list))
			for i, o := range tb.list {

				hs[i] = i
				h := sha256.New()
				h.Write([]byte{'O', byte(t), byte(t >> 8)})
				if _, err := io.CopyBuffer(h, io.NewSectionReader(masked, o, end[i]-o), scratch); err != nil {
					return nil, err
				}
				h.Sum(ids[i][:0])
			}
			tb.cls = repIXNewClassIndex(hs, ids, k0)
			byType[t] = tb
		}
		oc.kinds[k] = &repDXstreamOffKind{list: tb.list, seen: make([]uint64, (len(tb.list)+63)/64), prevNew: -1, cls: tb.cls}
	}
	return oc, nil
}

