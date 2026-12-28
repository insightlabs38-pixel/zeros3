import pathlib,difflib,sys,subprocess
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
a='type RecoveryCheck struct {\n\tPlan'
assert s.count(a)==1;s=s.replace(a,'type RecoveryCheck struct {\n Scope *RecoveryCheckScope `json:"scope,omitempty"`\n\tPlan')
a='''\t\tdiff("owner "+o.Name, x.State+" "+strings.Join(x.Buckets, ","), o.State+" "+strings.Join(o.Buckets, ","))'''
b='''        diff("owner "+o.Name+" name",x.Name,o.Name)
'''+a
assert s.count(a)==1;s=s.replace(a,b)
a=s.index('func runRecoveryCmd(');b=s.index('\n// =============================================================================',a);q=s[a:b]
needle='''\tvar domains, protect stringsFlag
\tf.Var(&domains, "domain", "")'''
assert q.count(needle)==1;q=q.replace(needle,'''\tvar domains, protect,buckets,owners stringsFlag
    f.Var(&buckets,"bucket","compare only this plan bucket history and settings")
    f.Var(&owners,"owner","compare only this plan owner and its buckets")
    withSnapshots:=f.Bool("with-snapshots",false,"include selected buckets' snapshots named by the plan")
\tf.Var(&domains, "domain", "")''')
needle='''\tf.Parse(args[1:])
\tswitch args[0] {'''
assert q.count(needle)==1;q=q.replace(needle,'''\tf.Parse(args[1:])
    if args[0]!="check"&&(len(buckets)+len(owners)>0||*withSnapshots){usage()}
\tswitch args[0] {''')
needle='''\t\tc, err := checkRecovery(*plan, *dir, accept...)'''
assert q.count(needle)==1;q=q.replace(needle,'''        var c RecoveryCheck;var err error
        if len(buckets)+len(owners)>0||*withSnapshots{c,err=checkRecoveryScoped(*plan,*dir,RecoveryCheckScope{Buckets:buckets,Owners:owners,IncludeSnapshots:*withSnapshots})}else{c,err=checkRecovery(*plan,*dir,accept...)}''')
s=s[:a]+q+s[b:]
s+='\n'+p.joinpath('scope.go.txt').read_text()
gofmt='/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt';s=subprocess.check_output([gofmt],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
