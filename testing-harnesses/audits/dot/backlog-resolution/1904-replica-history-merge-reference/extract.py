import pathlib,sys
s=pathlib.Path(sys.argv[1]).read_text();d=pathlib.Path(sys.argv[2]);a=s.index('type CaptureHistory struct');b=s.index('// CaptureHistory reads',a);c=s.index('func (h *CaptureHistory) at(',b);z=s.index('// replicaRecord is',c)
stock=s[a:b]+s[c:z];(d/'stock.go').write_text('package main\nimport("cmp";"fmt";"slices";"time")\n'+stock)
