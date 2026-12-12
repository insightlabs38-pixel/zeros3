"""Compare a verified zero-span optimization for different physical file layouts."""
from pathlib import Path
import sys
dst,z=map(Path,sys.argv[1:3]);s=dst.read_text();c=z.read_text()
needle="func authSketchAt("
end="func authSketchAddBelowCutoff("
a=c.index(needle);b=c.index(end,a)
v=c[a:b].replace(needle,"func ma1928ZeroSketch(")
a=s.index(needle);i=s.index("\n",a)
s=s[:i]+"""
 if ma1928Mode==1{return ma1928ZeroSketch(r,size,k)}
"""+s[i:]
a=s.index(end)
dst.write_text(s[:a]+"var ma1928Mode int\n\n"+v+s[a:])
