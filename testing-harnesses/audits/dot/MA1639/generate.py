from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
line='func (s *Store) holdPrefix(bucket, key, uploadID string, parts []*multipartPart) (k int, state []byte, release func()) {'
rep(line,line+'''
	return s.holdPrefixMode(bucket, key, uploadID, parts, true)
}

// With wait false, pause extension at a part boundary but do not join the
// current part. The caller will compute the whole body and uses no SHA state.
func (s *Store) holdPrefixMode(bucket, key, uploadID string, parts []*multipartPart, wait bool) (k int, state []byte, release func()) {''')
rep('''	if running {
		<-done
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for k < len(parts)''','''	if !wait {
		return 0, nil, release
	}
	if running {
		<-done
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for k < len(parts)''')
rep('pre, state, release := s.holdPrefix(bucket, key, uploadID, parts)','pre, state, release := s.holdPrefixMode(bucket, key, uploadID, parts, ck == nil)')
p.write_text(s)
