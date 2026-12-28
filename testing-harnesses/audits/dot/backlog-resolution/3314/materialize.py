import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
start=s.index('func runArchive(');end=s.index('\nfunc ',s.index('\n}',start)+2) if False else s.index('\n\tcase "protect":',s.index('\n\tcase "recall":',start));q=s[start:end]
a='''\tcase "recall":
\t\tjob := f.String("job", "", "")
\t\tplan := f.Bool("plan", false, "")''';b=a+'\n        seed:=f.String("seed","","copy proven needed slices from an earlier existing recall group")';assert q.count(a)==1;q=q.replace(a,b)
a='''\t\tf.Parse(args[1:])
\t\tgeo, err := parseMediaGeometry(*geometry)''';b='''\t\tf.Parse(args[1:])
        if *seed!=""{if *job==""||*plan||len(roots)+len(whole)+len(lost)+len(scopedLost)+f.NArg()!=0{usage()};st,e:=seedRecallGroup(*job,*seed);fail(e);volPrint(st);return}
\t\tgeo, err := parseMediaGeometry(*geometry)''';assert q.count(a)==1;q=q.replace(a,b);s=s[:start]+q+s[end:]
a='''\tif exists {
\t\tif len(roots)+len(whole) > 0 {
\t\t\treturn st, errors.New("archive: a recall group already has its roots; give only media and loss declarations")''';b='''\tif exists {
        lock,e:=lockRecallGroup(dir,!planOnly);if e!=nil{return st,e};defer lock.Close()
\t\tif len(roots)+len(whole) > 0 {
\t\t\treturn st, errors.New("archive: a recall group already has its roots; give only media and loss declarations")''';assert s.count(a)==1;s=s.replace(a,b)
a='''\t\tdefer os.RemoveAll(stage)
\t\tfor _, c := range children {''';b='''\t\tdefer os.RemoveAll(stage)
        lock,e:=lockRecallGroup(stage,true);if e!=nil{return st,e};defer lock.Close()
\t\tfor _, c := range children {''';assert s.count(a)==1;s=s.replace(a,b)
a='''  list|cat|extract       as zeros3 bundle list|cat|extract, on archives and bundles together''';b='''  recall -job NEW -seed OLD   copy only proven needed staged slices from an earlier local recall group; no media reads
'''+a;assert s.count(a)==1;s=s.replace(a,b)
s+='\n'+p.joinpath('group-seed.go.txt').read_text();s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
