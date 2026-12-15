from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (s *Store) planHistoryRemoval(');j=s.index('// histPending',i)
v=s[i:j]
k=v.index('\t\tlive := map[[32]byte]bool{}');q=v.index('\n\t\tc.gone = gone',k)
v=v[:k]+'''		cur,ferr:=s.objFindCK(c.ck)
		if ferr!=nil{
			// Unknown current root: retire nothing by name, purge wholesale.
			c.gone=[][32]byte{{}}
		}else{
			c.gone=ma3636RetiringDigests(c.kept,c.gone,cur,ma3636Mode.Load())
		}'''+v[q+len('\n\t\tc.gone = gone'):]
p=Path(__file__).with_name('helpers.inc').read_text()
b.write_text(s[:i]+p+'\n'+v+s[j:])
