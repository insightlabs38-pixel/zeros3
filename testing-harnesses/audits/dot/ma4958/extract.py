from pathlib import Path
import hashlib
import sys
p,q=map(Path,sys.argv[1:])
raw=p.read_bytes()
assert hashlib.sha1(f"blob {len(raw)}\0".encode()+raw).hexdigest()=="9ad1f5781e42094dc7573beacee8df0a469fac7a"
s=raw.decode()
def sub(first,last):
 a=s.index(first)
 b=s.index(last,a)
 return s[a:b]
def function(n):
 a=s.index(n); b=s.index("\n}\n",a)+3;return s[a:b]
tier=sub("type tier uint8","const (\n\ttierMarkerName")+function("func (t tier) String()")+ "\n"+function("func tierRoot(")
tier+="\n"+sub("func tierPackDir(","// tierTmpDir")
space=function("type spaceGate struct")+ "\n"+function("func spaceFloorAuto(")+"\n"+function("func statfsSpace(")+"\n"+function("func (g *spaceGate) stat(")+"\n"
spare=function("func (g *spaceGate) spare(")
start="\tavail, total, err := g.stat(dir)\n\tif err != nil || g.floor == 0 {"
assert spare.count(start)==1
spare_off=spare.replace(" spare("," spareOff(",1).replace(start,"\tif g.floor == 0 {return nil}\n\tavail, total, err := g.stat(dir)\n\tif err != nil {")
fit=function("func (s *Store) maintFitSpace(")
cached=fit.replace(" maintFitSpace("," maintFitSpacePaths(",1).replace("staged := map[tier]int64{}","staged := map[tier]int64{}\n var dirs [numTiers]string\n")
old="if err := s.space.spare(tierPackDir(s.root, u.tier), need, 4); err != nil {"
new="""var dir string
            if u.tier < numTiers {
                dir=dirs[u.tier]
                if dir=="" {dir=tierPackDir(s.root,u.tier);dirs[u.tier]=dir}
            } else {dir=tierPackDir(s.root,u.tier)}
            if err := s.space.spare(dir, need, 4); err != nil {"""
assert cached.count(old)==1
cached=cached.replace(old,new)
off=cached.replace(" maintFitSpacePaths("," maintFitSpaceOff(",1).replace(".spare(dir",".spareOff(dir",1)
q.write_text('package main\nimport ("sync";"sync/atomic";"syscall";"fmt";"path/filepath";"time")\n'+tier+'\n'+space+spare+'\n'+spare_off+'\n'+fit+'\n'+cached+'\n'+off+'\n')
