from pathlib import Path
p=Path("ma728/source/zeros3.go")
s=p.read_text()
a='func (v *nsView[V]) next() bool {\n'
assert s.count(a)==1
# Keep the control compiler shape and the candidate separate from MA726.
p.write_text(s.replace(a,'''var ma728Singleton bool

'''+a+'''	if ma728Singleton && v.base.t == nil && len(v.layers) == 1 {
		it := v.layers[0]
		for it.valid() {
			row := it.cur()
			it.next()
			if !v.dead(row.v) {
				v.key = append(v.key[:0], row.k...)
				v.val, v.from = row.v, 0
				return true
			}
		}
		return false
	}
'''))
s=Path("ma724/source/ma724_test.go").read_text()
s=s.replace('"os"','"fmt"\n "os"').replace('ma722WordCompare','ma728Singleton').replace('MA724','MA728').replace('word=%t','fast=%t').replace('[]string{"go", "z"}','[]string{"go", "z", "s"}')
s=s.replace('root := t.TempDir()', '''for i := range 1440 {
 groups["s"] = append(groups["s"], fmt.Sprintf("s/%04d", i))
}
root := t.TempDir()''')
a='\t\tmustOK(t, r.Close())'
assert s.count(a)==1
s=s.replace(a,'''		var saved []namespaceObject
		for round := range 7 {
			arms:=[]bool{false,true,false}
			if round%2!=0 { arms=[]bool{true,false,true} }
			for slot, fast:=range arms {
				ma728Singleton=fast
				runtime.GC()
				start,c0:=time.Now(),df61CPU()
				var rows []namespaceObject
				for range 16 {
					rows,e=r.snapshotNamespace()
					mustOK(t,e)
				}
				wall,cpu:=time.Since(start),df61CPU()-c0
				if len(rows)!=4320 { t.Fatalf("snapshot length %d",len(rows)) }
				if saved==nil { saved=rows } else if !slices.Equal(rows,saved) { t.Fatal("snapshot differs") }
				t.Logf("MA728 cohort=snapshot checkpoint=%t page=0 round=%d slot=%d fast=%t cpu_us=%d wall_us=%d alloc_B=0",ckpt,round,slot,fast,cpu.Microseconds(),wall.Microseconds())
			}
		}
'''+a)
# Compare equivalent snapshots only inside the same open. Entries have pointer identity for
# overlay snapshots but disk decoding may produce new pointers, so compare stable fields.
s=s.replace('!slices.Equal(rows,saved)','!slices.EqualFunc(rows,saved,func(a,b namespaceObject)bool{return a.bucket==b.bucket && a.key==b.key && a.entry.manifestUUID==b.entry.manifestUUID})')
Path("ma728/source/ma728_test.go").write_text(s)
