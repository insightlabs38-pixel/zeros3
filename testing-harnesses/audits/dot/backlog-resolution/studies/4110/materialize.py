import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();needle='// TabixBEDLimits caps the verified source scan'
assert old.count(needle)==1
a=old.index(needle);impl=pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()
s=old[:a]+impl+'\n';pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
