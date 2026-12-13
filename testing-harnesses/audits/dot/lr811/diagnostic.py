from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (x *agLog) apply(')
b=s.index('\n}\n',a)+3
v=s[a:b]
needle='x.older[e.sha] = append(x.older[e.sha], prev.seq)'
assert v.count(needle)==1
v=v.replace(needle,'''qs := x.older[e.sha]
			if !lr811Coalesce || len(qs)==0 || qs[len(qs)-1] != prev.seq {
				x.older[e.sha] = append(qs, prev.seq)
			}''')
s=s[:a]+'''var lr811Coalesce = os.Getenv("LR811_MODE") == "coalesce"

'''+v+s[b:]
Path(sys.argv[2]).write_text(s)
