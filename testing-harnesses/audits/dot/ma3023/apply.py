from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def sub(old,new):
 global s
 assert s.count(old)==1,(old,s.count(old));s=s.replace(old,new,1)
sub('type snapshotMemo struct {','type snapshotMemo struct {\n\tframeBytes int')
sub('m := &snapshotMemo{frame: frame, pages: pages,','m := &snapshotMemo{frame: frame, frameBytes:len(data), pages: pages,')
sub('&snapshotMemo{frame: sha256.Sum256(data), pages: pages,','&snapshotMemo{frame: sha256.Sum256(data), frameBytes:len(data), pages: pages,')
sub('func (s *Store) readSnapshotCatalogEntry(','var ma3023SizedScratch atomic.Bool\n\nfunc (s *Store) readSnapshotCatalogEntry(')
sub('''if cap(*scratch) < 256<<10 {
				*scratch = make([]byte, 256<<10)
			}
			frame, _, err = hashBoundedFileWithScratch(path, limit, (*scratch)[:256<<10])''','''n:=256<<10
			if ma3023SizedScratch.Load() && m.frameBytes>0 && m.frameBytes<=metaPageLimit {n=metaPageLimit+1}
			if cap(*scratch)<n {*scratch=make([]byte,n)}
			frame,_,err=hashBoundedFileWithScratch(path,limit,(*scratch)[:n])''')
Path(sys.argv[2]).write_text(s)
