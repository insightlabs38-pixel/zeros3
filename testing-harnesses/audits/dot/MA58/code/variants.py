#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
m=set(sys.argv[3:])
def rep(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)

if 'history' in m:
    rep('''	newestT := map[string]time.Time{}
	latest := map[string]int32{}
	versions := map[string]map[int32]bool{}''','''	type historyState struct {
		stamp time.Time
		latest int32
		multiple bool
	}
	history:=map[string]historyState{}''')
    rep('''		if versions[k] == nil {
			versions[k] = map[int32]bool{}
		}
		versions[k][i] = true
		if t, ok := newestT[k]; !ok || lm.man.CreatedAt.After(t) {
			newestT[k], latest[k] = lm.man.CreatedAt, i
		}''','''		h,seen:=history[k]
		if !seen {
			history[k]=historyState{stamp:lm.man.CreatedAt,latest:i}
		} else {
			h.multiple = h.multiple || i != h.latest
			if lm.man.CreatedAt.After(h.stamp) {
				h.stamp,h.latest=lm.man.CreatedAt,i
			}
			history[k]=h
		}''')
    rep('''	for k, i := range latest {
		g.survives[i] = true
		if pol.Order == "newest" && len(versions[k]) > 1 {
			g.nodes[i].newest = true''','''	for _, h := range history {
		g.survives[h.latest] = true
		if pol.Order == "newest" && h.multiple {
			g.nodes[h.latest].newest = true''')

if 'ordinal' in m:
    rep('''	modeled := map[[32]byte]bool{}
	for _, nd := range g.nodes {
		modeled[nd.sha] = true
	}
	for sha, r := range recs {
		if modeled[sha] {''','''	for sha, r := range recs {
		if _,modeled := g.idx[sha]; modeled {''')

if 'outside' in m:
    a=s.index('func (s *Store) rgBuild(');b=s.index('func (g *rgGraph) extRefs(',a)
    z=s[a:b]
    assert z.count('var outside []manifestV1')==1
    z=z.replace('var outside []manifestV1','''type externalRoot struct {
		sha [32]byte
		chunks []chunkRef
	}
	var outside []externalRoot''')
    z=z.replace('outside = append(outside, lm.man)','outside = append(outside, externalRoot{sha,lm.man.Chunks})')
    z=z.replace('''	for _, man := range outside {
		sha, _ := decodeHexSHA256(man.ObjectSHA256)''','''	for _, root := range outside {
		sha:=root.sha''')
    z=z.replace('g.extRefs(man.Chunks)','g.extRefs(root.chunks)')
    s=s[:a]+z+s[b:]

if 'external' in m:
    a=s.index('func (g *rgGraph) extRefs(');b=s.index('// cdcOpt is',a)
    z=s[a:b]
    old='''	seen := map[[32]byte]bool{}
	for _, c := range chunks {
		sum, err := decodeHexSHA256(c.SHA256)
		if err != nil || seen[sum] {
			continue
		}
		seen[sum] = true
		if id, ok := g.cid[sum]; ok {
			g.ext[id]++
		} else {
			id := g.comp(sum, c.Length, g.s.physChunk(sum, c.Length, map[[32]byte]int64{}, g.pol.PriceCurrentStorage))
			g.ext[id]++
		}
	}'''
    assert z.count(old)==1
    z=z.replace(old,'''	seen := map[int32]bool{}
	for _, c := range chunks {
		sum, err := decodeHexSHA256(c.SHA256)
		if err != nil {
			continue
		}
		id, ok := g.cid[sum]
		if !ok {
			id = g.comp(sum, c.Length, g.s.physChunk(sum, c.Length, map[[32]byte]int64{}, g.pol.PriceCurrentStorage))
		}
		if !seen[id] {
			seen[id] = true
			g.ext[id]++
		}
	}''')
    s=s[:a]+z+s[b:]

if 'blob' in m:
    rep('''func (s *Store) authRecordBlob(r *authRecord) ([]byte, error) {
	var out []byte
	for _, p := range r.Pieces {''','''func (s *Store) authRecordBlob(r *authRecord) ([]byte, error) {
	var out []byte
	if len(r.Pieces) > 1 {
		// A length is a bounded allocation hint, never an authority over CAS.
		const maxHint = 4 << 20
		var n int64
		for _,p:=range r.Pieces {
			if p.Len<0 || p.Len>maxHint-n {
				n=0
				break
			}
			n+=p.Len
		}
		if n>0 {
			out=make([]byte,0,int(n))
		}
	}
	for _, p := range r.Pieces {''')

    a=s.index('func (s *Store) authRecordBlob(');b=s.index('// layoutLinear spreads',a)
    z=s[a:b].replace('return out, nil','if len(out)==0 {return nil,nil};return out,nil')
    s=s[:a]+z+s[b:]

if 'blobwrite' in m:
    a=s.index('func (w *rgBlob) Write(');b=s.index('func (w *rgBlob) align(',a)
    z=s[a:b]
    assert z.count('return len(p), nil')==1
    z=z.replace('(int, error) {', '(int, error) {\n\ttotal := len(p)',1).replace('return len(p), nil','return total, nil')
    s=s[:a]+z+s[b:]

if 'rank' in m:
    rep('''		return cmp.Or(cmp.Compare(b.n, a.n), bytes.Compare(g.nodes[a.u].sha[:], g.nodes[b.u].sha[:]))''','''		if a.n != b.n {
			return cmp.Compare(b.n,a.n)
		}
		return bytes.Compare(g.nodes[a.u].sha[:],g.nodes[b.u].sha[:])''')
    rep('''		return cmp.Or(cmp.Compare(score[b], score[a]), bytes.Compare(g.nodes[a].sha[:], g.nodes[b].sha[:]))''','''		if na,nb:=score[a],score[b];na!=nb {
			return cmp.Compare(nb,na)
		}
		return bytes.Compare(g.nodes[a].sha[:],g.nodes[b].sha[:])''')

if 'top' in m:
    anchor='// rgCandidates ranks the other live nodes'
    helper='''type rgCandidateRank struct { u int32; score int }

// rgBoundedCandidates retains the exact ordered shortlist without sorting
// every eligible node. Only use it for the normalized narrow candidate cap.
func (g *rgGraph) rgBoundedCandidates(scores map[int32]int, k int, eligible func(int32,int)(int,bool)) []int32 {
	var best [8]rgCandidateRank
	n:=0
	for u,v:= range scores {
		value,allowed:=eligible(u,v)
		if !allowed { continue }
		x:=rgCandidateRank{u,value}
		j:=n
		for j>0 {
			prev:=best[j-1]
			if prev.score>value || prev.score==value && bytes.Compare(g.nodes[prev.u].sha[:],g.nodes[u].sha[:])<=0 {
				break
			}
			j--
		}
		if j==k { continue }
		if n<k {n++}
		copy(best[j+1:n],best[j:n-1])
		best[j]=x
	}
	if n==0{return nil}
	out:=make([]int32,n)
	for i,b:=range best[:n]{out[i]=b.u}
	return out
}

'''
    rep(anchor,helper+anchor)
    rep('''	type cs struct {
		u int32
		n int
	}
	var all []cs''','''	if cap:=g.pol.Candidates;cap>0&&cap<=8 {
		return g.rgBoundedCandidates(score,cap,func(u int32,n int)(int,bool){
			un:=g.nodes[u]
			return n,(un.live||un.canon!=nil)&&un.obj!=nil&&g.canonOrderOK(v,u)
		})
	}
	type cs struct {
		u int32
		n int
	}
	var all []cs''')
    a=s.index('func (g *rgGraph) rgIndexedCandidates(');b=s.index('// generate adds',a)
    z=s[a:b]
    needle='	out := slices.Collect(maps.Keys(score))'
    assert z.count(needle)==1
    z=z.replace(needle,'''	if cap:=g.pol.Candidates;cap>0&&cap<=8 {
		return g.rgBoundedCandidates(score,cap,func(u int32,n int)(int,bool){
			if g.nodes[u].obj.key==target.obj.key {n++}
			return n,true
		}),nil
	}
'''+needle)
    s=s[:a]+z+s[b:]
Path(sys.argv[2]).write_text(s)
