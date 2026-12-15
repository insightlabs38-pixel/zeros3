from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
lo=s.index('func repGitRebuildSeq(')
hi=s.index('const maxGitTable',lo)
p=s[lo:hi]
x='\t\t\t\tz = append(z, b...)'
assert p.count(x)==1
p=p.replace(x,'''				if nz == 1 {
					z = b // already the entire verified stream; no concatenation
				} else {
					z = append(z, b...)
				}''')
b.write_text(s[:lo]+p+s[hi:])
