from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) probeReconFamily(');b=s.index('// isHeader reports',a)
q=s[a:b]
o='	f := &reconFamily{'
assert q.count(o)==1
q=q.replace(o,'''	if ma1713ReserveFirst {
		remain:=budget
		for _,r:=range fam{
			if r.Form==authFormDelta {
				if n:=ma1713ProbeCount(r.Size);n>remain{return nil,nil}else{remain-=n}
			}
		}
	}
'''+o)
expr='int(min(int64(reconProbesPerBody), max(1, r.Size/reconProbeSpacing)))'
assert q.count(expr)==1
q=q.replace(expr,'ma1713ProbeCount(r.Size)')
o='			ctx := s.newAuthCtx()'
assert q.count(o)==1
q=q.replace(o,'			ma1713ReadAttempts++\n'+o)
prefix='''var ma1713ReserveFirst bool
var ma1713ReadAttempts int
func ma1713ProbeCount(size int64)int{
	return int(min(int64(reconProbesPerBody),max(1,size/reconProbeSpacing)))
}

'''
p.write_text(s[:a]+prefix+q+s[b:])
