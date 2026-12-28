import pathlib,difflib,sys,subprocess
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
a='''\tCreated time.Time     `json:"created"`
}'''
# scope to RecallJob
start=s.index('type RecallJob struct');end=s.index('// RecallMedium',start);q=s[start:end]
assert a in q
q=q.replace(a,'''\tCreated time.Time     `json:"created"`
    SliceTableSHA string `json:"slices_sha256,omitempty"`
}''');s=s[:start]+q+s[end:]
a='''\tm, err := newMediaSet(info, dir)
\tif err != nil {
\t\treturn nil, err
\t}
\tok := false'''
b='''\tm, err := newMediaSet(info, dir)
\tif err != nil {
\t\treturn nil, err
\t}
    var job RecallJob
    raw,e:=os.ReadFile(filepath.Join(dir,recallFile));if e!=nil{return nil,e}
    if json.Unmarshal(raw,&job)!=nil||job.Format!=recallFormat||job.Version!=1||job.Set!=info.Set||job.Archive!=info.Archive||len(job.Need)!=m.g.k+m.g.m{return nil,fmt.Errorf("archive: invalid recall job geometry")}
\tok := false'''
assert s.count(a)==1;s=s.replace(a,b)
a='''\tsb, err := os.ReadFile(filepath.Join(dir, "slices.bin"))
\tif err != nil {
\t\treturn nil, err
\t}
\tm.sums ='''
b='''\tsb, err := os.ReadFile(filepath.Join(dir, "slices.bin"))
\tif err != nil {
\t\treturn nil, err
\t}
    if err=recallTableCheck(sb,m.g,job.SliceTableSHA);err!=nil{return nil,err}
\tm.sums ='''
assert s.count(a)==1;s=s.replace(a,b)
a='''\tif len(job.Lost) > g.m {
\t\treturn st, fmt.Errorf("archive: %d media lost of a set that rebuilds %d", len(job.Lost), g.m)
\t}
\tif !planOnly && !exists {'''
b='''\tif len(job.Lost) > g.m {
\t\treturn st, fmt.Errorf("archive: %d media lost of a set that rebuilds %d", len(job.Lost), g.m)
\t}
    if !planOnly&&exists{
        if e:=recallPrepareExistingTable(dir,&job,info,g,given);e!=nil{return st,e}
    }
\tif !planOnly && !exists {'''
assert s.count(a)==1;s=s.replace(a,b)
a='''\t\tvar sums []byte
\t\tfor _, col := range given.sums {
\t\t\tfor _, x := range col {
\t\t\t\tsums = append(sums, x[:]...)
\t\t\t}
\t\t}
\t\tjs, _ := json.MarshalIndent(given.info'''
b='''        sums:=recallTableBytes(given.sums)
        if e:=recallTableCheck(sums,g,"");e!=nil{return st,e}
        job.SliceTableSHA=recallTableSHA(sums)
\t\tjs, _ := json.MarshalIndent(given.info'''
assert s.count(a)==1;s=s.replace(a,b)
a='''	ComparedMedia bool   `json:"compared_media"`
'''
b=a+'''    DigestTable string `json:"digest_table"`
'''
assert s.count(a)==1;s=s.replace(a,b)
a='''\tst.Set = job.Set
\tg := m.g'''
b='''\tst.Set = job.Set
    st.DigestTable="local slice table (legacy, no independent job checksum)"
    if job.SliceTableSHA!=""{st.DigestTable="local slice table bound by job SHA-256 (not an external signature)"}
\tg := m.g'''
assert s.count(a)==1;s=s.replace(a,b)
s+='\n'+p.joinpath('binding.go.txt').read_text()
gofmt='/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt';s=subprocess.check_output([gofmt],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
