from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func getLocRunPack(');b=s.index('// locRun is one open run',a)
parse=s[a:b].replace('func getLocRunPack(', 'func ma2878PackWithoutID(',1)
line='\tp.info.id = hex.EncodeToString(src[8:40])\n'
assert parse.count(line)==1
parse=parse.replace(line,'')
a=s.index('func ma2874OpenLocRun(');b=s.index('// spanN is span',a)
open=s[a:b].replace('func ma2874OpenLocRun(dir,name string,stats *locRunStats,arm int)', 'func ma2878OpenLocRun(dir,name string,stats *locRunStats,arm,group int)',1)
i=open.index('\tfor i := range int(np) {')
j=open.index('\tif uint64(rows)',i)
open=open[:i]+'''	if group<1||group>128{return fail(errors.New("invalid experimental ID slab size"))}
	var scratch [128*64]byte
	for i:=0;i<int(np);{
		n:=min(group,int(np)-i)
		for k:=range n{
			entry:=raw[(i+k)*locRunPackEntry:][:locRunPackEntry]
			p,err:=ma2878PackWithoutID(entry)
			if err!=nil{return fail(err)}
			rows+=p.rows
			hex.Encode(scratch[k*64:(k+1)*64],entry[8:40])
			r.packs=append(r.packs,p)
		}
		ids:=string(scratch[:n*64])
		for k:=range n{r.packs[i+k].info.id=ids[k*64:(k+1)*64]}
		i+=n
	}
'''+open[j:]
Path(sys.argv[2]).write_text(s[:b]+parse+open+s[b:])
