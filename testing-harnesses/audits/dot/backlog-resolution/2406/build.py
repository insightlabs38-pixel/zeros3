from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('type mendRemote struct {');b=s.index('\n}\n',a)+2
f=s[a:b]
assert f.count('Missing     []string')==1
g=f.replace('Missing     []string', 'Unnamed     []string `json:"unnamed,omitempty"` // a local sidecar could not establish an object name\n\tMissing     []string',1)
s=s[:a]+g+s[b:]
i=s.index('func askRemote(');j=s.index('\n}\n',i)+2;f=s[i:j]
old='''	var sides []string
	if all {
		sides = storeSidecars(root)
	} else {
		sides = slices.Sorted(maps.Keys(rep.asked))
	}'''
new='''	paths := rep.asked
	if all {
        paths = maps.Clone(paths)
        if paths == nil {
            paths = map[string]bool{}
        }
        for _, rel := range storeSidecars(root) {
            paths[rel] = true
        }
	}
    sides := slices.Sorted(maps.Keys(paths))'''
assert f.count(old)==1
g=f.replace(old,new,1)
old='''		if err == nil {
			keys[side.Key] = append(keys[side.Key], side)
		}
	}
	rs, down := remoteStoreFor(root)'''
new='''		if err == nil {
			keys[side.Key] = append(keys[side.Key], side)
        } else {
            rep.list(&rr.Unnamed, rel+": "+err.Error())
		}
	}
    if len(keys) == 0 {
        return
    }
	rs, down := remoteStoreFor(root)'''
assert g.count(old)==1
g=g.replace(old,new,1)
Path(sys.argv[2]).write_text(s[:i]+g+s[j:])
Path(sys.argv[3]).write_text('package main\nimport("slices";"maps";"path/filepath";"context";"time";"strings";"errors";"fmt")\n'+f.replace('func askRemote(', 'func stockAskRemote2406(',1)+'\n')
