#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
dest=Path(sys.argv[2])
mode=sys.argv[3]
assert mode in {"baseline","capint","saturate","project"}
def replace(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)
if mode!="baseline":
    typ="int" if mode=="capint" else "uint8"
    replace("type authRebaseRefWork struct{ seen map[[32]byte]bool }",'''type authRebaseRefWork struct {
	seen map[[32]byte]bool
'''+("\tprojected bool\n" if mode=="project" else "")+"}")
    replace("func (s *Store) authRebaseCountRefs(rec *authRecord, componentRefs map[[32]byte]int,",
            f"func (s *Store) authRebaseCountRefs(rec *authRecord, componentRefs map[[32]byte]{typ},")
    old='''	add := func(sum [32]byte) {
		if !work.seen[sum] {
			work.seen[sum] = true
			componentRefs[sum]++
		}
	}'''
    new=('''	add := func(sum [32]byte) {
		count, found := componentRefs[sum]
		if count >= 2 || work.projected && !found {
			return
		}
''' if mode=="project" else '''	add := func(sum [32]byte) {
		count := componentRefs[sum]
		if count >= 2 {
			return
		}
''')+'''		if !work.seen[sum] {
			work.seen[sum] = true
			componentRefs[sum] = count+1
		}
	}'''
    replace(old,new)
    replace("componentRefs := make(map[[32]byte]int)\n\tvar refWork authRebaseRefWork",
            f"componentRefs := make(map[[32]byte]{typ})\n\tvar refWork authRebaseRefWork")
if mode=="project":
    replace("// authorityRebase releases one expired CDC pin",'''// authRebaseProjection finds a superset of possibly exclusive pin pieces.
// No error here changes the ordered validation pass: an incomplete projection
// goes back to the full counter and lets that pass report the original error.
func authRebaseProjection(ctx context.Context, live []string, roots map[[32]byte]bool, direct *digestTable, load func([32]byte) (*authRecord,error)) (map[[32]byte]uint8, bool) {
	const maxLoads, maxKeys = 64, 16384
	var out map[[32]byte]uint8
	loads := 0
	for _, id := range live {
		if ctx.Err() != nil {
			return nil, false
		}
		sum, err := decodeHexSHA256(id)
		if err != nil {
			return nil, false
		}
		if roots[sum] {
			continue
		}
		if loads == maxLoads {
			return nil, false
		}
		loads++
		r,err := load(sum)
		if err != nil || r == nil {
			return nil, false
		}
		if r.Form != authFormPin {
			continue
		}
		for _, p := range r.Pieces {
			if direct.has(p.SHA) {
				continue
			}
			if _, ok := out[p.SHA]; ok {
				continue
			}
			if len(out) == maxKeys {
				return nil,false
			}
			if out == nil {
				out = make(map[[32]byte]uint8)
			}
			out[p.SHA] = 0
		}
	}
	return out,true
}

// authorityRebase releases one expired CDC pin''')
    replace("componentRefs := make(map[[32]byte]uint8)\n\tvar refWork authRebaseRefWork",'''componentRefs, projected := authRebaseProjection(ctx, rr.AuthLive, rr.authRoots, rr.directChunks, s.authLoad)
	if !projected {
		componentRefs = make(map[[32]byte]uint8)
	}
	refWork := authRebaseRefWork{projected: projected}''')
dest.write_text(s)
