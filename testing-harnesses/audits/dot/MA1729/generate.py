from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
o='type repackOptions struct {'
assert s.count(o)==1
s=s.replace(o,o+'''
	// Offline owner allows verified planner records to be reused within one probe family.
	reconImmutable bool''')
o='return store.repack(rr, opt)'
assert s.count(o)==1
s=s.replace(o,'opt.reconImmutable = true\n\t'+o)
a=s.index('func (s *Store) repack(rr ');b=s.index('func (s *Store) planRecon(',a)
q=s[a:b]
o='s.planRecon(live, false)'
assert q.count(o)==1
s=s[:a]+q.replace(o,'s.planReconWithRecordHints(live,false,opt.reconImmutable)')+s[b:]
o='func (s *Store) planRecon(live *liveSet, all bool) (*reconPlan, error) {'
assert s.count(o)==1
s=s.replace(o,o+'''
	return s.planReconWithRecordHints(live,all,false)
}
func (s *Store) planReconWithRecordHints(live *liveSet,all,immutable bool)(*reconPlan,error){''')
o='s.probeReconFamily(fam, live, reconMaxProbes-plan.Probes)'
assert s.count(o)==1
s=s.replace(o,'s.probeReconFamilyWithHints(fam,live,reconMaxProbes-plan.Probes,immutable)')
o='func (s *Store) probeReconFamily(fam []*authRecord, live *liveSet, budget int) (*reconFamily, error) {'
assert s.count(o)==1
s=s.replace(o,o+'''
	return s.probeReconFamilyWithHints(fam,live,budget,false)
}
func(s *Store) probeReconFamilyWithHints(fam []*authRecord, live *liveSet,budget int, immutable bool)(*reconFamily,error){''')
a=s.index('func(s *Store) probeReconFamilyWithHints');b=s.index('// isHeader reports',a)
q=s[a:b];k=q.rindex('\tfor _, r := range fam {')
q=q[:k]+'''	var hints map[[32]byte]*authRecord
	if immutable {
		hints = make(map[[32]byte]*authRecord,len(fam))
		for _,r:=range fam{hints[r.SHA]=r}
	}
'''+q[k:]
o='			ctx := s.newAuthCtx()'
assert q.count(o)==1
q=q.replace(o,o+'\n\t\t\tctx.reconRecords=hints')
s=s[:a]+q+s[b:]
o='type authCtx struct {'
assert s.count(o)==1
s=s.replace(o,o+'''
	// reconRecords is preloaded metadata only for an exclusive offline probe.
	// Unlike overlay, it must not suppress the ordinary reload-on-error path.
	reconRecords map[[32]byte]*authRecord''')
a=s.index('func (c *authCtx) record');b=s.index('func (c *authCtx) charge',a)
q=s[a:b]
o='return c.s.authLoad(sha)'
assert q.count(o)==1
s=s[:a]+q.replace(o,'''if rec:=c.reconRecords[sha];rec!=nil{return rec,nil}
	'''+o)+s[b:]
p.write_text(s)
