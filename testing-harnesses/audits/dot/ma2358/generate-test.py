from pathlib import Path
import subprocess,sys
d=Path(sys.argv[2])
subprocess.run([sys.executable,str(Path(__file__).resolve().parents[1]/'ma2356'/'generate-test.py'),sys.argv[1],str(d)],check=True)
s=d.read_text();s=s[:s.index('func TestMA2356TableScratch')]
s=s.replace('TestMA2356SignedTables','TestMA2358SignedWholePrefetch').replace('MA2356 row','MA2358 row').replace('ma2356Mode','ma2358Mode')
for im in ('"crypto/sha256"','"encoding/binary"','"reflect"'):s=s.replace(im,'')
s=s.replace('for arm := range 5 {','for arm := range 3 {')
a='mode := []int{0,1,2,3,5}[(arm+rep)%5]'
assert s.count(a)==1
d.write_text(s.replace(a,'mode := (arm+rep)%3'))
