from pathlib import Path
import re,subprocess,sys
d=Path(sys.argv[2])
subprocess.run([sys.executable,str(Path(__file__).resolve().parents[1]/'ma2358'/'generate-test.py'),sys.argv[1],str(d)],check=True)
s=d.read_text().replace('TestMA2358SignedWholePrefetch','TestMA2362ColdSidecarIsolation').replace('MA2358 row','MA2362 row')
def sub(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
sub('for rep := range 5 {','for rep := range 3 {')
sub('ma2318Purge(ss)','''ma2318Purge(ss)
                                    remoteReadIndexes.Lock()
                                    clear(remoteReadIndexes.m)
                                    remoteReadIndexes.order=nil
                                    remoteReadIndexes.used=0
                                    remoteReadIndexes.Unlock()''')
sub('idxSlots:=len(remoteReadIndexes.m)','''remoteReadIndexes.Lock()
                                        idxSlots,idxBytes:=len(remoteReadIndexes.m),remoteReadIndexes.used
                                        remoteReadIndexes.Unlock()''')
sub('index_slots=%d alloc=','index_slots=%d index_bytes=%d alloc=')
s,n=re.subn(r'idxSlots,\s*m1\.TotalAlloc','idxSlots, idxBytes, m1.TotalAlloc',s)
assert n==1
d.write_text(s)
