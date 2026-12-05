from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text()
dst=Path(sys.argv[2]);dst.mkdir(parents=True,exist_ok=True)
def one(p,o,n):
    assert p.count(o)==1,(p.count(o),o[:80])
    return p.replace(o,n,1)
def scope(p,start,end,fn):
    a=p.index(start);b=p.index(end,a+len(start))
    return p[:a]+fn(p[a:b])+p[b:]

def rank(p,top=False,hint=False):
    def mod(s):
        if hint:
            s=one(s,"\tscore := map[int]int{}","""	history := m.byKey[m.order[i].bucket+"\\x00"+m.order[i].key]
	score := make(map[int]int, len(history))""")
            s=one(s,'range m.byKey[m.order[i].bucket+"\\x00"+m.order[i].key]',"range history")
        if top:
            s=one(s,"\ttype cs struct{ j, n int }","""	type cs struct{ j, n int }
	if k := m.pol.Candidates; k > 0 && k <= 8 {
		var best [8]cs
		nBest := 0
		for j, n := range score {
			if !m.canUseDeltaBase(j, windowed) {
				continue
			}
			if nBest == k {
				z := best[nBest-1]
				if n < z.n || n == z.n && j <= z.j {
					continue
				}
			}
			pos := min(nBest, k-1)
			for pos > 0 {
				z := best[pos-1]
				if n < z.n || n == z.n && j <= z.j {
					break
				}
				pos--
			}
			nBest = min(nBest+1, k)
			copy(best[pos+1:nBest], best[pos:nBest-1])
			best[pos] = cs{j,n}
		}
		if nBest == 0 {
			return nil
		}
		out := make([]int,nBest)
		for i := range out {
			out[i] = best[i].j
		}
		return out
	}""")
        return s
    return scope(p,"func (m *authMigrator) candidates(","func (m *authMigrator) canUseDeltaBase(",mod)

def ref_group(p,clear=False,ordered=False):
    def mod(s):
        if ordered:
            s=one(s,"""func (m *authMigrator) groupCDCRefs(idxs []int) map[[32]byte]int {
	inG := map[[32]byte]int{}""","""func (m *authMigrator) groupCDCRefs(idxs []int) map[[32]byte]int {
	inG, _ := m.groupCDCPlan(idxs,false)
	return inG
}

func (m *authMigrator) groupCDCPlan(idxs []int, keepFirst bool) (map[[32]byte]int, []authPiece) {
	inG := map[[32]byte]int{}
	var first []authPiece""")
            s=one(s,"\t\t\t\tseen[sum] = true\n\t\t\t\tinG[sum]++","""				seen[sum] = true
				if keepFirst && inG[sum] == 0 {
					first = append(first, authPiece{sum,c.Length})
				}
				inG[sum]++""")
            s=one(s,"\treturn inG\n}\n\n","\treturn inG, first\n}\n\n") if s.count("\treturn inG\n}\n\n")==1 else s
            # Replace the return in the new helper, never the compatibility wrapper.
            if "return inG, first" not in s:
                s=s.replace("\treturn inG\n}", "\treturn inG, first\n}",2)
                s=s.replace("\treturn inG, first\n}", "\treturn inG\n}",1)
            if s.count("return inG, first")!=1: raise ValueError("group return")
            s+="""func (m *authMigrator) groupReclaimableParts(inG map[[32]byte]int, first []authPiece) int64 {
	var bytes int64
	for _,c := range first {
		if m.refs[c.SHA] == inG[c.SHA] {
			bytes += m.s.physChunk(c.SHA,c.Len,m.phys,m.pol.PriceCurrentStorage)
		}
	}
	return bytes
}

"""
        if clear:
            s=one(s,"""	for _, i := range idxs {
		seen := map[[32]byte]bool{}""","""	seen := map[[32]byte]bool{}
	for _, i := range idxs {
		clear(seen)""")
        return s
    p=scope(p,"func (m *authMigrator) groupCDCRefs(","// groupReclaimable counts",mod)
    if ordered:
        p=scope(p,"func (m *authMigrator) planRepGroupsUnion(","func (m *authMigrator) recDepth(",lambda s:one(s,"""		allCDCRefs := m.groupCDCRefs(members)
		cdc := m.groupReclaimable(members, allCDCRefs)""","""		allCDCRefs, allFirst := m.groupCDCPlan(members,true)
		cdc := m.groupReclaimableParts(allCDCRefs,allFirst)"""))
    return p

def guarding(p):
    def mod(s):
        old="""		if all := m.groupChunkBytes(members); m.pol.RepSkipIfDeltaAtMost > 0 && deltaRatio >= 0 && all > 0 && float64(deltaRatio) <= m.pol.RepSkipIfDeltaAtMost*float64(all) {
			if cache != nil {
				cache.repAbort[kind] = true
				cache.rejected += len(members)
			}
			continue
		}"""
        new="""		if m.pol.RepSkipIfDeltaAtMost > 0 && deltaRatio >= 0 {
			all := m.groupChunkBytes(members)
			if all > 0 && float64(deltaRatio) <= m.pol.RepSkipIfDeltaAtMost*float64(all) {
				if cache != nil {
					cache.repAbort[kind] = true
					cache.rejected += len(members)
				}
				continue
			}
		}"""
        return one(s,old,new)
    return scope(p,"func (m *authMigrator) planRepGroupsUnion(","func (m *authMigrator) recDepth(",mod)

def built_price(p):
    def mod(s):
        o="""		if !abandoned {
			builtCDCRefs := m.groupCDCRefs(built)
			builtBound := int64(float64(m.groupReclaimable(built, builtCDCRefs)) * (1 - m.pol.MinSaving))"""
        n="""		builtCDCBytes := cdc
		if !abandoned {
			builtCDCRefs := m.groupCDCRefs(built)
			builtCDCBytes = m.groupReclaimable(built, builtCDCRefs)
			builtBound := int64(float64(builtCDCBytes) * (1 - m.pol.MinSaving))"""
        s=one(s,o,n)
        return one(s,"info.CDCBytes = m.groupReclaimable(built, m.groupCDCRefs(built))","info.CDCBytes = builtCDCBytes")
    return scope(p,"func (m *authMigrator) planRepGroupsUnion(","func (m *authMigrator) recDepth(",mod)

modes={"stock":src,"top":rank(src,top=True),"hint":rank(src,hint=True),
       "rank":rank(src,True,True),"clear":ref_group(src,clear=True),"union":ref_group(src,ordered=True),
       "group":ref_group(src,True,True),"guard":guarding(src),"reuse":built_price(src),"economics":built_price(guarding(src))}
args=sys.argv[3:] or list(modes)
if args[0]=="compose":
    p=src
    edits={"top":lambda p:rank(p,top=True),"hint":lambda p:rank(p,hint=True),"rank":lambda p:rank(p,True,True),
           "clear":lambda p:ref_group(p,clear=True),"union":lambda p:ref_group(p,ordered=True),
           "group":lambda p:ref_group(p,True,True),"guard":guarding,"reuse":built_price,"economics":lambda p:built_price(guarding(p))}
    for m in args[1:]:p=edits[m](p)
    (dst/"zeros3.go").write_text(p)
else:
    for m in args:
        d=dst/m;d.mkdir(exist_ok=True)
        (d/"zeros3.go").write_text(modes[m])
