from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def sub(old,new):
 global s
 assert s.count(old)==1,(old,s.count(old));s=s.replace(old,new,1)
sub('var ma3023SizedScratch atomic.Bool','var ma3025WholeCatalog atomic.Bool')
sub('var pageScratch []byte\n\tchecked := map[[32]byte]bool{}','''var pageScratch []byte
	scratchBytes:=256<<10
	if full!=nil && ma3025WholeCatalog.Load() && s.ma3025SmallCatalog(ents) {scratchBytes=metaPageLimit+1}
	checked := map[[32]byte]bool{}''')
sub('notePage, checked, &pageScratch)','notePage, checked, &pageScratch, scratchBytes)')
sub('scratch *[]byte) (e snapshotCatalogEntry','scratch *[]byte, scratchBytes int) (e snapshotCatalogEntry')
sub('''n := 256 << 10
			if ma3023SizedScratch.Load() && m.frameBytes > 0 && m.frameBytes <= metaPageLimit {
				n = metaPageLimit + 1
			}''','''n := scratchBytes''')
sub('s.readSnapshotCatalogEntry(id, s.snapshotPath(id), false, nil, nil, nil)','s.readSnapshotCatalogEntry(id, s.snapshotPath(id), false, nil, nil, nil, 0)')
m='// readSnapshotCatalogEntry reads and validates one stored snapshot'
sub(m,'''// ma3025SmallCatalog chooses only a scratch size, never proof reuse.
func (s *Store) ma3025SmallCatalog(ents []os.DirEntry) bool {
	if len(ents)==0 || len(ents)>64{return false}
	s.snapMemoMu.Lock()
	defer s.snapMemoMu.Unlock()
	for _,e:=range ents{
		if e.IsDir(){return false}
		name:=e.Name()
		if !strings.HasSuffix(name,".snap"){return false}
		id:=strings.TrimSuffix(name,".snap")
		m:=s.snapMemo[id]
		if m==nil||m.frameBytes<=0||m.frameBytes>metaPageLimit{return false}
	}
	return true
}

'''+m)
Path(sys.argv[2]).write_text(s)
