#!/usr/bin/env python3
from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text()
target=Path(sys.argv[2])
modes=set(sys.argv[3:])
assert modes <= {"stream","bucket","reuse","typed","rebase"}
assert not ("stream" in modes and "bucket" in modes)
def section(a,b):
    lo=src.index(a)
    hi=src.index(b,lo+len(a))
    return lo,hi,src[lo:hi]
def once(s,old,new):
    assert s.count(old)==1, old
    return s.replace(old,new)
if "stream" in modes or "bucket" in modes:
    lo,hi,s=section("func (s *Store) AuthorityRevertAll(","\n// authLowerFloor")
    init="\tdepth := make(map[[32]byte]byte, len(files))"
    s=once(s,init,init+"\n\tvar levels uint8")
    s=once(s,"\t\t\tdepth[f] = r.Depth","\t\t\tdepth[f] = r.Depth\n\t\t\tlevels |= 1 << r.Depth")
    a=s.index("\torder := slices.Collect")
    b=s.index("\tlowered, err :=",a)
    s=s[:a]+'''	if err := authVisitRetireOrder(files, depth, levels, func(sha [32]byte) error {
		if err := s.authRetire(sha); err != nil {
			return err
		}
		rep.Retired++
		return nil
	}); err != nil {
		return rep, err
	}
'''+s[b:]
    helper='''
// authVisitRetireOrder consumes authFiles' ascending unique SHA list. depth
// is its subset of readable records and only has canonical depth values.
func authVisitRetireOrder(files [][32]byte, depth map[[32]byte]byte, levels uint8, visit func([32]byte) error) error {
	if levels == 0 {
		return nil
	}
	if levels & (levels-1) == 0 && len(depth) == len(files) {
		for _, sha := range files {
			if err := visit(sha); err != nil { return err }
		}
		return nil
	}
'''
    if "stream" in modes:
        helper+='''	for d := authHardDepth; d >= 0; d-- {
		if levels & (1<<d) == 0 {
			continue
		}
		for _, sha := range files {
			if rank, ok := depth[sha]; ok && int(rank) == d {
				if err := visit(sha); err != nil { return err }
			}
		}
	}
	return nil
}
'''
    else:
        helper+='''	var counts [authHardDepth+1]int
	for _, rank := range depth {
		counts[rank]++
	}
	var next [authHardDepth+1]int
	pos := 0
	for d := authHardDepth; d >= 0; d-- {
		next[d] = pos
		pos += counts[d]
	}
	order := make([][32]byte, len(depth))
	for _, sha := range files {
		if rank, ok := depth[sha]; ok {
			order[next[rank]] = sha
			next[rank]++
		}
	}
	for _, sha := range order {
		if err := visit(sha); err != nil { return err }
	}
	return nil
}
'''
    src=src[:lo]+s+helper+src[hi:]
if "reuse" in modes:
    lo,hi,s=section("func (s *Store) materializeCDC(","\nfunc (s *Store) authorityStorage(")
    s=once(s,"""	h := sha256.New()
	for _, c := range man.Chunks {
		buf := make([]byte, c.Length)""","""	h := sha256.New()
	var buf []byte
	for _, c := range man.Chunks {
		// CAS staging consumes every chunk synchronously, retaining only its
		// staged file. It is safe to reuse these bytes after staging.
		if int64(cap(buf)) < c.Length {
			buf = make([]byte, c.Length)
		} else {
			buf = buf[:c.Length]
		}""")
    src=src[:lo]+s+src[hi:]
if "typed" in modes:
    lo,hi,s=section("func (s *Store) authorityStorage(","\n// AuthRebaseReport")
    a=s.index("\t\tchunks, err := s.authRecordChunks(r)")
    b=s.index("\n\t}\n\tst.ComponentCount",a)
    s=s[:a]+'''		root := st.DependencyOnly != nil && rr.authRoots[r.SHA]
		if r.Form != authFormRep {
			// Pin/delta components already carry verified-width digests.
			for _, p := range r.Pieces {
				components.add(p.SHA, p.Len)
				if root {
					rr.directChunks.put(p.SHA, p.Len)
				}
			}
			continue
		}
'''+s[a:b].replace("if st.DependencyOnly != nil && rr.authRoots[r.SHA] {","if root {")+s[b:]
    src=src[:lo]+s+src[hi:]
if "rebase" in modes:
    a,b,s=section("func (s *Store) authorityRebase(","\nfunc (s *Store) applyAuthorityRebase(")
    s=once(s,"\tcomponentRefs := make(map[[32]byte]int)","\tcomponentRefs := make(map[[32]byte]int)\n\tvar refWork authRebaseRefWork")
    x=s.index("\t\trefs, err := s.authRecordChunks(rec)")
    y=s.index("\n\t}\n\tconst maxObject",x)
    s=s[:x]+"""		if err := s.authRebaseCountRefs(rec, componentRefs, &refWork); err != nil {
			return report, err
		}
"""+s[y:]
    before="""
type authRebaseRefWork struct{ seen map[[32]byte]bool }

func (s *Store) authRebaseCountRefs(rec *authRecord, componentRefs map[[32]byte]int, work *authRebaseRefWork) error {
	if work.seen == nil || len(work.seen) > 1024 {
		work.seen = make(map[[32]byte]bool)
	} else {
		clear(work.seen)
	}
	add := func(sum [32]byte) {
		if !work.seen[sum] {
			work.seen[sum] = true
			componentRefs[sum]++
		}
	}
	if rec.Form != authFormRep {
		for _, p := range rec.Pieces {
			add(p.SHA)
		}
		return nil
	}
	refs, err := s.authRecordChunks(rec)
	if err != nil {
		return err
	}
	for _, c := range refs {
		sum, err := decodeHexSHA256(c.SHA256)
		if err != nil {
			return err
		}
		add(sum)
	}
	return nil
}

"""
    comment=src.rindex("// authorityRebase releases",0,a)
    src=src[:comment]+before+src[comment:a]+s+src[b:]
target.write_text(src)
