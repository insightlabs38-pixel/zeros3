from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,'ma2241/generate.py',str(p)],check=True)
s=p.read_text()
mark='var ma2237Mode atomic.Int32'
assert s.count(mark)==1
s=s.replace(mark,mark+'\nvar ma2244Retain []byte')
a=s.index('func (s *Store) offloadObject('); z=s.index('\nfunc ',a+6)
q=s[a:z]
assert q.count('if mode==3 {singleMax=4<<20}')==1
q=q.replace('if mode==3 {singleMax=4<<20}','if mode>=3 {singleMax=4<<20}')
needle='   data:=make([]byte,int(size))'
assert q.count(needle)==1
q=q.replace(needle, needle+'\n   if mode==5 { ma2244Retain=data }')
needle='fireTestHook(hookRemoteVerified)'
assert q.count(needle)==1
q=q.replace(needle,needle+'\n if mode==5 { ma2244Retain=nil }')
p.write_text(s[:a]+q+s[z:])
