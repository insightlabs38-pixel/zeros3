import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
needle='''	var layout FASTAFileLayout
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if e = dec.Decode(&layout); e != nil {
		return nil, e
	}
	var extra any
	if e = dec.Decode(&extra); e != io.EOF {
		return fail("layout tail")
	}'''
assert s.count(needle)==1
s=s.replace(needle,'''\tlayout,e:=decodeFASTAFileLayout(b,lim.Records,lim.Runs)
    if e!=nil{return nil,e}''',1)
needle='b, e := json.Marshal(layout)'
# Existing importer is the only native producer of this specific variable.
assert s.count(needle)==1
s=s.replace(needle,'b, e := EncodeFASTAFileLayout(layout)',1)
impl=pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()
s+='\n'+impl+'\n'
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
