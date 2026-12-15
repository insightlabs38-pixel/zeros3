from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func repCLRowOf(')
j=s.index('// Port source: zeros3-z3/clrz3/clr_source.go',i) if '// Port source: zeros3-z3/clrz3/clr_source.go' in s[i:] else s.index('type repCLclrSource',i)
p=s[i:j]
x='''	for _, x := range repCLSetTables(set) {
		if x == t {
			return t, r, true
		}
	}
	return -1, 0, false'''
assert p.count(x)==1
p=p.replace(x,'''	if ma4052Masks && repCLNumTables<=64 {
        if ma4052SetMasks[set]&(uint64(1)<<uint(t))!=0 {return t,r,true}
        return -1,0,false
    }
'''+x)
x='''	for _, x := range repCLSetTables(set) {
		if x == table {
			if row > 0xffffff {
				return 0, false
			}
			return uint32(table)<<24 | row, true
		}
	}
	return 0, false'''
assert p.count(x)==1
p=p.replace(x,'''    if ma4052Masks && repCLNumTables<=64 {
        if table<0||row>0xffffff||ma4052SetMasks[set]&(uint64(1)<<uint(table))==0{return 0,false}
        return uint32(table)<<24|row,true
    }
'''+x)
table='''// The schema's sets never change. Row membership needs no allocation
// and no ordering; class construction still uses the original lists.
var ma4052SetMasks = func() (sets [256]uint64) {
    for s:=range sets{
      for _,t:=range repCLSetTables(uint8(s)){if t>=0&&t<64{sets[s]|=uint64(1)<<uint(t)}}
    }
    return
}()

'''
b.write_text(s[:i]+table+p+s[j:])
