from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a=s.index('func (s *Store) keepBallast()')
b=s.index('// releaseBallast',a)
q=s[a:b]
q='var testBallast699 func(string)\n\n'+q
def inject(x,y):
 global q
 assert q.count(x)==1
 q=q.replace(x,y)
inject('_, err = f.Write(zero)','_, err = f.Write(zero)\n if n==0 && err==nil && testBallast699!=nil {testBallast699("partial")}') 
inject('err = f.Sync()','''if testBallast699!=nil {testBallast699("written")}
err = f.Sync()
if err==nil && testBallast699!=nil {testBallast699("file-sync")}''')
inject('err = os.Rename(tmp, p)','err = os.Rename(tmp, p)\n if err==nil && testBallast699!=nil {testBallast699("renamed")}')
inject('err = syncDir(s.root)','err = syncDir(s.root)\n if err==nil && testBallast699!=nil {testBallast699("directory-sync")}')
Path(argv[2]).write_text(s[:a]+q+s[b:])
