from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func ma2858Inventory(');j=s.index('func loadPackState(',i)
v=s[i:j]
old='\t\tif t==tierHot && arm&2!=0 {\n\t\t\tentries:=ents[:0]'
assert v.count(old)==1
v=v.replace(old,'''		if t==tierHot && arm&2!=0 && len(ents)<256 {
			slices.SortFunc(ents,func(a,b os.DirEntry)int{return strings.Compare(a.Name(),b.Name())})
			arm=0
		}
'''+old,1)
s=s[:i]+v+s[j:]
old='func listPackInventory(root string, format int) ([]packInventoryFile, error) {\n'
assert s.count(old)==1
s=s.replace(old,'''var ma2866Enabled atomic.Bool

'''+old+'''	if ma2866Enabled.Load(){return ma2858Inventory(root,format,3)}
''',1)
Path(sys.argv[2]).write_text(s)
