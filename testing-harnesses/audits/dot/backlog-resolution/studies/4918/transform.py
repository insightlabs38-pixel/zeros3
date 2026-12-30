import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);s=p.read_text();here=pathlib.Path(__file__).parent;old=(here.parent/'4917'/'implementation.go.txt').read_text();old=old[old.index('func ReadPostgresExternalSparseOrdinalRange('):].strip()
assert s.count(old)==1
new=s.replace(old,(here/'implementation.go.txt').read_text().strip())
(here/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
