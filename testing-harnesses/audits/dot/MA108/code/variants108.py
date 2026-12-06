from pathlib import Path
import re,sys
src,dst=sys.argv[1:];s=Path(src).read_text()
needle='type repDXwalker struct {'
assert s.count(needle)==1
s=s.replace(needle,'''// Isolated research selectors. Final source does not read environment or global modes.
var ma108Reserve int
var ma108Quartet bool
var ma108Group bool

type repDXwalker struct {
	itemReserve int''',1)
a=s.index('func repDXwalkSourceVisit(');z=s.index('\n// Port source',a)
f=s[a:z];needle='\n\tk.cnt = [repDXnumSpaces]uint32'
assert f.count(needle)==1
f=f.replace(needle,'''\n	if metadata && ma108Reserve>0 {
		k.itemReserve=repDXitemHint(f,ma108Reserve)
	}'''+needle)
s=s[:a]+f+s[z:]
a=s.index('func (k *repDXwalker) idTable(')
s=s[:a]+'''// Limit speculative backing space independently of input record counts.
// Allocate only when returning the first structurally checked item.
func repDXitemHint(f *repDXFile, capEntries int) int {
	if f.Size<=0 || f.Size>32<<20 || capEntries<=0 {return 0}
	depth:=min(uint64(capEntries),uint64(f.Size/24))
	if depth==0{return 0}
	n:=uint64(0)
	for _,span:=range f.Spans {
		switch span.Type {
		case repDXTypeTypeList,repDXTypeClassData,repDXTypeCode,repDXTypeDebugInfo,
			repDXTypeAnnotation,repDXTypeEncodedArray,repDXTypeAnnoSet,repDXTypeAnnoSetRef,repDXTypeAnnoDir:
			n+=uint64(span.Count)
			if n>=depth{return int(depth)}
		}
	}
	return int(n)
}
func (k *repDXwalker) addItem(v repDXItem) {
	if capEntries:=k.itemReserve;capEntries>0 {
		k.w.Items=make([]repDXItem,0,capEntries)
		k.itemReserve=0
	}
	k.w.Items=append(k.w.Items,v)
}
// Port source: zeros3-z3/dexz3/walk.go
'''+s[a:]
s,n=re.subn(r'k\.w\.Items = append\(k\.w\.Items, (repDXItem\{[^\n]+\})\)',r'k.addItem(\1)',s)
assert n==4,n
a=s.index('func (k *repDXwalker) classData(');z=s.index('\n// Port source',a)
f=s[a:z]
old='''		var sizes [4]uint32
		for j := range sizes {
			sizes[j], _ = c.leb()
		}'''
assert f.count(old)==1
new='''		var sizes [4]uint32
		fast:=false
		if ma108Quartet {
			if v,ok:=c.repDXresidentQuartet();ok {
				sizes=v
				fast=true
			}
		}
		if !fast {'''+old.split('\n',1)[1]+'''
		}'''
f=f.replace(old,new)
old='''			var abs uint32
			for m := uint32(0); m < sizes[g]; m++ {'''
assert f.count(old)==1
f=f.replace(old,'''			var abs uint32
			groupSpace:=repDXSpField
			if g>=2{groupSpace=repDXSpMethod}
			for m := uint32(0); m < sizes[g]; m++ {''')
old='''				sp := repDXSpField
				if g >= 2 {
					sp = repDXSpMethod
				}'''
assert f.count(old)==1
f=f.replace(old,'''				sp:=groupSpace
				if !ma108Group {
					sp = repDXSpField
					if g>=2 {sp=repDXSpMethod}
				}''')
q='''// All four validated one-byte counts precede any callback.
func (c *repDXcur) repDXresidentQuartet() ([4]uint32,bool) {
	var result [4]uint32
	if c.err!=nil || c.b.err!=nil || c.lim.MaxLEB!=5 {return result,false}
	p:=c.p;v:=c.b
	at:=p-v.lo
	if p<0 || p>c.end || c.end-p<4 || p>v.size || v.size-p<4 || at<0 || at>int64(len(v.buf))-4 {return result,false}
	x:=binary.LittleEndian.Uint32(v.buf[at:])
	if x&0x80808080!=0{return result,false}
	result=[4]uint32{x&127,(x>>8)&127,(x>>16)&127,x>>24}
	c.p+=4
	return result,true
}
'''
s=s[:a]+q+f+s[z:]
Path(dst).write_text(s)
