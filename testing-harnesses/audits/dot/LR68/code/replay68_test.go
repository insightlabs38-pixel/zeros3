package main

import (
	"bytes"
	"encoding/gob"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"
	"time"
)

type traceQuery68 struct {
	dir,id uint32
	n uint8
	wire [40]byte
}

func traces68(t testing.TB) []string {
	t.Helper()
	if os.Getenv("LR68_TRACES")=="" {t.Skip("set LR68_TRACES")}
	files,e:=filepath.Glob(os.Getenv("LR68_TRACES"))
	if e!=nil||len(files)==0 {t.Fatal(files,e)}
	return files
}
func loadTrace68(t testing.TB, path string) trace68 {
	t.Helper()
	f,e:=os.Open(path)
	if e!=nil {t.Fatal(e)}
	defer f.Close()
	var x trace68
	if e=gob.NewDecoder(f).Decode(&x);e!=nil{t.Fatal(path,e)}
	return x
}
func planTrace68(t testing.TB,x trace68) ([]*repIXPrefixIndex,[]traceQuery68) {
	t.Helper()
	all:=make([]*repIXPrefixIndex,len(x.Sets))
	for i,s:=range x.Sets {all[i]=repIXNewPrefixIndex(s.IDs,s.K0)}
	q:=make([]traceQuery68,len(x.Calls))
	tail:=[]byte{0,5,0,8}
	for i, ref:=range x.Calls {
		rec:=&q[i]
		rec.dir,rec.id=uint32(ref>>32),uint32(ref)
		if int(rec.dir)>=len(all) || int(rec.id)>=all[rec.dir].Len(){t.Fatal("trace geometry",x.Image,i)}
		b,e:=all[rec.dir].Put(rec.wire[:0],rec.id)
		if e!=nil||len(b)+len(tail)>len(rec.wire) {t.Fatal("trace wire",i,e)}
		c:=append(b,tail...)
		rec.n=uint8(len(c))
	}
	return all,q
}
func form68(all []*repIXPrefixIndex, k string) ([]get68,int) {
	got:=make([]get68,len(all))
	var live int
	for i,p:=range all {
		if k=="stock" {
			got[i]=p
			live+=stockBytes68(p)
		}else{
			c:=pack68(p,k)
			got[i]=c
			live+=c.live()
		}
	}
	return got,live
}
func replay68(t testing.TB,got []get68,q []traceQuery68) uint64 {
	t.Helper()
	var sum uint64
	for i:=range q {
		x:=&q[i]
		id, rest, err:=got[x.dir].Get(x.wire[:x.n])
		if err!=nil || id!=x.id || len(rest)!=4 || rest[1]!=5 {t.Fatal("native replay",i,id,x.id,err)}
		sum+=uint64(id)
	}
	return sum
}
var sum68 uint64
func TestLR68TraceReplay(t *testing.T) {
	for _, f:=range traces68(t) {
		x:=loadTrace68(t,f)
		ix,q:=planTrace68(t,x)
		base,bytes0:=form68(ix,"stock")
		want:=replay68(t,base,q)
		for _, mode:=range modes68 {
			got,b:=form68(ix,mode)
			if replay68(t,got,q)!=want {t.Fatal(x.Image,mode,"directory sum")}
			t.Logf("replay68\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d",x.Image,mode,len(x.Sets),len(q),x.Dropped,x.Outside,bytes0,b)
		}
	}
}
func BenchmarkLR68Trace(b *testing.B) {
	for _, f:=range traces68(b) {
		x:=loadTrace68(b,f)
		base,q:=planTrace68(b,x)
		for _,mode:=range append([]string{"stock"},modes68...) {
			got,_:=form68(base,mode)
			b.Run(x.Image+"/"+mode,func(b *testing.B) {
				b.ReportAllocs()
				b.ReportMetric(float64(len(q)),"lookups/op")
				for b.Loop(){ sum68=replay68(b,got,q) }
			})
		}
	}
}
func rss68() string {
	raw,e:=os.ReadFile("/proc/self/status")
	if e!=nil {return "unavailable"}
	var labels []string
	for _, l:=range strings.Split(string(raw),"\n") {
		if strings.HasPrefix(l,"VmRSS:")||strings.HasPrefix(l,"VmHWM:") {
			labels=append(labels,strings.Join(strings.Fields(l)," "))
		}
	}
	return strings.Join(labels,";")
}
func loadOnly68(t *testing.T, paths []string, mode string) ([]get68,int,int) {
	var out []get68
	var live,classes int
	for _,path:=range paths {
		x:=loadTrace68(t,path)
		base:=make([]*repIXPrefixIndex,len(x.Sets))
		for i,s:=range x.Sets {base[i]=repIXNewPrefixIndex(s.IDs,s.K0);classes+=len(s.IDs)}
		z,n:=form68(base,mode)
		out=append(out,z...)
		live+=n
	}
	return out,live,classes
}
func TestLR68Resident(t *testing.T) {
	f:=traces68(t)
	mode:=os.Getenv("LR68_RESIDENT_MODE")
	if mode=="" {t.Skip("set LR68_RESIDENT_MODE")}
	debug.FreeOSMemory()
	var lo, hi, after runtime.MemStats
	rss0:=rss68()
	runtime.ReadMemStats(&lo)
	when:=time.Now()
	keep, live, entries:=loadOnly68(t,f,mode)
	elapsed:=time.Since(when).Nanoseconds()
	runtime.ReadMemStats(&hi)
	debug.FreeOSMemory()
	runtime.ReadMemStats(&after)
	// Keep at least one probe observable after measuring; GC cannot delete
	// the tables. Each process has only its own mode resident here.
	if len(keep)==0||entries==0{t.Fatal("no dictionaries")}
	_,_,_ = keep[0].Get(bytes.Repeat([]byte{42},32))
	t.Logf("resident68\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%s\t%s",mode,len(keep),entries,live,
		int64(after.HeapAlloc)-int64(lo.HeapAlloc),hi.TotalAlloc-lo.TotalAlloc,hi.Mallocs-lo.Mallocs,elapsed,rss0,rss68())
	runtime.KeepAlive(keep)
}
