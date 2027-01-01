"""Compose EG on CW without changing either package of tests.
Run from CF with verified unpacked alternatives EG DIR1, CW DIR2.
Give DIR1 DIR2 OUT. The source map is regenerated separately."""
import sys, subprocess
from pathlib import Path
eg,cw,out=map(Path,sys.argv[1:])
audit=Path(__file__).resolve().parent.parent
def verify(files,stamp):
    ids=subprocess.check_output(['git','hash-object',*files],text=True)
    assert ids==(audit/'raw'/(stamp+'-source.txt')).read_text()
def engine(src):return src/'zeros3.go'
t1='zeros3_astra_detached_test.go'
t2='zeros3_astra_repeat_test.go'
verify([engine(eg),eg/t1],'eg')
verify([engine(cw),cw/t2],'cw')
verify([Path('zeros3.go'),Path('zeros3_astra_pages_test.go')],'cf')
out.mkdir(parents=True,exist_ok=True)
assert not any(out.iterdir())
s=engine(cw).read_text()
def part(src,start,end):
    i=src.index(start)
    return src[i:src.index(end,i)]
base=Path('zeros3.go').read_text()
delta=engine(eg).read_text()
for start,end in [
    ('// get returns window k','// winCached reports'),
    ('// claim is the one step','// readAhead is how far'),
    ('// land ends a claimed','// winRangeReader serves'),
    ('func (c *winCache) checkedSpan(','// doorOf is'),
    ('func (c *winCache) keepSpan(','// Commit spare capacity only.')]:
    old=part(base,start,end)
    assert s.count(old)==1
    new=part(delta,'// A window\'s bytes, check' if start.startswith('// get') else start,end)
    s=s.replace(old,new)
engine(out).write_text(s)
for src,test in [(eg,t1),(cw,t2)]: (out/test).write_bytes((src/test).read_bytes())
subprocess.run(['python3','testing-harnesses/z4/c1/srcmap.py',engine(out)],check=True)
ids=subprocess.check_output(['git','hash-object',engine(out),out/t1,out/t2],text=True)
print(ids,end='')
