from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) CaptureDiff(')
b=s.index('func (x *CaptureMemberDiff) note(',a)
c=s.index('func (s *Store) snapCompareCursors(',b)
d=s.index('// ftDiffKeys',c)
old=(s[a:b]+s[c:d]).replace('CaptureDiff(series','stockCaptureDiff1813(series').replace('captureCompare(', 'stockCaptureCompare1813(').replace('snapCompareCursors(', 'stockSnapCompareCursors1813(')
Path(__file__).with_name('stock_oracle_test.go').write_text('package main\nimport ("fmt";"strings";"slices";"iter";"io")\n'+old)
f=s[c:d]
a='''	chunks := func(r snapRow) ([]bundleChunkDesc, string, error) {
		man, e := s.readVerifiedManifestH'''
b='''	// Cache only repeatedly encountered exact UUID/SHA identities, in
	// this pinned comparison. A distinct first touch retains no descriptor.
	type memoSlot struct {
		man [16]byte
		sha [32]byte
		seen,ready bool
		rows []bundleChunkDesc
		body string
		charge int
	}
	var memo [256]memoSlot
	used:=0
	const memoBudget=4<<20
	chunks := func(r snapRow) ([]bundleChunkDesc, string, error) {
		m:=&memo[r.sha[0]]
		same:=m.seen&&m.man==r.man&&m.sha==r.sha
		if same&&m.ready {return m.rows,m.body,nil}
		if !same {
			used-=m.charge
			*m=memoSlot{man:r.man,sha:r.sha,seen:true}
		}
		man, e := s.readVerifiedManifestH'''
assert f.count(a)==1;f=f.replace(a,b)
a='''		return out, man.ObjectSHA256, nil
	}
	have := map[[32]byte]bool{}'''
b='''		if same {
			charge:=64+len(man.ObjectSHA256)+cap(out)*40
			if charge<=memoBudget-used {
				m.rows,m.body,m.charge,m.ready=out,man.ObjectSHA256,charge,true
				used+=charge
			}
		}
		return out, man.ObjectSHA256, nil
	}
	have := map[[32]byte]bool{}'''
assert f.count(a)==1;f=f.replace(a,b)
Path(sys.argv[2]).write_text(s[:c]+f+s[d:])
