from pathlib import Path
import sys
base,extra,out=map(Path,sys.argv[1:])
s=base.read_text()
i=s.index('func ma4318CPU')
s=s[:i]
for imp in ('bytes','encoding/xml','net/http','net/http/httptest','net/url','sync/atomic','syscall','time'):
    s=s.replace(f' "{imp}"\n','')
s=s.replace(' "testing"',' "testing"\n "sort"')
a=s.index('var ma4314Enable');b=s.index('type ma4318File',a)
s=s[:a]+s[b:]
out.write_text(s.replace('4318','4326').replace('ma3349','ma3349')+extra.read_text())
