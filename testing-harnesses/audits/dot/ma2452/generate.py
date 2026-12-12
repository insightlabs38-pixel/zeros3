from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) verifyRepresentationsDeep(')
b=s.index('\n}\n',a)+3
x=s[a:b]
o=x.replace('verifyRepresentationsDeep(', 'ma2452StockDeepRepresentations(',1)
h='\tuuids := slices.Sorted(maps.Keys(rr.ReferencedManifests))'
assert h in x
x=x.replace(h,'''	var uuids []string
	// The preview already treats an absent root in this directory view
	// as a skip. Select the exact sorted jobs before allocating outcomes.
	if ents, err := os.ReadDir(s.repRootsDir()); err == nil || os.IsNotExist(err) {
		uuids = make([]string, 0, min(len(ents), len(rr.ReferencedManifests)))
		for _, e := range ents {
			uuid, ok := strings.CutSuffix(e.Name(), ".root")
			if !ok { continue }
			if _, live := rr.ReferencedManifests[uuid]; !live { continue }
			if _, bad := rr.RepFaults[uuid]; bad { continue }
			uuids = append(uuids, uuid)
		}
	} else {
		uuids = make([]string, 0, len(rr.ReferencedManifests))
		for uuid := range rr.ReferencedManifests {
			if _, bad := rr.RepFaults[uuid]; !bad { uuids = append(uuids, uuid) }
		}
	}
	slices.Sort(uuids)''')
a2=x.index('\t// One listing')
b2=x.index('\t// Roots are independent:',a2)
x=x[:a2]+x[b2:]
a2=x.index('\t\tif _, bad := rr.RepFaults[uuid]',x.index('forEachBounded('))
b2=x.index('\t\troot, err := s.loadRepRoot',a2)
x=x[:a2]+x[b2:]
p.write_text(s[:a]+x+s[b:])
Path(sys.argv[2]).write_text('package main\nimport ("errors";"io";"maps";"os";"slices";"strings")\n'+o)
