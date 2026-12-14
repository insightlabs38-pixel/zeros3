from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a,b=s.index("func (s *Store) queryChunkRootMembership("),s.index("// readVerifiedManifestRows")
orig=s[a:b]
i=orig.index(chr(123)+chr(10))
head=orig[:i+2]+"""	if mode:=ma2990Order.Load();mode!=0{return s.ma2990OrderedMembership(own,q,mode)}
	return s.ma2990StockMembership(own,q)
}

"""
stock=orig.replace("func (s *Store) queryChunkRootMembership(","func (s *Store) ma2990StockMembership(",1)
alt=orig.replace("func (s *Store) queryChunkRootMembership(own rootRef, q []string)","func (s *Store) ma2990OrderedMembership(own rootRef, q []string, mode int32)",1)
assert alt!=orig
m="""	// Each distinct manifest once: the distinct q positions it names, or"""
assert alt.count(m)==1
alt=alt.replace(m,"""	var order []uint32
	if len(manList)>1 && len(manList)<1<<31 {
		st:=s.packSnap()
		if len(st.packs)>0 && len(st.packs)<=len(manList) {
			type rank struct{pack int32;off uint64}
			where:=make([]rank,len(manList))
			order=make([]uint32,len(manList))
			for i,k:=range manList {
				if loc,ok:=st.lookup(k.sha);ok{where[i]=rank{loc.pack+1,loc.off}}
				order[i]=uint32(i)
			}
			if mode==1{
				slices.SortFunc(order,func(a,b uint32)int{
					x,y:=where[a],where[b]
					if x.pack!=y.pack{return cmp.Compare(x.pack,y.pack)}
					if x.off!=y.off{return cmp.Compare(x.off,y.off)}
					return cmp.Compare(a,b)
				})
			}else{
				// Exact stable scatter by pack ID; zero is loose or absent.
				counts:=make([]int,len(st.packs)+1)
				for _,p:=range where{counts[p.pack]++}
				start:=0
				for i,n:=range counts{counts[i],start=start,start+n}
				for i,p:=range where{order[counts[p.pack]]=uint32(i);counts[p.pack]++}
			}
		}
	}
"""+m)
m="""		func(h *packHandles, i int) {
			k := manList[i]"""
assert alt.count(m)==1
alt=alt.replace(m,"""		func(h *packHandles, i int) {
			if order!=nil {i=int(order[i])}
			k := manList[i]""",1)
s=s[:a]+"""var ma2990Order atomic.Int32
var ma2990CountOpens atomic.Bool
var ma2990Opens atomic.Int64

"""+head+stock+alt+s[b:]
i,j=s.index("func (h *packHandles) open("),s.index("func (h *packHandles) open(")+8000
w=s[i:j]
old="f, err := openPack(st.packs[pack].path)"
assert w.count(old)==1
w=w.replace(old,old+"\n if err==nil && ma2990CountOpens.Load(){ma2990Opens.Add(1)}",1)
Path(sys.argv[2]).write_text(s[:i]+w+s[j:])
