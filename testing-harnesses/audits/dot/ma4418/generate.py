from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text().replace('TestMA4406CleanRemoteCleaning','TestMA4418CarryAndReopen').replace('MA4406 clean','MA4418 carry').replace('MA4406 exact','MA4418 exact')
s=s.replace('s, e = OpenStore(dir)', 's, e = openStoreWith(dir,true,true,true)')
needle='ok4396(t, RemoteInit(dir, cfg))\n\topen()'
assert s.count(needle)==2
s=s.replace(needle,'''ok4396(t, RemoteInit(dir,cfg))
    _,e=RemoteManage(dir,RemoteManageOptions{Init:true,Apply:true,ConfirmNoCopies:true});ok4396(t,e)
    ok4396(t,saveTierPolicy(dir,tierPolicy{rules:[]tierPolicyRule{{Scope:"current",Bucket:"b",Tier:"cold"},{Scope:"history",Bucket:"b",Tier:"cold"}}}))
    open()''',1)
i=s.index('\n\tfor k, v := range bodies')
s=s[:i]+'''
	opt:=defaultMaintOptions();opt.Placement=true
	opt.MaxSourcePacks=0;opt.MaxRewriteBytes=0;opt.Wait=30*time.Second
	tally:=0;written:=0
	for range 3{
		s.maintMu.Lock()
		pr,e:=s.maintainPass(t.Context(),opt)
		s.maintMu.Unlock()
		ok4396(t,e)
		tally+=pr.RemoteCleanObjects;written+=pr.PacksWritten
		t.Logf("MA4418 pass economic=%d packs_written=%d reclaimed=%d",pr.RemoteCleanObjects,pr.PacksWritten,pr.BytesReclaimed)
		if tally>0&&written>0{break}
	}
	if tally==0||written==0{t.Fatal("no actual replacement published",tally,written)}
	finish();open()
	r,e:=s.Verify(true);ok4396(t,e)
	if !r.OK(){t.Fatal("deep verification after carry",r.Issues)}
'''+s[i:]
p.write_text(s)
