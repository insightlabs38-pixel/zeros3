from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func ma2857Lookup(');j=s.index('func (rs *locRunSet) ma2857Bind(',a);b=s.index('// build derives runs',j)
look=s[a:j].replace('func ma2857Lookup(files []packInventoryFile, bits int)func(locPackKey)(int,bool)', 'func ma2862Lookup(files []packInventoryFile, bits int)(func(locPackKey)(int,bool),bool)',1)
look=look.replace('return base()', 'return base(),false')
look=look.replace('\n\t}\n}\n\n','\n\t},true\n}\n\n',1)
assert '},true' in look
body=s[j:b].replace(') ma2857Bind(files',') ma2862Bind(files',1)
body=body.replace('lookup := ma2857Lookup(files,bits)','lookup,ordered := ma2862Lookup(files,bits)',1)
assert 'lookup,ordered' in body
start=body.index('\tvar uncovered []packInventoryFile')
idx=body.index('\tfor _, f := range files',start)
body=body[:idx]+'''	if ordered{
		for i:=0;i<len(files);{
			j:=i+1
			for j<len(files)&&files[i].t==files[j].t&&files[i].name==files[j].name{j++}
			a:=&accts[j-1]
			if !a.ok||a.rows!=a.want||a.to==locRunDropped{
				uncovered=append(uncovered,files[i:j]...)
			}
			i=j
		}
		return st,uncovered,nil
	}
'''+body[idx:]
Path(sys.argv[2]).write_text(s[:b]+look+body+s[b:])
