from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:]);s=p.read_text()
a=s.index("func (s *Store) remoteOffload(")
b=s.index("\n}\n",a)+3
m=s[a:b]
o="func (s *Store) remoteOffload(opt RemoteOffloadOptions) (RemoteOffloadReport, error) {"
n="""type ma4980Work struct { labels,lookup,visits,updates int }
func (s *Store) ma4980Offload(opt RemoteOffloadOptions, mode int, work *ma4980Work, observe func(map[int32]map[string]struct{},[][]offloadMember)) (RemoteOffloadReport, error) {"""
assert m.count(o)==1;m=m.replace(o,n)
o="""\t\troot := fmt.Sprint(scope) + "\\x00" + bucket + "\\x00" + key
\t\tfor _, c := range chunks {
\t\t\tsum, err := decodeHexSHA256(c.SHA256)"""
n="""        var root string
        last:=int32(-1)
        if mode==0 {
            root=fmt.Sprint(scope) + "\\x00" + bucket + "\\x00" + key
            work.labels++
        }
        for _,c:=range chunks{
            work.lookup++
            sum,err:=decodeHexSHA256(c.SHA256)"""
assert m.count(o)==1;m=m.replace(o,n)
o="\t\t\tset := owners[loc.pack]"
n="""            work.visits++
            if mode==2 && last==loc.pack {continue}
            last=loc.pack
            if root=="" {root=fmt.Sprint(scope)+"\\x00"+bucket+"\\x00"+key;work.labels++}
            set:=owners[loc.pack]"""
assert m.count(o)==1;m=m.replace(o,n)
o="\t\t\t\tset[root] = struct{}{}"
assert m.count(o)==1;m=m.replace(o,"\t\t\t\twork.updates++\n"+o)
o="\tif !opt.Apply || len(groups) == 0 {"
assert m.count(o)==1;m=m.replace(o,"\tobserve(owners,groups)\n"+o)
q.write_text(s[:b]+"\n\n"+m+s[b:])
