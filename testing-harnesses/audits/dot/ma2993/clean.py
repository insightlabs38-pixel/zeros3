from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("var ma2990Order")
b=s.index("func (s *Store) ma2990OrderedMembership(",a)
c=s.index("// readVerifiedManifestRows",b)
w=s[b:c].replace("func (s *Store) ma2990OrderedMembership(own rootRef, q []string, mode int32)","func (s *Store) queryChunkRootMembership(own rootRef, q []string)",1)
i,j=w.index("	var order []uint32"),w.index("	// Each distinct manifest once:")
w=w[:i]+"""	var order []uint32
	st := s.packSnap()
	if len(manList)<1<<31 && len(st.packs)<=len(manList) &&
		membershipPackChurn(st,len(manList),func(i int)[32]byte{return manList[i].sha}) {
		type rank struct {pack int32;off uint64}
		where:=make([]rank,len(manList))
		order=make([]uint32,len(manList))
		for i,k:=range manList {
			if loc,ok:=st.lookup(k.sha);ok {where[i]=rank{loc.pack+1,loc.off}}
			order[i]=uint32(i)
		}
		slices.SortFunc(order,func(a,b uint32)int{
			x,y:=where[a],where[b]
			if x.pack!=y.pack{return cmp.Compare(x.pack,y.pack)}
			if x.off!=y.off{return cmp.Compare(x.off,y.off)}
			return cmp.Compare(a,b)
		})
	}
"""+w[j:]
probe="""// membershipPackChurn estimates file-handle reuse on four bounded
// contiguous parts of the existing order. This is only a scheduling hint;
// the selected task still resolves and verifies the actual manifest.
func membershipPackChurn(st *packState,n int,digestAt func(int)[32]byte)bool{
	if n<768 || len(st.packs)<=packHandleSlots || remoteBodyCount.Load()!=0 {return false}
	for _,level:=range st.levels {if level.run!=nil{return false}}
	const width=64
	gains:=0
	for sample:=0;sample<4;sample++{
		start:=(n-width)*sample/3
		var cache [packHandleSlots]int32
		next,miss,positive:=0,0,0
		for i:=start;i<start+width;i++ {
			loc,ok:=st.lookup(digestAt(i))
			if !ok {continue}
			positive++
			tag:=loc.pack+1
			if slices.Contains(cache[:],tag){continue}
			miss++
			cache[next]=tag
			next=(next+1)%len(cache)
		}
		if positive>=width/2 && 5*miss>=positive{gains++}
	}
	return gains>=2
}

"""
s=s[:a]+probe+w+s[c:]
old="""	if err == nil && ma2990CountOpens.Load() {
		ma2990Opens.Add(1)
	}
"""
assert s.count(old)==1
s=s.replace(old,"",1)
assert "ma2990" not in s
Path(sys.argv[2]).write_text(s)
