package main

type count945 map[[32]byte]int32
type projection945 struct {
	total  count945
	byBody map[[32]byte]count945
	roots  int
	edges  int
}

func add945(m count945, x manifestV1) error {
	seen := map[[32]byte]bool{}
	for _, c := range x.Chunks {
		sum, e := decodeHexSHA256(c.SHA256)
		if e != nil {
			return e
		}
		if !seen[sum] {
			m[sum]++
			seen[sum] = true
		}
	}
	return nil
}
func project945(s *Store) (projection945, error) {
	p := projection945{total: count945{}, byBody: map[[32]byte]count945{}}
	e := s.eachLiveManifest(nil, func(lm liveMan) error {
		sha, e := decodeHexSHA256(lm.man.ObjectSHA256)
		if e != nil {
			return e
		}
		if lm.man.TotalLength < 1 {
			return nil
		}
		p.roots++
		m := p.byBody[sha]
		if m == nil {
			m = count945{}
			p.byBody[sha] = m
		}
		uniq := count945{}
		if e = add945(uniq, lm.man); e != nil {
			return e
		}
		for sum, n := range uniq {
			m[sum] += n
			p.total[sum] += n
			p.edges++
		}
		return nil
	})
	return p, e
}
func (p projection945) scoped(g *rgGraph) count945 {
	sub := count945{}
	for id := range g.idx {
		for sum, n := range p.byBody[id] {
			sub[sum] += n
		}
	}
	return sub
}
func nativeCount945(g *rgGraph, k [32]byte) int32 {
	if n, ok := g.cid[k]; ok {
		return g.ext[n]
	}
	return g.extOnly[k]
}
