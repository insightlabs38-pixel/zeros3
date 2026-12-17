from pathlib import Path
import sys
p,q,test=map(Path,sys.argv[1:]);s=p.read_text()
a=s.index("func (s *Store) maintSelectPlacement(")
b=s.index("\n}\n",a)+3
o=s[a:b]
m=o.replace("ready := map[tier]bool{tierHot: true}","var paths [numTiers]string",1)
old="""\t\t\tif !ready[t] {
\t\t\t\tif err := s.prepareTier(t); err != nil {
\t\t\t\t\treturn sel, fmt.Errorf("maintenance: placement: %w", err)
\t\t\t\t}
\t\t\t\tready[t] = true
\t\t\t}
\t\t\tif s.space.spare(tierPackDir(s.root, t), staged[t]+need, 4) != nil {"""
new="""            if paths[t] == "" {
                if t != tierHot {
                    if err := s.prepareTier(t); err != nil {
                        return sel, fmt.Errorf("maintenance: placement: %w", err)
                    }
                }
                paths[t] = tierPackDir(s.root, t)
            }
            if s.space.spare(paths[t], staged[t]+need, 4) != nil {"""
assert m.count(old)==1 and m!=o
q.write_text(s[:a]+m.replace(old,new)+s[b:])
test.write_text('package main\nimport ("time";"cmp";"slices";"fmt")\n'+o.replace("maintSelectPlacement(","ma4982StockPlace(",1)+"\n")
