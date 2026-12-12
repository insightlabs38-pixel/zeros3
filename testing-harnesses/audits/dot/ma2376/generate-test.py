from pathlib import Path
import subprocess,sys
d=Path(sys.argv[2])
subprocess.run([sys.executable,str(Path(__file__).resolve().parents[1]/'ma2362'/'generate-test.py'),sys.argv[1],str(d)],check=True)
s=d.read_text().replace('TestMA2362ColdSidecarIsolation','TestMA2376RemoteSpanDescriptors').replace('MA2362 row','MA2376 row').replace('ma2358Mode','ma2376Mode')
def sub(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
sub('old := rs.snapshot()','old := rs.snapshot()\n                                open0,borrow0:=packOpens.Load(),ma2376Borrows.Load()')
sub('index_bytes=%d alloc=','index_bytes=%d opens=%d borrows=%d alloc=')
sub('idxSlots, idxBytes, m1.TotalAlloc','idxSlots, idxBytes, packOpens.Load()-open0, ma2376Borrows.Load()-borrow0, m1.TotalAlloc')
d.write_text(s)
