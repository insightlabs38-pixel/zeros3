from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func listPackInventory(')
b=s.index('func loadPackState(',a)
x=s[a:b].replace('func listPackInventory(root string, format int)', 'func ma2858Inventory(root string, format int, arm int)',1)
x=x.replace('ents, err := os.ReadDir(dir)','''var ents []os.DirEntry
		var err error
		if t==tierHot && arm&2!=0 {
			var f *os.File
			f,err=os.Open(dir)
			if err==nil {
				ents,err=f.ReadDir(-1)
				f.Close()
				if err!=nil {
					// Use the stock path for rare directory read errors.
					ents,err=os.ReadDir(dir)
				}
			}
		} else {
			ents,err=os.ReadDir(dir)
		}''',1)
needle='\t\tfor _, e := range ents {'
x=x.replace(needle,'''		if t==tierHot && arm&2!=0 {
			entries:=ents[:0]
			for _,e:=range ents {
				if !e.IsDir() && isPackFileName(e.Name()) { entries=append(entries,e) }
			}
			slices.SortFunc(entries,func(a,b os.DirEntry)int{return strings.Compare(a.Name(),b.Name())})
			if arm&1!=0 { files=slices.Grow(files,len(entries)) }
			for _,e:=range entries { files=append(files,packInventoryFile{t:t,path:filepath.Join(dir,e.Name()),name:e.Name()}) }
			continue
		}
		if t==tierHot && arm&1!=0 {
			valid:=0
			for _,e:=range ents {if !e.IsDir()&&isPackFileName(e.Name()){valid++}}
			files=slices.Grow(files,valid)
		}
'''+needle,1)
Path(sys.argv[2]).write_text(s[:b]+x+s[b:])
