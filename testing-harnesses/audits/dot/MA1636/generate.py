from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def replace(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
replace('func (s *Store) runPrefix(up *multipartUpload, pf *mpPrefix, next *multipartPart, gen int, state []byte) {','''var ma1636Gate func()
var ma1636Wait func()
var ma1636Trial bool

func (s *Store) runPrefix(up *multipartUpload, pf *mpPrefix, next *multipartPart, gen int, state []byte) {
	if ma1636Gate != nil { ma1636Gate() }''')
line='func (s *Store) holdPrefix(bucket, key, uploadID string, parts []*multipartPart) (k int, state []byte, release func()) {'
replace(line,line+'''
	return s.holdPrefixMode(bucket,key,uploadID,parts,true)
}

func (s *Store) holdPrefixMode(bucket,key,uploadID string,parts []*multipartPart,wait bool)(k int,state []byte,release func()){
''')
replace('''	if running {
		<-done
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for k < len(parts)''','''	if !wait {
		return 0,nil,release
	}
	if running {
		if ma1636Wait != nil { ma1636Wait() }
		<-done
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for k < len(parts)''')
replace('pre, state, release := s.holdPrefix(bucket, key, uploadID, parts)','pre, state, release := s.holdPrefixMode(bucket, key, uploadID, parts, !ma1636Trial || ck == nil)')
p.write_text(s)
