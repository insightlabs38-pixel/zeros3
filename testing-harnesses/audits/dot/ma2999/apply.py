from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a, b=s.index("func (s *Store) scanSnapshotCatalog("), s.index("// snapMemoRetain forgets")
q=s[a:b]
def subst(x,y):
 global q
 assert q.count(x)==1,(x,q.count(x))
 q=q.replace(x,y,1)
subst('func (s *Store) scanSnapshotCatalog(','var ma2999Mode atomic.Int32\n\nfunc (s *Store) scanSnapshotCatalog(')
subst('checked := map[[32]byte]bool{}','var pageScratch []byte\n\tchecked := map[[32]byte]bool{}')
subst('notePage, checked)\n\t\tif rerr', 'notePage, checked, &pageScratch)\n\t\tif rerr')
subst('checked map[[32]byte]bool) (e snapshotCatalogEntry','checked map[[32]byte]bool, scratch *[]byte) (e snapshotCatalogEntry')
subst('s.snapshotPagesIntact(m, notePage, checked)','s.snapshotPagesIntact(m, notePage, checked, scratch)')
subst('checked map[[32]byte]bool) bool','checked map[[32]byte]bool, scratch *[]byte) bool')
subst('buf := make([]byte, metaPageLimit+1)\n\tfor _, sum := range m.pages', '''var buf []byte
	if ma2999Mode.Load()&2==0 {buf = make([]byte, metaPageLimit+1)}
	for _, sum := range m.pages''')
subst('if !checked[sum] {\n\t\t\tgot, err := hashFileInto','''if !checked[sum] {
			if buf==nil {
				if scratch==nil {buf=make([]byte,metaPageLimit+1)} else {
					if *scratch==nil {*scratch=make([]byte,metaPageLimit+1)}
					buf=*scratch
				}
			}
			got, err := hashFileInto''')
subst('d *snapshotDescriptorV1) {\n\troots := make([]snapshotRoot, len(d.Entries))','d *snapshotDescriptorV1, reused []snapshotRoot) {\n\troots := reused')
i=q.index('\tcost := int64(len(roots))',q.index('func (s *Store) snapMemoAttachRoots('))
j=q.index('\ts.snapMemoMu.Lock()',i)
q=q[:i]+'''	var cost int64
	if roots!=nil {
		if len(roots)!=len(d.Entries) {return}
		cost = int64(len(roots))*64
		for _, e := range roots {cost += int64(len(e.key)+len(e.uuid))}
	} else {
		roots=make([]snapshotRoot,len(d.Entries))
		cost=int64(len(roots))*64
		for i,e:=range d.Entries {
			sum,err:=decodeHexSHA256(e.ManifestSHA256)
			if err!=nil {return}
			roots[i]=snapshotRoot{key:e.Key,uuid:e.ManifestUUID,sha:sum}
			cost+=int64(len(e.Key)+len(e.ManifestUUID))
		}
	}
'''+q[j:]
subst('s.snapMemoAttachRoots(e.id, e.memo, e.desc)','''var reused []snapshotRoot
			if ma2999Mode.Load()&1!=0 {reused=out[i].roots}
			s.snapMemoAttachRoots(e.id, e.memo, e.desc, reused)''')
s=s[:a]+q+s[b:]
m="s.readSnapshotCatalogEntry(id, s.snapshotPath(id), false, nil, nil)"
assert s.count(m)==1
Path(sys.argv[2]).write_text(s.replace(m,m[:-1]+", nil)"))
