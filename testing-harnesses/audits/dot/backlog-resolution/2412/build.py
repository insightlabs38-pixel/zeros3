from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='''	Settings   RecoverySettings `json:"settings"`
	Roots      []RecoveryRoot'''
b='''	Settings   RecoverySettings `json:"settings"`
    RuntimeBudgets *BudgetPolicy `json:"runtime_budgets,omitempty"`
	Roots      []RecoveryRoot'''
assert s.count(a)==1;s=s.replace(a,b,1)
a='''	if want != p.Sum {
		return nil, recErr("%s is damaged or was changed: its SHA-256 does not match", name)
	}
	return p, nil'''
b='''	if want != p.Sum {
		return nil, recErr("%s is damaged or was changed: its SHA-256 does not match", name)
	}
    if p.RuntimeBudgets!=nil {
        b,err:=json.Marshal(p.RuntimeBudgets)
        if err!=nil{return nil,err}
        if _,err=parseBudgetPolicy(b);err!=nil{return nil,recErr("runtime budgets: %v",err)}
    }
	return p, nil'''
assert s.count(a)==1;s=s.replace(a,b,1)
a='''	Accepted    []string `json:"accepted,omitempty"`  // differences the caller accepted
	Applied     []string'''
b='''	Accepted    []string `json:"accepted,omitempty"`  // differences the caller accepted
    RuntimeUnchecked []string `json:"runtime_unchecked,omitempty"`
    RuntimeChecked []string `json:"runtime_checked,omitempty"`
	Applied     []string'''
assert s.count(a)==1;s=s.replace(a,b,1)
a='''	c := RecoveryCheck{Plan: p.Sum, Store: got.Store, Roots: len(p.Roots)}
	have := map[string]*RecoveryRoot{}'''
b='''	c := RecoveryCheck{Plan: p.Sum, Store: got.Store, Roots: len(p.Roots)}
    if p.RuntimeBudgets!=nil {c.RuntimeUnchecked=[]string{"budgets (server configuration, not applied)"}}
	have := map[string]*RecoveryRoot{}'''
assert s.count(a)==1;s=s.replace(a,b,1)
a='''func checkRecovery(planFile, dir string, accept ...string) (RecoveryCheck, error) {
	p, err := readRecoveryPlan(planFile)
	if err != nil {
		return RecoveryCheck{}, err
	}
	s, err := OpenStoreShared(dir)'''
b='''// recoveryBudgetFile reads the explicit declaration, bounded by the same
// maximum as a recovery plan, and rejects trailing JSON before native parsing.
func recoveryBudgetFile(path string) (*BudgetPolicy,error) {
    b,err:=readBoundedFile(path,recoveryMaxBytes)
    if err!=nil{return nil,err}
    dec:=json.NewDecoder(bytes.NewReader(b))
    var raw json.RawMessage
    if err:=dec.Decode(&raw);err!=nil{return nil,err}
    var extra json.RawMessage
    if err:=dec.Decode(&extra);err!=io.EOF{return nil,recErr("runtime budgets have trailing data")}
    p,err:=parseBudgetPolicy(raw)
    if err!=nil{return nil,err}
    return &p,nil
}

func checkRecovery(planFile, dir string, accept ...string) (RecoveryCheck, error) {
    return checkRecoveryWithBudget(planFile,dir,"",accept...)
}

func checkRecoveryWithBudget(planFile, dir, budgetFile string, accept ...string) (RecoveryCheck,error) {
	p, err := readRecoveryPlan(planFile)
	if err != nil {
		return RecoveryCheck{}, err
	}
    var actual *BudgetPolicy
    if budgetFile!=""{
        if p.RuntimeBudgets==nil{return RecoveryCheck{},recErr("the plan has no runtime budget declaration")}
        actual,err=recoveryBudgetFile(budgetFile)
        if err!=nil{return RecoveryCheck{},err}
    }
	s, err := OpenStoreShared(dir)'''
assert s.count(a)==1;s=s.replace(a,b,1)
a='''	return p.compare(got, accept...), nil
}

// ---- restoring ----'''
b='''    c:=p.compare(got,accept...)
    if actual!=nil {
        want,err:=json.Marshal(p.RuntimeBudgets);if err!=nil{return c,err}
        have,err:=json.Marshal(actual);if err!=nil{return c,err}
        c.RuntimeUnchecked=nil
        c.RuntimeChecked=[]string{"budgets (declaration only)"}
        if !bytes.Equal(want,have){
            c.Different=append(c.Different,"runtime budgets: supplied declaration differs from the plan")
            c.Same=false
        }
    }
    return c,nil
}

// ---- restoring ----'''
assert s.count(a)==1;s=s.replace(a,b,1)
a='''  plan -store DIR [-domain DIR ...] [ARCHIVE...] -out PLAN'''
b='''  plan -store DIR [-domain DIR ...] [-budgets FILE] [ARCHIVE...] -out PLAN'''
assert s.count(a)==1;s=s.replace(a,b,1)
a='''  check -plan PLAN -store DIR [-unprotected]   compare a store with the plan: missing, different and extra roots, settings'''
b='''  check -plan PLAN -store DIR [-unprotected] [-budgets FILE]
         compare a store with the plan; an explicit runtime budget declaration is never applied'''
assert s.count(a)==1;s=s.replace(a,b,1)
i=s.index('func runRecoveryCmd(');j=s.index('\n}\n',i)+2;f=s[i:j]
a='''	unprotected := f.Bool("unprotected", false, "")
	var domains'''
b='''	unprotected := f.Bool("unprotected", false, "")
    budgetFile:=f.String("budgets","","")
	var domains'''
assert f.count(a)==1;f=f.replace(a,b,1)
a='''	f.Parse(args[1:])
	switch args[0] {'''
b='''	f.Parse(args[1:])
    if *budgetFile!="" && args[0]!="plan" && args[0]!="check"{usage()}
	switch args[0] {'''
assert f.count(a)==1;f=f.replace(a,b,1)
a='''		p, err := makeRecoveryPlan(*dir, f.Args(), domains)
		fail(err)
		b, err := p.seal()'''
b='''        var declaration *BudgetPolicy
        if *budgetFile!=""{
            var err error
            declaration,err=recoveryBudgetFile(*budgetFile)
            fail(err)
        }
		p, err := makeRecoveryPlan(*dir, f.Args(), domains)
		fail(err)
        p.RuntimeBudgets=declaration
		b, err := p.seal()'''
assert f.count(a)==1;f=f.replace(a,b,1)
a='''		c, err := checkRecovery(*plan, *dir, accept...)'''
b='''		c, err := checkRecoveryWithBudget(*plan, *dir, *budgetFile, accept...)'''
assert f.count(a)==1;f=f.replace(a,b,1)
s=s[:i]+f+s[j:];Path(sys.argv[2]).write_text(s)
