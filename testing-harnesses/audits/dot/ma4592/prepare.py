from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func (g *remoteRegistry) validate()')
z=s.index('\nfunc decodeRemoteRegistry',i)
fn=s[i:z]
result='''package main
import (
 "fmt"
 "errors"
 "slices"
 "strings"
)
'''
for mode in ('merge','adaptive'):
 f=fn.replace('validate()',f'validate_{mode}4592()')
 f=f.replace('\tseen := map[string]bool{}\n','').replace('\t\tseen[r.ID] = true\n','')
 f=f.replace('\tfor i, r := range g.Released {','\troot := 0\n\tfor i, r := range g.Released {')
 f=f.replace(' || seen[r.ID]','')
 h='''		for root < len(g.Roots) && g.Roots[root].ID < r.ID {
			root++
		}
		collision := root < len(g.Roots) && g.Roots[root].ID == r.ID
'''
 if mode=='adaptive':
  h='''		var collision bool
		if len(g.Released) <= len(g.Roots)/16 {
			_, collision = slices.BinarySearchFunc(g.Roots, r.ID, func(x remoteRootRef, id string) int { return strings.Compare(x.ID, id) })
		} else {
			for root < len(g.Roots) && g.Roots[root].ID < r.ID {
				root++
			}
			collision = root < len(g.Roots) && g.Roots[root].ID == r.ID
		}
'''
 h+='''		if collision {
			return fmt.Errorf("released root %q is invalid, out of order or still listed", r.ID)
		}
'''
 p=f.rfind('\t}\n\treturn nil')
 assert p>=0 and 'seen' not in f
 f=f[:p]+h+f[p:]
 result+=f+'\n'
b.write_text(result)
