from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
m="var ma3014Fused atomic.Bool"
assert s.count(m)==1;s=s.replace(m,m+"\nvar ma3019WholeSample atomic.Bool")
i=s.index("func ma3014FusedBuild(")
p=s.index("set := make(map[string]struct{}, len(a.Chunks))",i)
s=s[:p]+s[p:].replace("set := make(map[string]struct{}, len(a.Chunks))", """hint:=len(a.Chunks)
		if ma3019WholeSample.Load() && hint>=4096 {
			witness:=make(map[string]struct{},64)
			step:=hint/128
			for x:=range 128 {
				j:=x*step+(x*13+x/16)%step
				witness[a.Chunks[j].SHA256]=struct{}{}
				if len(witness)>=64 {break}
			}
			if len(witness)<64{hint=128}
		}
		set := make(map[string]struct{},hint)""",1)
Path(sys.argv[2]).write_text(s)
