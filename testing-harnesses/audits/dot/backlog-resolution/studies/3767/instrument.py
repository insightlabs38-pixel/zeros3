import pathlib,sys,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text()
a='''			r.read += int64(len(b))
			if sha256.Sum256(b) == r.sums[j][s] {'''
assert old.count(a)==1
s=old.replace(a,''' 			r.read += int64(len(b))
			if protObserve3767!=nil {protObserve3767(src.f,int64(len(b)))}
			if sha256.Sum256(b) == r.sums[j][s] {''',1)
p.joinpath('instrument.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
