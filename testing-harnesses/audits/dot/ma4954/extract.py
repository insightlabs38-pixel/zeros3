from pathlib import Path
import hashlib
import sys
p,q=map(Path,sys.argv[1:]); raw=p.read_bytes()
assert hashlib.sha1(f'blob {len(raw)}\0'.encode()+raw).hexdigest()=='9ad1f5781e42094dc7573beacee8df0a469fac7a'
s=raw.decode()
a=s.index('type remoteCleaning struct {')
b=s.index('func remoteKeyChars',a)
price=s[a:b]
a=s.index('func (s *Store) remoteCleanSelect(')
b=s.index('\n}\n',a)+3
src=s[a:b]
orig='func (s *Store) remoteCleanSelect(st *packState, usages []packUsage, rep *MaintReport) map[int32]bool {\n\tc := s.remoteCleaning()'
d='(c *remoteCleaning, st *packState, usages []packUsage, rep *MaintReport, now time.Time, stat func(string)(os.FileInfo,error)) map[int32]bool {'
assert src.count(orig)==src.count('\n\tnow := time.Now()')==src.count('os.Stat(p.path)')==1
src=src.replace(orig,'func ma4954Stock'+d).replace('\n\tnow := time.Now()','').replace('os.Stat(p.path)','stat(p.path)')
presized=src.replace('ma4954Stock','ma4954Presized',1)
old='\tfor i, p := range st.packs {'
assert presized.count(old)==1
presized=presized.replace(old,'\tcount:=0\n'+old)
presized=presized.replace('o.members = append(o.members, int32(i))','o.members = append(o.members, int32(i))\n\t\tcount++')
presized=presized.replace('out := map[int32]bool{}','out := make(map[int32]bool,count)')
linked=presized.replace('ma4954Presized','ma4954Linked',1)
linked=linked.replace('members    []int32','head int')
linked=linked.replace('count:=0','type member struct {pack int32; next int32}\n\tvar members []member')
old='o.members = append(o.members, int32(i))\n\t\tcount++'
new='members=append(members,member{pack:int32(i),next:int32(o.head)})\n\t\to.head=len(members)'
assert linked.count(old)==1
linked=linked.replace(old,new)
old='for _, m := range o.members {\n\t\t\tout[m] = cl'
new='for n:=o.head; n>0; {\n\t\t\tm:=members[n-1]\n\t\t\tout[m.pack]=cl\n\t\t\tn=int(m.next)'
assert linked.count(old)==1
linked=linked.replace(old,new).replace('map[int32]bool,count)','map[int32]bool,len(members))')
q.write_text('package main\nimport ("time";"math";"errors";"cmp";"os")\n'+price+'\n'+src+'\n'+presized+'\n'+linked+'\n')
