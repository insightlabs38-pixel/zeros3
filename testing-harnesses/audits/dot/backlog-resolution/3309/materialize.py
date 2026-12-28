import pathlib,sys,difflib,subprocess
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
start=s.index('// Materialize and hash one bucket at a time outside the publication locks.');end=s.index('\nfunc (s *Store) recoveryState()',start);s=s[:start]+p.joinpath('stream.go.txt').read_text()+'\n'+s[end:]
a='''\ts.commitMu.Lock()
\tdefer s.commitMu.Unlock()
\ts.mu.Lock()
\tdefer s.mu.Unlock()
\tc := &recoveryNamespaceCut{seq: s.journal.nextSeq - 1, taken: time.Now().UTC()}'''
b='''\ts.commitMu.Lock()
\tdefer s.commitMu.Unlock()
    s.journal.mu.Lock();seq:=s.journal.nextSeq-1;poison:=s.journal.poisoned;s.journal.mu.Unlock()
    if poison!=nil{return nil,poison}
\ts.mu.Lock()
\tdefer s.mu.Unlock()
\tc := &recoveryNamespaceCut{seq: seq, taken: time.Now().UTC()}'''
assert s.count(a)==1;s=s.replace(a,b)
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
