from pathlib import Path
import re,subprocess,sys
d=Path(sys.argv[2])
subprocess.run([sys.executable,str(Path(__file__).resolve().parents[1]/'ma2362'/'generate-test.py'),sys.argv[1],str(d)],check=True)
s=d.read_text().replace('TestMA2362ColdSidecarIsolation','TestMA2365SidecarCallSites').replace('MA2362 row','MA2365 row')
def sub(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
sub('for rep := range 3 {','for rep := range 2 {')
sub('[]bool{true}','[]bool{true,false}')
a='opt := repackOptions{TargetBytes: 2 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, Tier: "cold"}'
sub(a,a+'\nif !native {opt.BlockLog=14}')
sub('codes[packCodecDeflate] == 0','codes[packCodecBlocked] == 0')
sub('for seq := range 5 {','''for seq := range 2 {
                                           for i:=range ma2365SidecarReads{ma2365SidecarReads[i].Store(0)}''')
sub('MA2365 row source=%s rep=', 'MA2365 row source=%s native=%t rep=')
s,n=re.subn(r'tarPath,\s*rep,\s*mode','tarPath, native, rep, mode',s);assert n==1
sub('index_bytes=%d alloc=', 'index_bytes=%d plan_calls=%d dict_calls=%d read_calls=%d alloc=')
sub('idxSlots, idxBytes, m1.TotalAlloc','idxSlots, idxBytes, ma2365SidecarReads[0].Load(),ma2365SidecarReads[1].Load(),ma2365SidecarReads[2].Load(),m1.TotalAlloc')
d.write_text(s)
