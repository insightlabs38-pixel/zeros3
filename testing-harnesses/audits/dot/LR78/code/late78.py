from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
s=s.replace('var lr78Choices, lr78Skipped atomic.Int64', 'var lr78Choices, lr78Skipped atomic.Int64\nvar lr78Measure = os.Getenv("LR78_MEASURE")=="1"',1)
a=s.index('\t// Dynamic.',s.index('func (e *pdEncoder) write'))
b=s.index('\tbest := min(fixed, dyn)',a)
dyn=s[a:b]
dyn=dyn.replace('hlit := 286','hlit = 286').replace('hdist := 30','hdist = 30').replace('hclen := 19','hclen = 19')
x='''	var rle [286 + 30]uint16 // symbol | extra<<8
	rs := rle[:0]
'''
assert dyn.count(x)==1;dyn=dyn.replace(x,'')
cost='''	for i, f := range e.lf {
		dyn += int(f) * int(e.ll[i])
	}
	for i, f := range e.df {
		dyn += int(f) * int(e.dl[i])
	}
'''
assert dyn.count(cost)==1;dyn=dyn.replace(cost,'')
spot='\thlit = 286'
payload='''	payload:=extra
	for i,f:=range e.lf{payload+=int(f)*int(e.ll[i])}
	for i,f:=range e.df{payload+=int(f)*int(e.dl[i])}
	if len(rec)<=128 && fixed<=29+payload {
		if lr78Measure{lr78Skipped.Add(1)}
		goto picked
	}
'''
dyn=dyn.replace(spot,payload+spot,1).replace('dyn := 3 + 14 + 3*hclen + extra','dyn = 3 + 14 + 3*hclen + payload')
spot='\tpdHuffLens(cf[:], 7, e.cl[:], &e.scr)'
hdr='''	if len(rec)<=128 && fixed<=29+payload+len(rs)+int(2*cf[16]+3*cf[17]+7*cf[18]) {
		if lr78Measure{lr78Skipped.Add(1)}
		goto picked
	}
'''
assert dyn.count(spot)==1
dyn=dyn.replace(spot,hdr+spot,1)
s=s[:a]+'''	var hlit,hdist,hclen int
	var rle [286+30]uint16
	rs:=rle[:0]
	dyn:=fixed
	if lr78Measure{lr78Choices.Add(1)}
	{
'''+dyn+'''	}
picked:
'''+s[b:]
Path(sys.argv[2]).write_text(s)
