from pathlib import Path
import sys,subprocess,re
p=Path(sys.argv[1]);root=Path(__file__).resolve().parents[1]
# These are independent exact reference transformations on the frozen owner;
# no accepted unrelated candidate is applied.
subprocess.run([sys.executable,str(root/'5410/instrument.py'),str(p)],check=True)
subprocess.run([sys.executable,str(root/'5421/instrument.py'),str(p)],check=True)
s=p.read_text()
codec=(root/'5410/codec_test.go').read_text()
codec=codec[codec.index('func spillFast5410'):];s+='\n'+codec
names={'fastSpillBuf':'sortSpillBuf','fastSpillTab':'sortSpillTable','fastSpillPages':'sortSpillPages','fastSpillSaved':'sortSpillSaved','scopedSortWriter':'sortSpillWriter','writeSpill5410':'writeSortSpill','readSpill5410':'readSortSpill','spillFast5410':'bagSpillEncode','spillRead5410':'bagSpillDecode','bitsLen5410':'bagSpillBitsLen','enableScoped5421':'enableSortSpill'}
for a,b in names.items():s=re.sub(r'\b'+a+r'\b',b,s)
s=s.replace('// test-only compressed immutable sort spill reference. Raw write still owns','// Compressed immutable sort pages are local to a query. Raw write still owns').replace('// Bounded test-only decode into a preallocated exact output. Independent\n// native decoder cross-check is run for every retained compressed block.','// Decode a bounded temporary block into the exact logical page.').replace('// test-only policy: preserve query-global page size. All additional scratch','// A scoped writer preserves the query-global page size. All additional scratch')
a='if m.most<=0||m.limit<1<<20{return false}'
b='if cap(m.sortSpillWriter)>0{return true}\n if m.dir==""||m.most<=0||m.most>=bagDefaultSpill||m.limit<1<<20{return false}'
assert s.count(a)==1;s=s.replace(a,b)
a='x.rows = bagRun{m: m, st: &x.st}\n\tm.ops = append(m.ops, x)'
b='''// A tighter-than-default physical spill allowance favors compact immutable
    // full-sort runs. An ordinary unlimited/default query and a standalone
    // top-K retain the original allocation and page geometry.
    if x.keep<0{m.enableSortSpill()}
    x.rows = bagRun{m: m, st: &x.st}
    m.ops = append(m.ops, x)'''
assert s.count(a)==1;s=s.replace(a,b)
# Receiver method avoids an unrelated exported API.
s=s.replace('func enableSortSpill(m *bagMem)bool{','func (m *bagMem) enableSortSpill()bool{')
p.write_text(s)
