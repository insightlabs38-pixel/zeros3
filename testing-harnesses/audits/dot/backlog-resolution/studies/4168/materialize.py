import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b,1)
head='func (s *Store) FileTreeOpenCBORWire(ctx context.Context, id string, gen uint64, path string, root, sourceSHA [32]byte, size int64, single bool, l CBORWireLimits) (v *CBORWireView, err error) {'
rep(head,head+'''
 return s.fileTreeOpenCBORWireMode(ctx,id,gen,path,root,sourceSHA,size,single,l,false)
}
func (s *Store) fileTreeOpenCBORWireMode(ctx context.Context, id string, gen uint64, path string, root, sourceSHA [32]byte, size int64, single bool, l CBORWireLimits, rootOnly bool) (v *CBORWireView, err error) {''')
rep('view := &CBORWireView{tree: rd, source: f, lim: l}', 'view := &CBORWireView{tree: rd, source: f, lim: l}\n var rootItems []CBORWireItem\n totalItems:=0')
rep('return fmt.Errorf("CBOR wire: item byte bound")\n\t\t}\n\t\treturn nil','return fmt.Errorf("CBOR wire: item byte bound")\n\t\t}\n if rootOnly && q.Parent == -1 { rootItems=append(rootItems,*q);view.items=view.items[:0] }\n\t\treturn nil')
rep('len(view.items) >= l.Items','totalItems >= l.Items')
rep('view.roots = append(view.roots, len(view.items))','if rootOnly { view.roots=append(view.roots,len(rootItems)) } else { view.roots = append(view.roots, len(view.items)) }')
rep('i := len(view.items)\n\t\tview.items = append','i := len(view.items)\n totalItems++\n\t\tview.items = append')
assert s.count('l.Items-len(view.items)')==2
s=s.replace('l.Items-len(view.items)','l.Items-totalItems')
rep('return view, nil\n}', 'if rootOnly {view.items=rootItems}\n return view, nil\n}')
s+='\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()+'\n'
pathlib.Path(__file__).with_name(sys.argv[2] if len(sys.argv)>2 else 'native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
