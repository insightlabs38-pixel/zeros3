from pathlib import Path
import sys
stock,patched,out=map(Path,sys.argv[1:])
def region(p):
 s=p.read_text()
 i=s.index('func syncTree(root string) error {')
 j=s.index('// ---- status',i)
 return s[i:j]
a=region(stock).replace('func syncTree(', 'func syncTreeStock4602(')
a=a.replace('return syncDir(p)','ma4602Seen(p)\n\t\t\treturn syncDir(p)')
b=region(patched).replace('func syncTree(', 'func syncTreeCandidate4602(').replace('syncTreeDirs','syncTreeCandidateDirs4602')
b=b.replace('if err := f.Sync(); err != nil {','ma4602Seen(root)\n\tif err := f.Sync(); err != nil {')
out.write_text('package main\nimport ("os";"path/filepath";"io/fs";"io";"slices")\n'+a+b+'\nvar ma4602Seen = func(string) {}\n')
