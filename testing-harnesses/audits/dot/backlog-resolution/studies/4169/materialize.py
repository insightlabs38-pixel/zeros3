import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b,1)
rep('totalItems:=0','totalItems:=0\n rootBegin:=0')
rep('if rootOnly && q.Parent == -1 { rootItems=append(rootItems,*q);view.items=view.items[:0] }','''if rootOnly {
   if q.Parent == -1 { q.SubtreeEnd=totalItems-rootBegin;rootItems=append(rootItems,*q) }
   // All finished children have already incremented their parent's count.
   // Only the active stack needs item metadata in root-only mode.
   view.items=view.items[:i]
 }''')
rep('if rootOnly { view.roots=append(view.roots,len(rootItems)) } else','if rootOnly { rootBegin=totalItems;view.roots=append(view.roots,len(rootItems)) } else')
pathlib.Path(__file__).with_name(sys.argv[2] if len(sys.argv)>2 else 'native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
