from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
q='\tdefer func() { // whether or not every frame applied: forgetting only makes the next mark read more\n'
assert s.count(q)==1
s=s.replace(q,q+'''        if s.markMemo.Load()==nil {
            return
        }
''')
b.write_text(s)
