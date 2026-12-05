from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
root=Path(sys.argv[2])
for mode in ("ids-encode","ids-decode","layout","feature-hint","feature-exact","selected"):
    a=s
    def only(b,c):
        global a
        assert a.count(b)==1,(mode,b[:60],a.count(b))
        a=a.replace(b,c)
    if mode in ("ids-encode","selected"):
        prefix="""// encodeCandSet writes shortlist node identities without allocating a
// temporary digest vector. The wire order remains the graph's input order.
func (g *rgGraph) cacheNodeIDs(w *rgPW, ids []int32) {
	w.u(uint64(len(ids)))
	for _, id := range ids {
		w.sha(g.nodes[id].sha)
	}
}

"""
        x="func (g *rgGraph) encodeCandSet(cs rgCandSet) []byte {"
        only(x,prefix+x)
        for node in ("cs.singles","m","o.bases","o.enc"):
            # Only the targeted encode routines; other users retain nodeSHAs.
            beg=a.index(x)
            end=a.index("// ---- transitions",beg)
            curr=a[beg:end]
            old=f"w.shas(g.nodeSHAs({node}))"
            assert curr.count(old)==1,(mode,node,curr.count(old))
            a=a[:beg]+curr.replace(old,f"g.cacheNodeIDs(&w, {node})")+a[end:]
    if mode in ("ids-decode","selected"):
        x="func (g *rgGraph) decodeCandSet(b []byte) (rgCandSet, bool) {"
        prefix="""// cacheNodeIDsView consumes the same checked digest-list wire fields but
// avoids materializing an array of copies to resolve immediately by key.
func (r *rgPR) cacheNodeIDsView() []byte {
	n := r.n(32) * 32
	b := r.b[:n]
	r.b = r.b[n:]
	return b
}

func (g *rgGraph) cacheNodeOrdinals(b []byte) ([]int32, bool) {
	out := make([]int32, len(b)/32)
	for i := range out {
		s := [32]byte(b[i*32 : i*32+32])
		id, ok := g.idx[s]
		if !ok {
			return nil, false
		}
		out[i] = id
	}
	return out, true
}

"""
        only(x,prefix+x)
        only("""	ss := r.shas()
	sets := make([][][32]byte, r.n(1))
	for k := range sets {
		sets[k] = r.shas()
	}""","""	ss := r.cacheNodeIDsView()
	sets := make([][]byte, r.n(1))
	for k := range sets {
		sets[k] = r.cacheNodeIDsView()
	}""")
        only("if cs.singles, ok = g.nodeIdx(ss); !ok {", "if cs.singles, ok = g.cacheNodeOrdinals(ss); !ok {")
        beg=a.index("func (g *rgGraph) decodeCandSet(")
        end=a.index("// writeLayout",beg)
        assert a[beg:end].count("m, ok := g.nodeIdx(s)")==1
        a=a[:beg]+a[beg:end].replace("m, ok := g.nodeIdx(s)","m, ok := g.cacheNodeOrdinals(s)")+a[end:]
        beg=a.index("func (g *rgGraph) decodeOptions(")
        end=a.index("// ---- transitions",beg)
        seg=a[beg:end]
        assert seg.count("g.nodeIdx(r.shas())")==2
        a=a[:beg]+seg.replace("g.nodeIdx(r.shas())","g.cacheNodeOrdinals(r.cacheNodeIDsView())")+a[end:]
    if mode in ("layout","selected"):
        x="func (r *rgPR) layout(o *rgOpt) bool {"
        beg=a.index(x)
        end=a.index("// encodeOptions",beg)
        seg=a[beg:end]
        def change(old,size,arg):
            global seg
            assert seg.count(old)==1,(mode,old)
            new=f"""nBlocks := r.n({size})
	if nBlocks <= 2048 {{
		{arg} = slices.Grow({arg}, nBlocks)
	}}
	for range nBlocks"""
            if arg=="o.hdr":
                new=new.replace("nBlocks","nHdr")
            if arg=="o.dictN":
                new=new.replace("nBlocks","nDict")
            if arg=="*dst":
                new=new.replace("nBlocks","nCopy")
            seg=seg.replace(old,new)
        change("for range r.n(1) {\n\t\tp :=","1","o.hdr") if False else None
        for old,new in (
         ("\tfor range r.n(1) {\n\t\tp :=", "\tnHdr := r.n(1)\n\tif nHdr <= 2048 {\n\t\to.hdr = slices.Grow(o.hdr, nHdr)\n\t}\n\tfor range nHdr {\n\t\tp :="),
         ("\tfor range r.n(4) {\n\t\tt :=", "\tnUnits := r.n(4)\n\tif nUnits <= 2048 {\n\t\to.units = slices.Grow(o.units, nUnits)\n\t}\n\tfor range nUnits {\n\t\tt :="),
         ("\t\tfor range r.n(4) {\n\t\t\tc :=", "\t\tnCopy := r.n(4)\n\t\tif nCopy <= 2048 {\n\t\t\t*dst = slices.Grow(*dst, nCopy)\n\t\t}\n\t\tfor range nCopy {\n\t\t\tc :="),
         ("\tfor range r.n(1) {\n\t\to.dictN", "\tnDict := r.n(1)\n\tif nDict <= 2048 {\n\t\to.dictN = slices.Grow(o.dictN, nDict)\n\t}\n\tfor range nDict {\n\t\to.dictN")):
            assert seg.count(old)==1
            seg=seg.replace(old,new)
        seg=seg.replace("	np := uint64(len(o.pieces))","	// Reserve common proven counts; unusually wide tables retain gradual growth.\n\tnp := uint64(len(o.pieces))")
        a=a[:beg]+seg+a[end:]
    if mode in ("feature-hint","feature-exact"):
        target="""func (e *rgFeatEntry) encode() []byte {
	var w rgPW"""
        if mode=="feature-hint":
            only(target,target+"""
	n := len(e.sk) + len(e.feats) + len(e.sparse) + len(e.prices)
	if n >= 32 && n <= 1<<20 {
		w.b = make([]byte, 0, 24+9*len(e.sk)+12*len(e.feats)+9*len(e.sparse)+2*len(e.prices))
	}""")
        else:
            prefix="""func rgFeatUBytes(x uint64) int { return max(1, (bits.Len64(x)+6)/7) }
func rgFeatIBytes(x int64) int { return rgFeatUBytes(uint64(x)<<1 ^ uint64(x>>63)) }

func (e *rgFeatEntry) wireBytes() int {
	n := rgFeatUBytes(uint64(len(e.sk))) + rgFeatUBytes(uint64(len(e.feats))) +
		rgFeatUBytes(uint64(len(e.sparse))) + rgFeatUBytes(uint64(len(e.prices))) +
		rgFeatUBytes(uint64(e.lvl)) + 2
	for _, k := range e.sk {
		n += rgFeatUBytes(k)
	}
	var prev uint32
	for _, f := range e.feats {
		n += rgFeatUBytes(f.h) + rgFeatIBytes(int64(f.pos)-int64(prev)) + rgFeatUBytes(uint64(f.lvl))
		prev = f.pos
	}
	for _, k := range e.sparse {
		n += rgFeatUBytes(k)
	}
	for _, p := range e.prices {
		n += rgFeatIBytes(p)
	}
	return n
}

"""
            only(target,prefix+target+"""
	n := len(e.sk) + len(e.feats) + len(e.sparse) + len(e.prices)
	if n >= 32 && n <= 1<<20 {
		w.b = make([]byte, 0, e.wireBytes())
	}""")
    d=root/mode
    d.mkdir(parents=True,exist_ok=True)
    (d/"zeros3.go").write_text(a)
