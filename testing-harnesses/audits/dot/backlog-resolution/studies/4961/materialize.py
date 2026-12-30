import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old;here=pathlib.Path(__file__).parent
for prev,name in [(4596,'directory'),(4598,'view')]:
 x=(here.parent/str(prev)/'implementation.go.txt').read_text().strip()
 assert s.count(x)==1
 s=s.replace(x,(here/(name+'.go.txt')).read_text().strip(),1)
(here/'native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
