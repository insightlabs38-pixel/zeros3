import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
def rep(a,b):
 global s
 assert s.count(a)==1,(s.count(a),a[:90]);s=s.replace(a,b,1)
anchor='func makeRecoveryPlan(dir string, archives, domains []string) (*RecoveryPlan, error) {\n\ts, err := OpenStoreShared(dir)'
helper=pathlib.Path(__file__).with_name('implementation.go.txt').read_text()
rep(anchor,helper+'\nfunc makeRecoveryPlan(dir string, archives, domains []string) (*RecoveryPlan, error) {\n return makeRecoveryPlanMode(dir,archives,domains,false)\n}\nfunc makeRecoveryPlanMode(dir string, archives, domains []string, quiescent bool) (*RecoveryPlan, error) {\n var release func()\n if quiescent { var e error;release,e=acquireRecoveryPlanQuiescent(dir);if e!=nil{return nil,e};defer release() }\n\ts, err := OpenStoreShared(dir)')
a='''	if cerr := s.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return nil, err
	}
	if len(domains) > 0 {
		doms = domains
	}'''
rep(a,'''	if cerr := s.Close(); err == nil {
		err = cerr
	}
    if release!=nil{release()}
	if err != nil {
		return nil, err
	}
	if len(domains) > 0 {
		doms = domains
	}''')
rep('plan -store DIR [-domain DIR ...] [ARCHIVE...] -out PLAN   read the store (also while it is served)','plan -store DIR [-quiescent] [-domain DIR ...] [ARCHIVE...] -out PLAN   read the store (also while it is served unless -quiescent)')
rep("and the store's domains (from PROTECT.json, or as given), hold; roots no copy holds are listed as uncovered","and the store's domains (from PROTECT.json, or as given), hold; roots no copy holds are listed as uncovered\n         -quiescent requires cooperating writers and offline administrators to be absent during local capture")
a='''	unprotected := f.Bool("unprotected", false, "")
	var domains, protect stringsFlag'''
rep(a,'''	unprotected := f.Bool("unprotected", false, "")
    quiescent:=f.Bool("quiescent",false,"refuse concurrent cooperative writers and admin during local plan capture")
	var domains, protect stringsFlag''')
a='''	f.Var(&protect, "protect-domain", "")
	f.Parse(args[1:])
	switch args[0] {'''
rep(a,'''	f.Var(&protect, "protect-domain", "")
	f.Parse(args[1:])
    if *quiescent&&args[0]!="plan"{usage()}
	switch args[0] {''')
rep('p, err := makeRecoveryPlan(*dir, f.Args(), domains)','p, err := makeRecoveryPlanMode(*dir, f.Args(), domains,*quiescent)')
bt=chr(96)
a='\t\t\tFromPlan  []string '+bt+'json:"from_the_plan,omitempty"'+bt+'\n\t\t}{p.Sum, len(p.Roots), len(p.Sources), p.Uncovered, p.FromPlan})'
b='\t\t\tFromPlan  []string '+bt+'json:"from_the_plan,omitempty"'+bt+'\n Quiescent bool '+bt+'json:"quiescent_writer_lease,omitempty"'+bt+'\n\t\t}{p.Sum, len(p.Roots), len(p.Sources), p.Uncovered, p.FromPlan,*quiescent})'
rep(a,b)
pathlib.Path(__file__).with_name(sys.argv[2] if len(sys.argv)>2 else 'native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
