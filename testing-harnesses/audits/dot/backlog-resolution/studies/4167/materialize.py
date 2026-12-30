import pathlib,sys,difflib,re
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b,1)
rep('items  []CBORWireItem','directory cborWireDirectory')
head='func (s *Store) FileTreeOpenCBORWire(ctx context.Context, id string, gen uint64, path string, root, sourceSHA [32]byte, size int64, single bool, l CBORWireLimits) (v *CBORWireView, err error) {'
rep(head,'''func (s *Store) FileTreeOpenCBORWire(ctx context.Context, id string, gen uint64, path string, root, sourceSHA [32]byte, size int64, single bool, l CBORWireLimits) (v *CBORWireView, err error) {
\treturn s.fileTreeOpenCBORWireDirectory(ctx, id, gen, path, root, sourceSHA, size, single, l, size>=0 && size<math.MaxUint32)
}

func (s *Store) fileTreeOpenCBORWireDirectory(ctx context.Context, id string, gen uint64, path string, root, sourceSHA [32]byte, size int64, single bool, l CBORWireLimits, compact bool) (v *CBORWireView, err error) {''')
rep('view := &CBORWireView{tree: rd, source: f, lim: l}', 'view := &CBORWireView{tree: rd, source: f, lim: l, directory: cborWireDirectory{compact: compact && size>=0 && size<math.MaxUint32}}')
rep('q := &view.items[i]\n\t\tq.Size = c.pos - q.Offset\n\t\tq.SubtreeEnd = len(view.items)', 'q := view.directory.at(i)\n\t\tq.Size = c.pos - q.Offset\n\t\tq.SubtreeEnd = view.directory.count()\n\t\tview.directory.set(i,q)')
rep('q := &view.items[top.index]', 'q := view.directory.at(top.index)')
rep('q := &view.items[parent]', 'q := view.directory.at(parent)')
rep('q.Children++\n', 'q.Children++\n\t\t\tview.directory.set(parent,q)\n')
rep('view.items = append(view.items, CBORWireItem{Offset: start, HeadBytes: c.pos - start, Major: major, Additional: ai, Argument: arg, Indefinite: indefinite, Parent: parent})','view.directory.append(CBORWireItem{Offset: start, HeadBytes: c.pos - start, Major: major, Additional: ai, Argument: arg, Indefinite: indefinite, Parent: parent})')
s=s.replace('len(view.items)','view.directory.count()').replace('len(v.items)','v.directory.count()')
s=re.sub(r'view\.items\[([^\]]+(?:\][^\]]*)?)\]',lambda m:'view.directory.at('+m.group(1)+')',s) if False else s
s=s.replace('view.items[stack[0].index]', 'view.directory.at(stack[0].index)').replace('view.items[i]', 'view.directory.at(i)')
s=re.sub(r'v\.items\[([^\]]+)\]',r'v.directory.at(\1)',s)
assert 'view.items' not in s and 'v.items' not in s
s+='\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()+'\n'
pathlib.Path(__file__).with_name(sys.argv[2] if len(sys.argv)>2 else 'native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
