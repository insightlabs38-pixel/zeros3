from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a,b=s.index("func (s *Store) queryChunkRootMembership("),s.index("// readVerifiedManifestRows")
base=s[a:b]
v=base.replace("func (s *Store) queryChunkRootMembership(","func (s *Store) ma2988TaggedMembership(",1)
i,j=v.index("\n\t// Each distinct manifest once:"),v.index("\n\t// Root identities are formed")
v=v[:i]+'''
	if len(manList)>=1<<29 || len(q)>=1<<30 {
		return s.ma2988OldOrdinalMembership(own,q)
	}
	// Bit 31 distinguishes a per-worker spill. Singletons are inline;
	// empty and unreadable manifests both contribute no hits.
	const spillFlag uint32=1<<31
	const slotMask uint32=(1<<29)-1
	type workerHits struct {
		handles *packHandles
		id uint32
		spill [][]int32
	}
	var workers [4]*workerHits
	var count atomic.Uint32
	codes:=make([]uint32,len(manList))
	parallelForState(len(manList),min(maintWorkers(),4),16,func()*workerHits{
		id:=count.Add(1)-1
		w:=&workerHits{id:id,handles:&packHandles{scratch:true}}
		workers[id]=w
		return w
	},func(w *workerHits){w.handles.close()},func(w *workerHits,i int){
		k:=manList[i]
		rows,chunks,err:=s.readVerifiedManifestRows(k.id,k.sha,w.handles)
		if err!=nil{return}
		var tiny [8]int32
		got:=tiny[:0]
		for r:=0;r+manifestBinChunk<=len(rows);r+=manifestBinChunk{
			if p:=bin.find([32]byte(rows[r:r+32]));p>=0 {got=append(got,int32(bin.lens[p]))}
		}
		for _,c:=range chunks{
			if z:=probe(c.SHA256);z>=0{got=append(got,z)}
		}
		if len(got)>1 {slices.Sort(got);got=slices.Compact(got)}
		switch len(got){
		case 0: return
		case 1: codes[i]=uint32(got[0])+1
		default:
			s:=uint32(len(w.spill))
			w.spill=append(w.spill,slices.Clone(got))
			codes[i]=spillFlag | w.id<<29 | s
		}
	})
'''+v[j:]
old="""	gotFor := func(i int32) []int32 {
		if !readable[i] {
			return nil
		}
		return hits[i]
	}"""
assert v.count(old)==1
v=v.replace(old,"""	var single [1]int32
	gotFor := func(i int32) []int32 {
		c:=codes[i]
		if c==0 {return nil}
		if c&spillFlag!=0 {return workers[(c>>29)&3].spill[c&slotMask]}
		single[0]=int32(c-1)
		return single[:]
	}""",1)
old=base.replace("func (s *Store) queryChunkRootMembership(","func (s *Store) ma2988OldOrdinalMembership(",1)
idx=base.index("{\n")
wrapper=base[:idx+2]+'''	if ma2988Tagged.Load(){return s.ma2988TaggedMembership(own,q)}
	return s.ma2988OldOrdinalMembership(own,q)
}

'''
Path(sys.argv[2]).write_text(s[:a]+"var ma2988Tagged atomic.Bool\n\n"+wrapper+old+v+s[b:])
