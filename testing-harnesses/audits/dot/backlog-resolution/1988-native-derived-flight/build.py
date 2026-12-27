from pathlib import Path
import difflib,subprocess
d=Path(__file__).parent;s=Path('/tmp/zs-base215/zeros3.go').read_text()
a='\tderived    map[[32]byte]repCacheDerived'
assert s.count(a)==1
o=s.replace(a,a+'\n\tderivedFlights map[repDerivedFlightKey]*repDerivedFlight',1)
a=o.index('// repDerivedOf returns the immutable structure')
b=o.index('// derived caches an immutable structure',a)
o=o[:a]+(d/'replacement.txt').read_text()+'\n'+o[b:]
o=subprocess.run(['gofmt'],input=o,text=True,capture_output=True,check=True).stdout
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),o.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
