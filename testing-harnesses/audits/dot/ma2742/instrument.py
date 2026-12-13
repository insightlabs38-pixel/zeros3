from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) addPack(')
b=s.index('\n}\n',a)+3
v=s[a:b]
x='''	s.packMu.Lock()
	defer s.packMu.Unlock()'''
y='''	waitAt := time.Now()
	s.packMu.Lock()
	holdAt := time.Now()
	defer func() {
		end := time.Now()
		s.packMu.Unlock()
		if ma2742Track.Load() {
			i := ma2742Row.Add(1)-1
			if i < int64(len(ma2742Rows)) {
				ma2742Rows[i] = ma2742LockRow{holdAt.Sub(waitAt).Nanoseconds(), end.Sub(holdAt).Nanoseconds()}
			}
		}
	}()'''
assert v.count(x)==1
v=v.replace(x,y)
s=s[:a]+'''type ma2742LockRow struct { wait, held int64 }
var ma2742Rows [2048]ma2742LockRow
var ma2742Row atomic.Int64
var ma2742Track atomic.Bool
var ma2742NBuild atomic.Int64
var ma2742MaxBuild atomic.Int64

'''+v+s[b:]
a=s.index('func newPackIDPrefix(')
pat='func newPackIDPrefix(p []packInfo) *packIDPrefix {\n'
assert s.count(pat)==1
s=s.replace(pat,pat+'''	start := time.Now()
	defer func() {
		if ma2742Track.Load() {
			ma2742NBuild.Add(1)
			atomicMax(&ma2742MaxBuild,time.Since(start).Nanoseconds())
		}
	}()
''')
Path(sys.argv[2]).write_text(s)
