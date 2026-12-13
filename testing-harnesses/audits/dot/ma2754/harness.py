from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace('MA2750','MA2754').replace('ma2750','ma2754')
i=s.index('func TestMA2754FullyLiveGroupChurn(')
s=s[:i]+'const ma2754FullGuard = true\n\n'+s[i:]
x='''	defer re.Close()
	for i := 0; i < n; i++ {'''
y='''	defer re.Close()
	if shape == "dense" || shape == "default" {
		again,e:=re.agCompact(false);mustOK(t,e)
		if again.Compacted!=0||again.BytesCopied!=0 { t.Fatal("healthy groups began moving again after reload",again.Compacted,again.BytesCopied) }
	}
	for i := 0; i < n; i++ {'''
assert s.count(x)==1
Path(sys.argv[2]).write_text(s.replace(x,y))
