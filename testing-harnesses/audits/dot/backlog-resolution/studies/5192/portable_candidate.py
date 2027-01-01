from pathlib import Path
import sys
stock,candidate,out=sys.argv[1:4];s=Path(stock).read_text();c=Path(candidate).read_text();a=s.index('type rskTuple ');z=s.index('func main(){',a);b=c.index('type rskTuple ');e=c.index('// Operators exchange explicit local files',b);q=s[:a]+c[b:e]+s[z:];
if 'type rskKey struct' in c:q=q.replace('"io";','"io";"hash";')
Path(out).write_text(q)
