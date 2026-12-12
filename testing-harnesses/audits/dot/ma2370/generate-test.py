from pathlib import Path
import re,subprocess,sys
d=Path(sys.argv[2])
subprocess.run([sys.executable,str(Path(__file__).resolve().parents[1]/'ma2365'/'generate-test.py'),sys.argv[1],str(d)],check=True)
s=d.read_text().replace('TestMA2365SidecarCallSites','TestMA2370WholeSidecar').replace('MA2365 row','MA2370 row')
def sub(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
sub('for rep := range 2 {','for rep := range 1 {')
sub('for arm := range 3 {','for arm := range 1 {')
s,n=re.subn(r'\s*(?:defer )?ma2358Mode\.Store\([^\n]*\)','',s);assert n==2
s,n=re.subn(r'\n\s*for i:=range ma2365SidecarReads\{ma2365SidecarReads\[i\]\.Store\(0\)\}','',s);assert n==1
sub(' plan_calls=%d dict_calls=%d read_calls=%d','')
sub('ma2365SidecarReads[0].Load(),ma2365SidecarReads[1].Load(),ma2365SidecarReads[2].Load(),','')
s,n=re.subn(r'if\s+!warm\s*&&\s*kind\s*!=\s*"whole"\s*&&\s*idxSlots\s*==\s*0\s*\{','''if kind=="whole" && !native && idxBytes!=0 {
                                            t.Fatal("whole blocked-deflate path filled a span index")
                                        }
                                        if kind=="whole" && native && idxBytes==0 {
                                            t.Fatal("native dictionary did not exercise verified local sidecar")
                                        }
                                        if !warm && kind != "whole" && idxSlots == 0 {''',s)
assert n==1
d.write_text(s)
