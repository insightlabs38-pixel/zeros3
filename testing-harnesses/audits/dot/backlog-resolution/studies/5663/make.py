from pathlib import Path
import subprocess,tempfile
src=Path("owner267/zeros3.go").read_text()
def edit(a,b):
 global src
 assert src.count(a)==1,(a[:100],src.count(a));src=src.replace(a,b)
edit('type AnalyticsOutcome struct {\n','type AnalyticsOutcome struct {\n\tSeed *IndexBinding `json:"seed,omitempty"` // exact prior result used to initialize ranks\n')
edit('\tctx     context.Context\n\ts       *Store\n\tg       *GraphReader\n\tix      *AdjReader\n\tdef     *AnalyticsDef', '\tctx     context.Context\n\ts       *Store\n\tg       *GraphReader\n\tix      *AdjReader\n\tseed    *TypedReader\n\tdef     *AnalyticsDef')
edit('func (r *anaRun) pagerank(o *AnalyticsOutcome)',Path('studies/5663/extension.go.txt').read_text()+'\nfunc (r *anaRun) pagerank(o *AnalyticsOutcome)')
edit('''\tif src == nil {
		for v := range x {
			x[v] = extra(uint64(v), 0)
		}
	}
	for i, v := range src {
		x[v] = extra(uint64(i), 0)
	}
	sums := make([]struct{ in, hi, lo uint64 }, r.part)''','''\twarm, err := r.warmRanks(x, src)
	if err != nil { return nil, err }
	if warm {
		b := anaBinding(r.seed.rd.root)
		o.Seed = &b
	} else {
		if src == nil {
			for v := range x { x[v] = extra(uint64(v), 0) }
		}
		for i, v := range src { x[v] = extra(uint64(i), 0) }
	}
	sums := make([]struct{ in, hi, lo uint64 }, r.part)''')
edit('''func (s *Store) anaCompute(ctx context.Context, g *GraphReader, d *AnalyticsDef, o AnalyticsOptions, fn func(*AnalyticsRun) error) error {
	r, err := s.anaOpen''','''func (s *Store) anaCompute(ctx context.Context, g *GraphReader, d *AnalyticsDef, o AnalyticsOptions, fn func(*AnalyticsRun) error) error {
	return s.anaComputeSeed(ctx,g,d,o,nil,fn)
}

func (s *Store) anaComputeSeed(ctx context.Context, g *GraphReader, d *AnalyticsDef, o AnalyticsOptions, seed *TypedReader, fn func(*AnalyticsRun) error) error {
	r, err := s.anaOpen''')
edit('''\tdefer r.close()
	a := &AnalyticsRun{Def: *d, Source: anaBinding(g.rd.root), r: r}''','''\tdefer r.close()
	r.seed = seed
	a := &AnalyticsRun{Def: *d, Source: anaBinding(g.rd.root), r: r}''')
edit('''func (s *Store) AnalyticsRefresh(ctx context.Context, id string, gen uint64, o AnalyticsOptions) (out *AnalyticsResult, err error) {
	if s.sharedOpen''','''func (s *Store) AnalyticsRefresh(ctx context.Context, id string, gen uint64, o AnalyticsOptions) (*AnalyticsResult, error) {
	return s.analyticsRefresh(ctx,id,gen,o,false)
}

// AnalyticsRefreshWarm explicitly uses the retained converged ranks of this
// result as initialization for a newer graph generation. Its result may have
// different rank bits from a cold run but has the same independently checked
// error bound. Old results and ordinary refreshes retain their original format.
func (s *Store) AnalyticsRefreshWarm(ctx context.Context, id string, gen uint64, o AnalyticsOptions) (*AnalyticsResult, error) {
	return s.analyticsRefresh(ctx,id,gen,o,true)
}

func (s *Store) analyticsRefresh(ctx context.Context, id string, gen uint64, o AnalyticsOptions, warm bool) (out *AnalyticsResult, err error) {
	if s.sharedOpen''')
edit("""	defer g.Close()
	how, err := s.anaAnswers(ctx, k, g.rd.root)""","""	defer g.Close()
	if warm && (k.Def.Algorithm != anaPagerank || k.Outcome.End != "converged" || g.rd.root.Gen < k.Source.Gen) {
		return nil, anaErr("warm refresh requires converged ranks and a nonolder graph generation")
	}
	how, err := s.anaAnswers(ctx, k, g.rd.root)""")
edit('''\tif err := s.anaCompute(ctx, g, &k.Def, o, func(a *AnalyticsRun) error {
		out, err = s.anaStore(ctx, a, head)''','''\tvar seed *TypedReader
	if warm {
		if k.Def.Algorithm != anaPagerank || k.Outcome.End != "converged" || g.rd.root.Gen <= k.Source.Gen {
			return nil, anaErr("warm refresh requires converged ranks and a newer graph generation")
		}
		seed, err = s.TypedOpen(id,head.Gen)
		if err != nil { return nil, err }
		defer seed.Close()
		if anaBinding(seed.rd.root) != anaBinding(head) { return nil, anaErr("seed root changed") }
		if err := func() error { defer s.beginRead()(); _, err := s.typedAdmit(seed.rd.root,nil); return err }(); err != nil { return nil, err }
	}
	if err := s.anaComputeSeed(ctx, g, &k.Def, o, seed, func(a *AnalyticsRun) error {
		out, err = s.anaStore(ctx, a, head)''')
edit('''\tif x, err := k.Def.schema(); err != nil || r.Schema != 1''','''\tif b := k.Outcome.Seed; b != nil {
		if k.Def.Algorithm != anaPagerank || !validSnapshotID(b.Source) || b.Gen == 0 || (b.Source == r.ID && b.Gen >= r.Gen) || b.Records <= 0 || len(b.Commitment) != 64 || len(b.Contents) != 64 {
			return nil, fmt.Errorf("%w: invalid rank seed binding", errRecordsRoot)
		}
		if _, err := hex.DecodeString(b.Commitment); err != nil { return nil, errRecordsRoot }
		if _, err := hex.DecodeString(b.Contents); err != nil { return nil, errRecordsRoot }
	}
	if x, err := k.Def.schema(); err != nil || r.Schema != 1''')
# Keep prior seed reference as an informational record; numerical proof continues independently.
with tempfile.TemporaryDirectory(dir='/tmp') as d:
 p=Path(d)/"zeros3.go";p.write_text(src)
 subprocess.run(['/tmp/zs-go1275/go/bin/gofmt','-w',str(p)],check=True)
 a=subprocess.run(['diff','-u','--label','a/zeros3.go','--label','b/zeros3.go','owner267/zeros3.go',str(p)],stdout=subprocess.PIPE)
 assert a.returncode==1
 Path('studies/5663/candidate.patch').write_bytes(a.stdout)
 subprocess.run(['git','hash-object',str(p)],check=True);subprocess.run(['sha256sum',str(p)],check=True)
