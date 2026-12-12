from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('// stagedRecord is one record');b=s.index('\n// publishPack verifies',a)
old=s[a:b]
new=old.replace('\n\tdata, payload []byte','\n\tpayload []byte').replace('r.data, r.err = read(batch[lo+k].sum)','data, err := read(batch[lo+k].sum)\n\t\t\tr.err = err').replace('len(r.data)','len(data)').replace('comp.encode(r.data)','comp.encode(data)')
assert new!=old and 'r.data' not in new
p.write_text(s[:a]+new+s[b:])
