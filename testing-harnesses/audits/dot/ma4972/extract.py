from pathlib import Path
import hashlib
import sys
p,q=map(Path,sys.argv[1:])
raw=p.read_bytes()
assert hashlib.sha1(f"blob {len(raw)}\0".encode()+raw).hexdigest()=="9ad1f5781e42094dc7573beacee8df0a469fac7a"
s=raw.decode()
a=s.index("type tier uint8")
b=s.index("const (\n\ttierMarkerName",a)
tier=s[a:b]
a=s.index("func (t tier) String()")
b=s.index("\n",a)
tier+=s[a:b]+"\n"
a=s.index("func tierRoot(")
b=s.index("\nfunc tierPackDir(",a)+1
tier+=s[a:b]
a=s.index("func tierPackDir(")
b=s.index("\n",a)
tier+=s[a:b]+"\n"
a=s.index("func (s *Store) maintSelectPlacement(")
b=s.index("\n}\n",a)+3
m=s[a:b]
a=m.index("\t\tfits := true")
b=m.index("\t\tsel = append(sel, packUsage",a)
block=m[a:b].replace('return sel, fmt.Errorf', 'return sel, pr, fmt.Errorf')
sig="""func NAME(s *Store, input []request)(sel []int,pr report,err error){
    staged := map[tier]int64{}
    // CACHE
    for i,c:=range input{
        mask,need:=c.mask,c.need
"""
st=block
path=block.replace('!ready[t]','dirs[t] == ""').replace('if err := s.prepareTier(t); err != nil {','if t != tierHot {\n if err := s.prepareTier(t); err != nil {',1)
path=path.replace('ready[t] = true','}\n dirs[t] = tierPackDir(s.root,t)',1)
old='s.space.spare(tierPackDir(s.root, t), staged[t]+need, 4)'
assert path.count(old)==1
path=path.replace(old,'s.space.spare(dirs[t], staged[t]+need, 4)')
tail="""sel=append(sel,i)
    }
    return sel,pr,nil
}
"""
q.write_text('package main\nimport("fmt";"path/filepath")\n'+tier+sig.replace("NAME","stockFit").replace("// CACHE","ready:=map[tier]bool{tierHot:true}")+st+tail+sig.replace("NAME","cachedFit").replace("// CACHE","var dirs [numTiers]string")+path+tail)
