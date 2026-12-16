import sys, subprocess, tempfile
from pathlib import Path
owner,out,stock,borrow,first=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix='ma4294-opaque-') as temp:
    native=Path(temp)/'instrumented.go'
    subprocess.run([sys.executable,str(borrow),str(owner),str(native),str(stock),str(first)],check=True)
    s=native.read_text()
def one(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
one('if (z <= h || a >= h) && s.Total == h+int64(s.Page.Comp) {',
    '''clippedCross := a < h && z > h && z-a < s.Total && z-a <= 256<<10
			if (z <= h || a >= h || clippedCross) && s.Total == h+int64(s.Page.Comp) {''')
one('''part := s.Hdr
				if a >= h {''','''part := s.Hdr
				if clippedCross {
					part = make([]byte, z-a)
					at := copy(part, s.Hdr[a:])
					copy(part[at:], payload[:z-h])
					a, z = 0, int64(len(part))
				} else if a >= h {''')
one('if !ma4288Mode.Load() || !ok || id==repEmptySHA','if !ok || id==repEmptySHA')
one('\tma4288ViewCalls.Add(1)\n','')
s=s.replace('ma4288OpaqueView','structuredOpaqueView')
s=s.replace(' // old getter. Match stock\'s two size checks in this copy-only experiment.'," // old getter. Keep both Size checks and the structured component cap.")
assert 'ma4288' not in s
out.write_text(s)
stock.write_text(stock.read_text().replace('ma4270Stock','ma4284Stock'))
