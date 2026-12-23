import sys,subprocess,os,shutil
S=os.environ['S']; src=open('/home/user/zeros3/zeros3.go').read()
M={
 'frame-key-by-record': ("return p, nil\n	}\n	decode := func() (*xdProg, error) {\n		p, err := d.decodeFrame(i)", None),
}
muts=[
 ('candidate-key',"fp.loadFrame(authFrameKey{d.progKey(), int32(i)}, decode)","fp.loadFrame(authFrameKey{d.rec.SHA, int32(i)}, decode)"),
 ('no-presence-check',"		if m, err := p.proofs.casStat(*sha); err != nil || m != n {\n			return nil\n		}\n",""),
 ('probe-frames',"			pc.vp = ps.pool\n","			pc.vp, pc.fp = ps.pool, ps.pool\n"),
 ('held-leak',"		authProofHeld.Add(-v.n)\n",""),
 ('no-output-digest',"	if got != rec.SHA {\n		return 0, 0, errAuthMismatch\n	}\n	fetched = ctx.fetched","	fetched = ctx.fetched"),
 ('no-process-budget',"!reserveBudget(&authProofHeld, n, limit)","!reserveBudget(&authProofHeld, n, math.MaxInt64)"),
 ('rank-no-search',"			for k, u := range short {\n				if rsHolds(ps, u) {\n					hold(k, i)\n				}\n			}\n			continue\n","			continue\n"),
 ('oracle-no-feasible',"if e.storageBelow(bestJ) && e.feasibleAll(part) {","if e.storageBelow(bestJ) {"),
 ('oracle-prices-first',"if e.storageBelow(bestJ) && e.feasibleAll(part) {","if e.objectiveBelow(bestJ) < bestJ && e.feasibleAll(part) {"),
]
os.chdir(S+'/mut')
name=sys.argv[1]
for n,a,b in muts:
    if n!=name: continue
    assert src.count(a)==1,(n,src.count(a))
    d=S+'/mut/'+n; shutil.rmtree(d,ignore_errors=True)
    subprocess.check_call(['git','-C','/home/user/zeros3','worktree','add','-q','--detach','-f',d,'HEAD'])
    open(d+'/zeros3.go','w').write(src.replace(a,b)); shutil.copy('/home/user/zeros3/zeros3_df153_test.go',d)
    r=subprocess.run(['go','test','-vet=off','-run','^TestDF153','.'],cwd=d,capture_output=True,text=True)
    f=[l.split()[2] for l in r.stdout.splitlines() if l.startswith('--- FAIL')]
    print(f"{n:22} {'CAUGHT by '+', '.join(f) if f else ('BUILD '+r.stdout[:200]+r.stderr[:200] if r.returncode else 'MISSED')}")
    subprocess.run(['git','-C','/home/user/zeros3','worktree','remove','--force',d])
