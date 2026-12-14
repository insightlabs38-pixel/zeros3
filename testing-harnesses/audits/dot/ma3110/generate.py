from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='''func (s *Store) findHistoryVersion(bucket, key, version string) (*historyVersionEntry, error) {
	s.mu.Lock()'''
b='''func (s *Store) findHistoryVersion(bucket, key, version string) (*historyVersionEntry, error) {
    if ma3110Pinned.Load(){return s.ma3110PinnedVersion(bucket,key,version)}
	s.mu.Lock()'''
assert s.count(a)==1
s=s.replace(a,Path('ma3110/pinned.inc').read_text()+'\n'+b)
Path(sys.argv[2]).write_text(s)
