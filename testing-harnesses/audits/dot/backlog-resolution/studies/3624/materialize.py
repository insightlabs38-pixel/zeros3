import pathlib,sys,subprocess,difflib
p=pathlib.Path(sys.argv[1]); s=p.read_text()
assert subprocess.check_output(['git','hash-object',str(p)],text=True).strip()=='1baf52aba7b0f17a40d9b176629462465becff13'
a='''func (t *digestTable) place(sum [32]byte) (int, bool) {
	if 2*(len(t.keys)+1) > len(t.slots) {
		t.grow()
	}'''
b='''func (t *digestTable) place(sum [32]byte) (int, bool) {
	if 2*(len(t.keys)+1) > len(t.slots) {
		// Repeated digests do not increase occupancy.
		if i := t.find(sum); i >= 0 {
			return i, false
		}
		t.grow()
	}'''
assert s.count(a)==1
out=s.replace(a,b)
pathlib.Path('studies/3624/native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),out.splitlines(True),'a/zeros3.go','b/zeros3.go')))
