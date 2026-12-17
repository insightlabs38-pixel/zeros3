from pathlib import Path
import sys
p,q,test=map(Path,sys.argv[1:])
s=p.read_text()
a=s.index("func (s *Store) maintFitSpace("); b=s.index("\n}\n",a)+3
x=s[a:b]
y=x.replace("staged := map[tier]int64{}","staged := map[tier]int64{}\n\tvar packDirs [numTiers]string",1)
o="if err := s.space.spare(tierPackDir(s.root, u.tier), need, 4); err != nil {"
n="""var dir string
            if u.tier < numTiers {
                dir=packDirs[u.tier]
                if dir=="" {dir=tierPackDir(s.root,u.tier);packDirs[u.tier]=dir}
            } else {
                dir=tierPackDir(s.root,u.tier)
            }
            if err := s.space.spare(dir, need, 4); err != nil {"""
assert x.count(o)==1 and x!=y
q.write_text(s[:a]+y.replace(o,n)+s[b:])
test.write_text('package main\n'+x.replace("maintFitSpace(", "ma4962StockFitSpace(",1)+"\n")
