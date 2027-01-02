from pathlib import Path
import subprocess,tempfile
with tempfile.TemporaryDirectory(dir='/tmp') as d:
 p=Path(d)/'zeros3.go';p.write_bytes(Path('owner267/zeros3.go').read_bytes())
 subprocess.run(['patch','--batch','--fuzz=0','-p1','-d',d],stdin=open('studies/5663/candidate.patch','rb'),check=True)
 src=p.read_text()
def edit(a,b):
 global src
 assert src.count(a)==1,(a[:120],src.count(a));src=src.replace(a,b)
# A prior seed is provenance, not a numerical outcome. Keep rank proof's
# independent outcome equality exactly as stock and do not copy its metadata.
import re
src,n=re.subn(r'\n\s*Seed\s+\*IndexBinding\s+`json:"seed,omitempty"` // exact prior result used to initialize ranks','',src);assert n==1
edit('\tseed    *TypedReader\n','\tseed    *TypedReader\n\tseedBinding *IndexBinding\n')
edit('\t\to.Seed = &b','\t\tr.seedBinding = &b')
edit('type AnalyticsRun struct {\n','type AnalyticsRun struct {\n\tSeed *IndexBinding // exact initialization input, if used\n')
edit('''\ta.finish()
	return fn(a)
}''','''\ta.Seed = r.seedBinding
	a.finish()
	return fn(a)
}''')
edit('''type anaKept struct {
	Def     AnalyticsDef     `json:"def"`
	Source  IndexBinding     `json:"source"`
	Outcome AnalyticsOutcome `json:"outcome"`
}''','''type anaKept struct {
	Def     AnalyticsDef     `json:"def"`
	Source  IndexBinding     `json:"source"`
	Outcome AnalyticsOutcome `json:"outcome"`
	Seed *IndexBinding `json:"seed,omitempty"`
}''')
edit('type AnalyticsResult struct {\n','type AnalyticsResult struct {\n\tSeed *IndexBinding `json:"seed,omitempty"`\n')
edit('k := &anaKept{a.Def, a.Source, a.Outcome}','k := &anaKept{Def:a.Def, Source:a.Source, Outcome:a.Outcome, Seed:a.Seed}')
edit('if b := k.Outcome.Seed; b != nil {','if b := k.Seed; b != nil {')
src=src.replace('Outcome: a.Outcome, Work: &a.Work','Outcome: a.Outcome, Seed:a.Seed, Work: &a.Work')
# Existing result inspection/unchanged refresh preserves seed provenance.
src=src.replace('Outcome: k.Outcome, Answers:', 'Outcome: k.Outcome, Seed:k.Seed, Answers:').replace('Outcome: k.Outcome, Work:', 'Outcome: k.Outcome, Seed:k.Seed, Work:').replace('Outcome: k.Outcome}))','Outcome: k.Outcome, Seed:k.Seed}))').replace('Outcome: k.Outcome}), nil','Outcome: k.Outcome, Seed:k.Seed}), nil')
edit('type AnalyticsProof struct {\n','type AnalyticsProof struct {\n\tSeed *IndexBinding `json:"seed,omitempty"`\n\tSeedAvailable bool `json:"seed_available,omitempty"` // retained root has the recorded identity; not its numerical proof\n')
edit('''\tout := &AnalyticsProof{Root: t.rd.root, Source: k.Source, Outcome: k.Outcome, Vertices: uint64(len(p.ids))}
	switch k.Def.Algorithm''','''\tout := &AnalyticsProof{Root: t.rd.root, Source: k.Source, Outcome: k.Outcome, Seed:k.Seed, Vertices: uint64(len(p.ids))}
	if b:=k.Seed;b!=nil {
		seed,err:=s.RecordsRootAt(b.Source,b.Gen)
		if err==nil {
			prior,e:=anaAdmit(seed)
			if e!=nil || anaBinding(seed)!=*b || prior.Def.Algorithm!=anaPagerank || prior.Outcome.End!="converged" || prior.Source.Source!=k.Source.Source || prior.Source.Gen>k.Source.Gen {
				return nil,p.bad("the retained rank seed does not match its binding")
			}
			// The ring's fixed point depends on graph and definition; the old seed
			// was from the very same definition, verified independently at creation.
			x,_:=json.Marshal(prior.Def); y,_:=json.Marshal(k.Def)
			if !bytes.Equal(x,y) { return nil,p.bad("rank seed definition differs") }
			out.SeedAvailable=true
		} else if !errors.Is(err,errNoSuchRecords) {return nil,err}
		// If the old result was pruned, the final numerical proof is still complete.
	}
	switch k.Def.Algorithm''')
# The seed is admitted at creation, not its numerical proof; final rank certificate independent.
src=src.replace("was from the very same definition, verified independently at creation.","was from the same definition. Its binding is checked, not its numerical proof.")
with tempfile.TemporaryDirectory(dir='/tmp') as d:
 p=Path(d)/'zeros3.go';p.write_text(src)
 subprocess.run(['/tmp/zs-go1275/go/bin/gofmt','-w',str(p)],check=True)
 a=subprocess.run(['diff','-u','--label','a/zeros3.go','--label','b/zeros3.go','owner267/zeros3.go',str(p)],stdout=subprocess.PIPE);assert a.returncode==1
 Path('studies/5672/candidate.patch').write_bytes(a.stdout)
 subprocess.run(['git','hash-object',str(p)],check=True);subprocess.run(['sha256sum',str(p)],check=True)
