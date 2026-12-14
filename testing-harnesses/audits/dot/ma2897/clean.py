from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
k='var ma2891Fused atomic.Bool\n\n'
assert s.count(k)==1
s=s.replace(k,'',1)
k='if ma2891Fused.Load()&&len(g.ents)<=1<<16{'
assert s.count(k)==1
s=s.replace(k,'if len(g.ents)>=64 && len(g.ents)<=1<<16 {',1)
assert s.count('ma2891Frame')==2
s=s.replace('ma2891Frame','agSealFrameWithRoom')
assert 'ma2891' not in s
Path(sys.argv[2]).write_text(s)
