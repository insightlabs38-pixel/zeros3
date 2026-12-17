from pathlib import Path
import sys

base,out=map(Path,sys.argv[1:])
s=base.read_text()
i=s.index('func restoreCopy(')
j=s.index('// restoreHas',i)
f=s[i:j]
def one(a,b):
 global f
 assert f.count(a)==1,a
 f=f.replace(a,b,1)
one('''	var named map[string]bool
	if done > 0 {
		named = map[string]bool{restoreProgressName: true}
	}''','''	var named []string''')
one('''		if named != nil {
			named[l.path] = true
		}''','''		if done > 0 {
			named = append(named,l.path)
		}''')
one('''	if named != nil {
		// A resumed directory holds nothing the inventory does not name.
		err := filepath.WalkDir''','''	if done > 0 {
		// Both the parser and WalkDir use component-wise lexical order.
		// A resumed directory holds nothing the inventory does not name.
		next:=0
		err := filepath.WalkDir''')
one('''			rel, _ := filepath.Rel(tmp, p)
			if named[filepath.ToSlash(rel)] {
				return nil
			}''','''			rel, _ := filepath.Rel(tmp, p)
			path:=filepath.ToSlash(rel)
			if path==restoreProgressName {
				return nil
			}
			for next<len(named) && backupPathCompare(named[next],path)<0 {
				next++
			}
			if next<len(named) && named[next]==path {
				return nil
			}''')
out.write_text(s[:i]+f+s[j:])
