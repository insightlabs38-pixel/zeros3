from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
i=s.index('func verifyRemoteObject(ctx ')
j=s.index('\n// ---- backup records',i)
f=s[i:j].strip().replace('func verifyRemoteObject(','func verifyRemoteObjectMA4632(',1)
old='''	for _, m := range o.members {
		if !slices.Contains(tr.Members, m) {
			return fmt.Errorf("remote bundle %s does not hold pack %s at %d+%d", key, m.ID, m.Offset, m.Size)
		}
	}
	return nil'''
new='''	return checkBundleRoster4632(key,tr.Members,o.members)'''
assert f.count(old)==1
dst.write_text('package main\nimport ("context";"fmt";"io";"crypto/sha256";"bytes";"encoding/binary";"encoding/json")\n'+f.replace(old,new)+'\n')
