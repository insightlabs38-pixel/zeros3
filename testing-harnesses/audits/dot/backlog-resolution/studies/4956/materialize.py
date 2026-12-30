import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text()
here=pathlib.Path(__file__).parent
prior=(here.parent/'4736'/'implementation.go.txt').read_text().strip()
assert old.count(prior)==1
s=old.replace(prior,(here/'implementation.go.txt').read_text().strip(),1)
(here/'native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
