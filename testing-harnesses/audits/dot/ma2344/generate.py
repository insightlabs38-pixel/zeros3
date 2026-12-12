from pathlib import Path
import subprocess,sys
d=Path(sys.argv[1])
root=Path(__file__).resolve().parent.parent
for ma in ('ma2332','ma2340'):
 subprocess.run([sys.executable,str(root/ma/'generate.py'),str(d)],check=True)
subprocess.run([sys.executable,str(root/'ma2334'/'generate.py'),str(d/'zeros3.go')],check=True)
s=(root/'ma2340'/'ma2340_test.go').read_text()
assert s.count('len(first.entries)')==1
assert s.count('got.entries[0].off')==1
assert s.count('first.entries[0].off')==1
(d/'ma2340_test.go').write_text(s.replace('len(first.entries)','len(first.offsets)').replace('got.entries[0].off','got.entryAt(0).off').replace('first.entries[0].off','first.entryAt(0).off'))
