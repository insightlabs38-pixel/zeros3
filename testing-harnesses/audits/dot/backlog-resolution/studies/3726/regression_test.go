package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"runtime"
	"reflect"
	"os"
	"sort"
	"testing"
	"time"
)

type testSparseSpan3660 struct {
	start, end, physical int64
	fill                 [4]byte
	kind                 uint16
}
type sparseInterior3660 struct {
	lo, hi  uint64
	pattern [4]byte
}

func coalesceAndroidFill3660(spans []testSparseSpan3660) []testSparseSpan3660 {
	out := make([]testSparseSpan3660, 0, len(spans))
	for _, x := range spans {
		if n := len(out); n > 0 && x.kind == 0xcac2 && out[n-1].kind == x.kind && out[n-1].end == x.start && out[n-1].fill == x.fill {
			out[n-1].end = x.end
		} else {
			out = append(out, x)
		}
	}
	return out
}
func stageSparseInteriors3660(w *VolumeWriter, spans []testSparseSpan3660) (st VolumeCommitStats, mapped int64, calls int, err error) {
	geo := w.view.geo
	bs := geo.block()
	var interior []sparseInterior3660
	for _, x := range spans {
		if x.kind != 0xcac2 || x.fill == ([4]byte{}) {
			continue
		}
		lo, hi := (x.start+bs-1)/bs, x.end/bs
		if lo < hi {
			interior = append(interior, sparseInterior3660{uint64(lo), uint64(hi), x.fill})
			mapped += (hi - lo) * bs
		}
	}
	if len(interior) == 0 {
		return
	}
	k := w.s.newVolSink(256<<10, &st)
	defer k.abort()
	patterns := map[[4]byte][32]byte{}
	chunkLen := max(int64(64<<10), bs)
	for _, x := range interior {
		if _, ok := patterns[x.pattern]; !ok {
			body := bytes.Repeat(x.pattern[:], int(chunkLen/4))
			sum := sha256.Sum256(body)
			if err = k.put(sum, body, false); err != nil {
				return
			}
			patterns[x.pattern] = sum
		}
	}
	per := uint64(chunkLen / bs)
	type key struct {
		level   int
		pattern [4]byte
	}
	full := map[key]volChild{}
	var build func(int, uint64) (volChild, error)
	build = func(level int, base uint64) (volChild, error) {
		calls++
		span := geo.span(level)
		end := base + span
		first := sort.Search(len(interior), func(i int) bool { return interior[i].hi > base })
		if first == len(interior) || interior[first].lo >= end {
			return volChild{}, nil
		}
		f := interior[first]
		covered := f.lo <= base && f.hi >= end
		fk := key{level, f.pattern}
		if covered {
			if v, ok := full[fk]; ok {
				return v, nil
			}
		}
		node := &volNode{geo: geo, level: level, leaf: level == 0}
		var n uint64
		if node.leaf {
			for _, x := range interior[first:] {
				if x.lo >= end {
					break
				}
				lo, hi := max(base, x.lo), min(end, x.hi)
				for pos := lo; pos < hi; {
					take := min(per, hi-pos)
					node.rows = volAppendRow(node.rows, volRow{start: pos - base, n: take, sum: patterns[x.pattern], clen: uint32(chunkLen), kind: volData, log: geo.blockLog})
					n += take
					pos += take
				}
			}
		} else {
			cs := geo.span(level - 1)
			for slot := 0; slot < geo.fan(); slot++ {
				x, e := build(level-1, base+uint64(slot)*cs)
				if e != nil {
					return volChild{}, e
				}
				if x.ref.n > 0 {
					node.kids = append(node.kids, volKid{slot: slot, volChild: x})
					n += x.data
				}
			}
		}
		if n == 0 {
			return volChild{}, nil
		}
		body := node.encode()
		ref := volRef{sum: sha256.Sum256(body), n: uint32(len(body)), level: uint8(level)}
		if _, e := parseVolNode(body, geo, level); e != nil {
			return volChild{}, e
		}
		if e := k.put(ref.sum, body, true); e != nil {
			return volChild{}, e
		}
		result := volChild{ref: ref, data: n}
		if covered {
			if n != span {
				return volChild{}, errRepMismatch
			}
			full[fk] = result
		}
		return result, nil
	}
	level := 0
	for geo.span(level) < geo.blocks(w.size) {
		level++
	}
	root, e := build(level, 0)
	if e != nil {
		err = e
		return
	}
	if root.data*uint64(bs) != uint64(mapped) {
		err = errRepMismatch
		return
	}
	if err = k.flush(); err != nil {
		return
	}
	w.s.vols.mu.Lock()
	w.view.tree = root
	w.capRefs = []volRef{root.ref}
	w.folded = true
	w.s.vols.mu.Unlock()
	return
}
func actualSpans3660(t *testing.T, wire []byte, size int64) []testSparseSpan3660 {
	t.Helper()
	if len(wire) < 28 || binary.LittleEndian.Uint32(wire) != 0xed26ff3a {
		t.Fatal("actual source sparse header")
	}
	block := int64(binary.LittleEndian.Uint32(wire[12:]))
	count := int(binary.LittleEndian.Uint32(wire[20:]))
	at := int(binary.LittleEndian.Uint16(wire[8:]))
	ch := int(binary.LittleEndian.Uint16(wire[10:]))
	var spans []testSparseSpan3660
	pos := int64(0)
	for i := 0; i < count; i++ {
		if at+ch > len(wire) {
			t.Fatal("header boundary")
		}
		kind := binary.LittleEndian.Uint16(wire[at:])
		n := int64(binary.LittleEndian.Uint32(wire[at+4:])) * block
		total := int(binary.LittleEndian.Uint32(wire[at+8:]))
		if total < ch || at+total > len(wire) || n <= 0 || n > size-pos {
			t.Fatal("wire span")
		}
		v := testSparseSpan3660{start: pos, end: pos + n, kind: kind, physical: int64(at + ch)}
		switch kind {
		case 0xcac1:
			if int64(total-ch) != n {
				t.Fatal("raw source range")
			}
		case 0xcac2:
			if total != ch+4 {
				t.Fatal("fill source range")
			}
			copy(v.fill[:], wire[at+ch:at+ch+4])
		case 0xcac3:
			if total != ch {
				t.Fatal("hole source range")
			}
		default:
			t.Fatal("unexpected source chunk")
		}
		spans = append(spans, v)
		pos += n
		at += total
	}
	if pos != size || at != len(wire) {
		t.Fatal("source complete")
	}
	return coalesceAndroidFill3660(spans)
}

type pairSource3660 struct {
	Name, Path   string
	WireSHA      string `json:"wire_sha"`
	Logical      int64
	ExternalFull bool `json:"external_full"`
}

func TestBacklogNativeRelativeClone3726(t *testing.T){
 b,e:=os.ReadFile("/tmp/zs-resume/studies/3654/out/producer.json");if e!=nil{t.Fatal(e)}
 var files []pairSource3660
 if e=json.Unmarshal(b,&files);e!=nil||len(files)!=2{t.Fatal(e)}
 for _,p:=range files{for _,bs:=range []int{4096,65536}{
  t.Run(fmt.Sprintf("%s-%d",p.Name,bs),func(t *testing.T){
   must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
   wire,e:=os.ReadFile(p.Path);must(e);if fmt.Sprintf("%x",sha256.Sum256(wire))!=p.WireSHA{t.Fatal("wire")}
   spans:=actualSpans3660(t,wire,p.Logical)
   s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
   g:=VolumeGeometry{Block:bs};w,e:=s.volumeCreateWriter(p.Logical,g);must(e);defer w.Close()
   func(){defer s.beginOp()();_,_,_,e=stageSparseInteriors3660(w,spans);must(e)}()
   var source *VolumeReader;var root *VolumeRoot
   if p.ExternalFull{root,e=w.Commit();must(e);must(w.Close());source,e=s.VolumeOpenReader(root.Volume,root.Gen);must(e);defer source.Close()}else{
    root=&VolumeRoot{Volume:w.vol,Gen:1,Size:p.Logical,Created:time.Now().UTC(),geo:w.view.geo,tree:w.view.tree.ref,Data:w.view.tree.data,Zero:w.view.tree.zero};root.seal();source=&VolumeReader{s:s,root:root,view:w.view}
   }
   geo:=root.geo;blocks:=geo.blocks(p.Logical);level:=int(root.tree.level)
   offsetBlocks:=geo.span(max(0,level-1))
   type savedClone struct{root *VolumeRoot; digest []byte;size int64}
   var saved []savedClone
   for _,case0:=range []struct{from,to,n uint64}{{0,offsetBlocks,blocks},{3,offsetBlocks+3,blocks-7}}{
    c:=VolumeClone{From:int64(case0.from)<<geo.blockLog,Off:int64(case0.to)<<geo.blockLog,Len:int64(case0.n)<<geo.blockLog}
    dstSize:=c.Off+c.Len+int64(17*bs)
    makeClone:=func(old bool)(*VolumeWriter,time.Duration,uint64){
     d,e:=s.volumeCreateWriter(dstSize,g);must(e)
     runtime.GC();var a,z runtime.MemStats;runtime.ReadMemStats(&a);start:=time.Now()
     if old{must(d.stockClone3661(source,[]VolumeClone{c}))}else{must(d.Clone(source,[]VolumeClone{c}))}
     elapsed:=time.Since(start);runtime.ReadMemStats(&z)
     if !old{
      if !d.folded||len(d.pend)!=0||len(d.dirty)!=0||len(d.capRefs)!=1||d.capRefs[0]!=d.view.tree.ref{t.Fatal("native graft not adopted",c)}
      found:=false;for _,x:=range s.captureVolumes(nil).roots{if x.key==d.vol+"/uncommitted"&&len(x.refs)==1&&x.refs[0]==d.view.tree.ref{found=true}}
      if !found{t.Fatal("graft capture")}
     }
     return d,elapsed,z.TotalAlloc-a.TotalAlloc
    }
    d,elapsed,alloc:=makeClone(false)
    // Actual sparse source selected bytes and hole/data boundaries, plus unselected zero controls.
    offsets:=[]int64{0,c.Off-1,c.Off,c.Off+int64(bs)-3,c.Off+c.Len-1,c.Off+c.Len,dstSize-1}
    for _,span:=range spans{for _,o:=range []int64{span.start-1,span.start,span.start+int64(bs),span.end-1,span.end}{if o>=c.From&&o<c.From+c.Len{offsets=append(offsets,c.Off+o-c.From)}}}
    check:=func(r io.ReaderAt){
     for _,o:=range offsets{
      if o<0||o>=dstSize{continue};n:=min(int64(4097),dstSize-o)
      want,got:=make([]byte,n),make([]byte,n)
      lo,hi:=max(o,c.Off),min(o+n,c.Off+c.Len)
      if lo<hi{nr,e:=source.ReadAt(want[lo-o:hi-o],c.From+lo-c.Off);must(e);if int64(nr)!=hi-lo{t.Fatal("source short")}}
      nr,e:=r.ReadAt(got,o);must(e);if int64(nr)!=n||!bytes.Equal(got,want){t.Fatal("selected range",o,c)}
     }
    }
    check(d)
    if p.ExternalFull{
     stock,oldWall,oldAlloc:=makeClone(true)
     dr,e:=d.Commit();must(e);sr,e:=stock.Commit();must(e);must(d.Close());must(stock.Close())
     x,e:=s.VolumeOpenReader(dr.Volume,dr.Gen);must(e);y,e:=s.VolumeOpenReader(sr.Volume,sr.Gen);must(e)
     h1,h2:=sha256.New(),sha256.New();_,e=io.Copy(h1,io.NewSectionReader(x,0,dstSize));must(e);_,e=io.Copy(h2,io.NewSectionReader(y,0,dstSize));must(e)
     if !bytes.Equal(h1.Sum(nil),h2.Sum(nil)){t.Fatal("stock logical clone identity")}
     // Verify data/zero allocation counts, not only bytes.
     if dr.Data!=sr.Data||dr.Zero!=sr.Zero{t.Fatal("stock map counts")}
     var xe,ye []VolumeExtent;must(x.Extents(func(v VolumeExtent)error{xe=append(xe,v);return nil}));must(y.Extents(func(v VolumeExtent)error{ye=append(ye,v);return nil}));if !reflect.DeepEqual(xe,ye){t.Fatal("stock exact allocation kinds",xe,ye)}
     saved=append(saved,savedClone{dr,h1.Sum(nil),dstSize},savedClone{sr,h2.Sum(nil),dstSize})
     must(x.Close());must(y.Close());t.Logf("actual medium relative clone source=%d destination=%d old=%s/%d new=%s/%d",p.Logical,dstSize,oldWall,oldAlloc,elapsed,alloc)
    }else{
     must(d.Close());t.Logf("actual giant private selected relative clone bytes=%d dest=%d new=%s/%d; no giant publish",p.Logical,dstSize,elapsed,alloc)
    }
   }
   if p.ExternalFull{
    // Misalignment must retain ordinary semantics, not attempt a huge speculative scan.
    d,e:=s.volumeCreateWriter(p.Logical+int64(bs),g);must(e)
    c:=VolumeClone{From:0,Off:int64(bs),Len:p.Logical}
    used,e:=d.tryRelativeClone(source,[]VolumeClone{c});if used||e!=nil{t.Fatal("unaligned admission")}
    must(d.Close());must(source.Close());must(s.VolumeDelete(root.Volume))
    for _,q:=range saved{r,e:=s.VolumeOpenReader(q.root.Volume,q.root.Gen);must(e);h:=sha256.New();_,e=io.Copy(h,io.NewSectionReader(r,0,q.size));must(e);if !bytes.Equal(h.Sum(nil),q.digest){t.Fatal("source-retired recipient SHA")};must(r.Close())}
    v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
   }
  })
 }}
}
func TestBacklogNativeRelativeCloneKinds3726(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 g:=VolumeGeometry{Block:4096,Fanout:16}
 const bs=4096
 w,e:=s.volumeCreateWriter(2048*bs,g);must(e)
 data:=bytes.Repeat([]byte{0x46,0x52,0x11,0x29},bs/4)
 for i:=0;i<400;i++{
  off:=int64(i*3*bs)
  if i%2==0{must(w.WriteZeroes(off,bs))}else{n,e:=w.WriteAt(data,off);must(e);if n!=bs{t.Fatal("short write")}}
 }
 root,e:=w.Commit();must(e);must(w.Close())
 r,e:=s.VolumeOpenReader(root.Volume,root.Gen);must(e)
 if len(root.runs)!=0||root.Zero==0||root.Data==0{t.Fatal("control needs mixed native tree")}
 c:=VolumeClone{From:3*bs,Off:259*bs,Len:1500*bs}
 d,e:=s.volumeCreateWriter(2048*bs,g);must(e)
 old,e:=s.volumeCreateWriter(2048*bs,g);must(e)
 must(d.Clone(r,[]VolumeClone{c}));if !d.folded||len(d.capRefs)!=1{t.Fatal("mixed control no graft")}
 must(old.stockClone3661(r,[]VolumeClone{c}))
 a,e:=d.Commit();must(e);must(d.Close());b,e:=old.Commit();must(e);must(old.Close())
 must(r.Close());must(s.VolumeDelete(root.Volume))
 ra,e:=s.VolumeOpenReader(a.Volume,a.Gen);must(e);rb,e:=s.VolumeOpenReader(b.Volume,b.Gen);must(e)
 ha,hb:=sha256.New(),sha256.New();_,e=io.Copy(ha,io.NewSectionReader(ra,0,ra.Size()));must(e);_,e=io.Copy(hb,io.NewSectionReader(rb,0,rb.Size()));must(e)
 var x,y []VolumeExtent;must(ra.Extents(func(v VolumeExtent)error{x=append(x,v);return nil}));must(rb.Extents(func(v VolumeExtent)error{y=append(y,v);return nil}))
 if !bytes.Equal(ha.Sum(nil),hb.Sum(nil))||!reflect.DeepEqual(x,y)||a.Zero!=b.Zero||a.Data!=b.Data||a.Zero==0||a.Data==0{t.Fatal("exact mixed allocation clone")}
 must(ra.Close());must(rb.Close());v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
}
