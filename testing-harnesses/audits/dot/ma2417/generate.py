from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
# Called on the exact two-patch combined source before gofmt.
a=s.index('func (s *Store) ListPartsPage(');b=s.index('// boundedMultipartPartPage',a)
v=s[a:b];old='if len(up.parts)>=128 {'
assert v.count(old)==1
s=s[:a]+v.replace(old,'if ma2417Modern.Load() && len(up.parts)>=128 {')+s[b:]
i=s.index('func (s *Store) ListMultipartUploads(');j=s.index('// multipartETag',i)
a=s[i:j]
v='''    if !ma2417Modern.Load() {
        return s.ma2417StockMultipartUploads(bucket,prefix,delimiter,keyMarker,uploadIDMarker,maxUploads)
    }
'''
brace=a.index('{\n')+2
s=s[:i]+'var ma2417Modern atomic.Bool\n\n'+a[:brace]+v+a[brace:]+s[j:]
p.write_text(s)
