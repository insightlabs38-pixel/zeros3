from pathlib import Path
import re,sys
base,matrix,out=sys.argv[1:]
s=Path(base).read_text();m=Path(matrix).read_text()
a=m.index('// Limit speculative backing space'); z=m.index('// Port source:',a)
f=m[a:z].replace('Allocate only when returning the first structurally checked item.','Defer larger allocations until 128 structural items have succeeded.')
a0=f.index('func (k *repDXwalker) addItem(')
f=f[:a0]+'''func (k *repDXwalker) addItem(v repDXItem) {
	if n:=k.itemReserve; n>0 && (n<=4096 || len(k.w.Items)>=128) {
		prior:=k.w.Items
		k.w.Items=make([]repDXItem,len(prior),n)
		copy(k.w.Items,prior)
		k.itemReserve=0
	}
	k.w.Items=append(k.w.Items,v)
}
'''
needle='type repDXwalker struct {'
assert s.count(needle)==1
s=s.replace(needle,needle+'\n\titemReserve int',1)
a=s.index('func repDXwalkSourceVisit(');z=s.index('\n// Port source',a)
body=s[a:z];needle='\n\tk.cnt = [repDXnumSpaces]uint32';assert body.count(needle)==1
body=body.replace(needle,'\n\tif metadata {k.itemReserve=repDXitemHint(f,1<<17)}'+needle)
s=s[:a]+body+s[z:]
s,n=re.subn(r'k\.w\.Items = append\(k\.w\.Items, (repDXItem\{[^\n]+\})\)',r'k.addItem(\1)',s);assert n==4
a=s.index('// Port source: zeros3-z3/dexz3/walk.go\nfunc (k *repDXwalker) idTable(')
s=s[:a]+f+'\n'+s[a:]
Path(out).write_text(s)
