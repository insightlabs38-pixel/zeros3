import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text()
a='if sched3750Stock.Load() || collapsed || !q.armed ||'
assert old.count(a)==1
s=old.replace(a,'if sched3750Stock.Load() || len(q.fams)<max(1,q.limit/4) || collapsed || !q.armed ||',1)
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode()
p.joinpath('instrument.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
