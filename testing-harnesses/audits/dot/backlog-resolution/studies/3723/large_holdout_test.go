package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand"
	"reflect"
	"testing"
)

func TestBacklogNativeRepeatedPairRandom3660(t *testing.T) {
	rng := rand.New(rand.NewSource(3660))
	geo, _ := (VolumeGeometry{Block: 4096, Fanout: 16}).geo()
	for n := 0; n < 4096; n++ {
		store := map[volRef][]byte{}
		makeNode := func(x *volNode) volRef {
			b := x.encode()
			r := volRef{sum: sha256.Sum256(b), n: uint32(len(b)), level: uint8(x.level)}
			store[r] = b
			return r
		}
		leaves := make([]volChild, 4)
		for i := range leaves {
			var rows []volRow
			for pos := uint64(0); pos < geo.span(0); {
				take := min(uint64(1+rng.Intn(4)), geo.span(0)-pos)
				kind := uint8(rng.Intn(3))
				if kind != volHole {
					x := volRow{start: pos, n: take, kind: kind}
					if kind == volData {
						x.log = geo.blockLog
						x.clen = uint32(take << x.log)
						x.sum[0] = byte(i + 1)
						x.sum[1] = byte(rng.Intn(4))
					}
					rows = volAppendRow(rows, x)
				}
				pos += take
			}
			if len(rows) == 0 {
				continue
			}
			node := &volNode{geo: geo, level: 0, leaf: true, rows: rows}
			d, z := node.counts()
			leaves[i] = volChild{makeNode(node), d, z}
		}
		makeRoot := func() volRef {
			n := &volNode{geo: geo, level: 1}
			for slot := 0; slot < geo.fan(); slot++ {
				c := leaves[rng.Intn(len(leaves))]
				if c.ref.n != 0 {
					n.kids = append(n.kids, volKid{slot: slot, volChild: c})
				}
			}
			if len(n.kids) == 0 {
				return volRef{}
			}
			return makeNode(n)
		}
		a, b := makeRoot(), makeRoot()
		read := func(ref volRef) (*volNode, error) {
			p, ok := store[ref]
			if !ok || sha256.Sum256(p) != ref.sum || len(p) != int(ref.n) {
				return nil, fmt.Errorf("map")
			}
			return parseVolNode(p, geo, int(ref.level))
		}
		var flatten func(volRef, uint64) []volRow
		flatten = func(ref volRef, base uint64) []volRow {
			if ref.n == 0 {
				return nil
			}
			n, e := read(ref)
			if e != nil {
				t.Fatal(e)
			}
			var out []volRow
			if n.leaf {
				for _, x := range n.rows {
					x.start += base
					out = volAppendRow(out, x)
				}
			} else {
				span := geo.span(n.level - 1)
				for _, k := range n.kids {
					for _, x := range flatten(k.ref, base+uint64(k.slot)*span) {
						out = volAppendRow(out, x)
					}
				}
			}
			return out
		}
		var want []volPairRange
		volRowsDiffer(flatten(a, 0), flatten(b, 0), 0, geo.span(1), func(lo, hi uint64) { want = volAppendPairRange(want, volPairRange{lo, hi}) })
		got, _, e := volPairDiff(geo, a, b, 1, read, 1<<14)
		if e != nil || !reflect.DeepEqual(want, got) {
			t.Fatalf("paired stock diff %d want=%v got=%v error=%v", n, want, got, e)
		}
	}
}

func TestBacklogNativeRepeatedPairAdmission3723(t *testing.T){
 geo,_:=(VolumeGeometry{Block:65536,Fanout:16}).geo()
 store:=map[volRef][]byte{}
 add:=func(n *volNode)volChild{
   b:=n.encode();ref:=volRef{sum:sha256.Sum256(b),n:uint32(len(b)),level:uint8(n.level)}
   if _,e:=parseVolNode(b,geo,n.level);e!=nil{t.Fatal(e)}
   store[ref]=b;d,z:=n.counts();return volChild{ref,d,z}
 }
 leaf:=func(i byte)volChild{
  row:=volRow{start:0,n:1,kind:volData,log:geo.blockLog,clen:1<<geo.blockLog}
  row.sum[0]=i
  return add(&volNode{geo:geo,level:0,leaf:true,rows:[]volRow{row}})
 }
 parent:=func(level int,children ...volChild)volChild{
  n:=&volNode{geo:geo,level:level}
  for i,c:=range children{n.kids=append(n.kids,volKid{slot:i,volChild:c})}
  return add(n)
 }
 a,b,c,d:=leaf(1),leaf(2),leaf(3),leaf(4)
 left,right:=parent(1,a,b),parent(1,a,c)
 repeated:=parent(2,left,right)
 unique:=parent(2,left,parent(1,c,d))
 calls:=0
 read:=func(ref volRef)(*volNode,error){
   calls++
   b:=store[ref];if len(b)!=int(ref.n)||sha256.Sum256(b)!=ref.sum{return nil,fmt.Errorf("missing map")}
   return parseVolNode(b,geo,int(ref.level))
 }
 for _,q:=range []struct{root volRef;blocks uint64;want bool;maxCalls int}{{repeated.ref,1<<19,false,1},{repeated.ref,1<<20,true,3},{unique.ref,1<<20,false,3},{parent(2,left,left).ref,1<<19,true,1}}{
  calls=0;got,e:=volPairRepeatedTopology(q.root,q.blocks,read)
  if e!=nil||got!=q.want||calls>q.maxCalls{t.Fatal("bounded exact admission",q,got,calls,e)}
 }
 delete(store,right.ref)
 if got,e:=volPairRepeatedTopology(repeated.ref,1<<20,read);e==nil||got{t.Fatal("missing map did not fall back",got,e)}
}
