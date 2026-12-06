package main

import (
	"fmt"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
)

type event75 struct {
	seq,id,file int
	size,off,n int64
	inflight int64
	reads,physical,hits int64
}
type packFile75 struct {id int;size int64}
var trace75On atomic.Bool
var seq75 atomic.Uint64
var id75 atomic.Uint64
var trace75 struct {
	sync.Mutex
	files map[string]packFile75
	events []event75
}
func trace75Begin(w *packWindows,path string,off,n int64) *event75 {
	if !trace75On.Load() {return nil}
	id:=w.lr75id.Load()
	if id==0 {
		allocated:=id75.Add(1)
		w.lr75id.CompareAndSwap(0,allocated)
		id=w.lr75id.Load()
	}
	s:=int(seq75.Add(1))
	depth:=w.lr75pending.Add(1)
	trace75.Lock()
	a,ok:=trace75.files[path]
	if !ok {
		r,e:=os.Stat(path); n:=int64(-1);if e==nil{n=r.Size()}
		a=packFile75{len(trace75.files)+1,n}
		trace75.files[path]=a
	}
	trace75.Unlock()
	return &event75{seq:s,id:int(id),file:a.id,size:a.size,off:off,n:n,inflight:depth}
}
func trace75End(w *packWindows,e *event75) {
	if e==nil{return}
	w.mu.Lock()
	e.reads,e.physical,e.hits=w.Reads,w.Bytes,w.Hits
	w.mu.Unlock()
	w.lr75pending.Add(-1)
	trace75.Lock()
	trace75.events=append(trace75.events,*e)
	trace75.Unlock()
}
func capture75(t *testing.T,label string,fn func()){
	t.Helper()
	trace75.Lock()
	trace75.files=map[string]packFile75{}
	trace75.events=nil
	trace75.Unlock()
	trace75On.Store(true)
	fn()
	trace75On.Store(false)
	trace75.Lock();defer trace75.Unlock()
	sort.Slice(trace75.events,func(i,j int)bool{return trace75.events[i].seq<trace75.events[j].seq})
	if len(trace75.events)==0{t.Fatal(label,"no native pack demands")}
	fmt.Printf("TRACE75\t%s\tspan\trequest\tpack\tfile_size\toff\tn\tactive\treads\tstored_bytes\thits\n",label)
	for _,a:=range trace75.events{
		fmt.Printf("TRACE75\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n",label,a.seq,a.id,a.file,a.size,a.off,a.n,a.inflight,a.reads,a.physical,a.hits)
	}
}
func TestLR75SignedDemand(t *testing.T) {
	label:=os.Getenv("LR75_SIGNED_LABEL")
	if label=="" {label="signed"}
	capture75(t,label,func(){TestMA123Signed(t)})
}
