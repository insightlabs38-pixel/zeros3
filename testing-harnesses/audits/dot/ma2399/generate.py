from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (w *rgBlob) Write(');b=s.index('func (w *rgBlob) align(',a)
t=s[a:b]
assert t.count('for len(p) > 0 {')==1 and t.count('return len(p), nil')==1
t=t.replace('for len(p) > 0 {','written := len(p)\n\tfor len(p) > 0 {').replace('return len(p), nil','return written, nil')
p.write_text(s[:a]+t+s[b:])
