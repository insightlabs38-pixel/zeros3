import pathlib,difflib,sys,subprocess
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
a=s.index('func (s *Store) recoveryState() (*RecoveryPlan, error) {')
b=s.index('\n\tsnaps, err := s.listSnapshotSummaries()',a)
oldblock=s[a:b];assert 's.scopeNow(b.name, "")' in oldblock
new='''func (s *Store) recoveryState() (*RecoveryPlan, error) {
    p := &RecoveryPlan{Format: recoveryFormat, Version: recoveryVersion, Store: s.formatSnapshot().StoreID}
    set := &p.Settings
    buckets, roots, seq, at, err := s.recoveryBucketsCut()
    if err != nil {return nil,err}
    set.Buckets,p.Roots,p.JournalSeq,p.Taken=buckets,roots,seq,at'''
s=s[:a]+new+s[b:]
s+='\n'+p.joinpath('namespace.go.txt').read_text()
gofmt='/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt';s=subprocess.check_output([gofmt],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
