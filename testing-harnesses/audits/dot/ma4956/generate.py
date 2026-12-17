from pathlib import Path
import sys
p,q,test=map(Path,sys.argv[1:])
s=p.read_text()
a=s.index("func (s *Store) remoteCleanSelect(")
b=s.index("\n}\n",a)+3
orig=s[a:b]
old="\tfor i, p := range st.packs {"
assert orig.count(old)==orig.count("o.members = append(o.members, int32(i))")==orig.count("out := map[int32]bool{}")==1
m=orig.replace(old,"\tmembers := 0\n"+old)
m=m.replace("o.members = append(o.members, int32(i))","o.members = append(o.members, int32(i))\n\t\tmembers++")
m=m.replace("out := map[int32]bool{}", "out := make(map[int32]bool, members)")
q.write_text(s[:a]+m+s[b:])
test.write_text('package main\nimport ("time";"os")\n'+orig.replace('remoteCleanSelect(', 'ma4956StockRemoteCleanSelect(', 1)+'\n')
