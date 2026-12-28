import pathlib,difflib,sys,subprocess
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
a='''\tcase "recall":
\t\tjob := f.String("job", "", "")
\t\tplan := f.Bool("plan", false, "")'''
b=a+'\n        check:=f.Bool("check",false,"recheck staged recall slices and unmark damaged ones")'
assert s.count(a)==1;s=s.replace(a,b)
a='''\t\tf.Parse(args[1:])
\t\tgeo, err := parseMediaGeometry(*geometry)'''
b='''\t\tf.Parse(args[1:])
        if *check {
            if *job==""||*plan||len(roots)!=0||len(whole)!=0||len(lost)!=0||f.NArg()!=0{usage()}
            st,e:=checkRecall(*job);fail(e);volPrint(st);return
        }
\t\tgeo, err := parseMediaGeometry(*geometry)'''
assert s.count(a)==1;s=s.replace(a,b)
a='''func runRecall(dir string, roots []archiveRoot, whole []string, lost []int, media []string, geo mediaGeometry, planOnly bool) (st RecallStatus, err error) {
\tsets, rest, err := openMedia(media)'''
b='''func runRecall(dir string, roots []archiveRoot, whole []string, lost []int, media []string, geo mediaGeometry, planOnly bool) (st RecallStatus, err error) {
    // Serialize mutating stages/checks of this job without a new lock file.
    if !planOnly {
        if dir==""{return st,errors.New("archive: a recall needs a job directory")}
        lock,e:=flockStore(dir,".",syscall.LOCK_EX,false);if e!=nil{return st,fmt.Errorf("archive: recall job in use: %w",e)};defer lock.release()
    }
\tsets, rest, err := openMedia(media)'''
assert s.count(a)==1;s=s.replace(a,b)
s+='\n'+p.joinpath('check.go.txt').read_text()
gofmt='/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt';s=subprocess.check_output([gofmt],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
