from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) authLoad(')
b=s.index('// authFiles lists',a)
x=s[a:b]
k='	data, known, err := s.agLoadRecord(sha)'
assert x.count(k)==1
x=x.replace(k,'''	var tiny [192]byte
	var scratch []byte
	if ma2915Mode.Load() { scratch=tiny[:] }
	data, known, err := s.ma2915LoadRecord(sha,scratch)''',1)
k='s.agLoadRecord(sha)'
assert x.count(k)==1
x=x.replace(k,'s.ma2915LoadRecord(sha,scratch)',1)
s=s[:a]+x+s[b:]
a=s.index('func (s *Store) agReadRecord(')
b=s.index('// agLive lists',a)
x=s[a:b]
k='func (s *Store) agReadRecord(sha [32]byte, loc agLoc) ([]byte, error) {'
assert x.count(k)==1
x=x.replace(k,'''var ma2915Mode atomic.Bool
var ma2915Reads,ma2915Borrowed atomic.Uint64

func (s *Store) agReadRecord(sha [32]byte,loc agLoc)([]byte,error){
    return s.ma2915ReadRecord(sha,loc,nil)
}

func (s *Store) ma2915ReadRecord(sha [32]byte, loc agLoc,scratch []byte) ([]byte, error) {''',1)
k='	buf := make([]byte, loc.n)'
assert x.count(k)==1
x=x.replace(k,'''	ma2915Reads.Add(1)
	var buf []byte
	if loc.n>=0 && loc.n<=int64(len(scratch)) {
		buf=scratch[:loc.n]
		ma2915Borrowed.Add(1)
	}else{
		buf=make([]byte,loc.n)
	}''',1)
k='func (s *Store) agLoadRecord(sha [32]byte) (data []byte, known bool, err error) {'
assert x.count(k)==1
x=x.replace(k,k+'''
	return s.ma2915LoadRecord(sha,nil)
}

func (s *Store) ma2915LoadRecord(sha [32]byte,scratch []byte) (data []byte, known bool, err error) {''',1)
k='s.agReadRecord(sha, loc)'
assert x.count(k)==1
x=x.replace(k,'s.ma2915ReadRecord(sha, loc,scratch)',1)
Path(sys.argv[2]).write_text(s[:a]+x+s[b:])
