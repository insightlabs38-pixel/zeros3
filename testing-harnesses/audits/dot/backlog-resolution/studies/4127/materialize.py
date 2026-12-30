import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
def replace(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b,1)
replace('compiled    *compiledAuthCandidate\n\tcompiledCPU', 'compiled    *compiledAuthCandidate\n\tcompiledReceipt *rgCompiledSelected\n\tcompiledCPU')
# Add independent public report fields, avoid assigning unrelated cache counters.
needle='\tCorrupt         int   `json:"corrupt,omitempty"`'
replace(needle,'\tCompiledHits int `json:"compiled_hits,omitempty"`\n\tCompiledMisses int `json:"compiled_misses,omitempty"`\n'+needle)
replace('''func (g *rgGraph) compiledOpts(ctx context.Context, m *authMigrator, eligible []int32) error {
	var retainedBytes int64
	retained := make(map[[32]byte][]byte)''','''func (g *rgGraph) compiledOpts(ctx context.Context, m *authMigrator, eligible []int32) error {
	var retainedBytes int64
	retained := make(map[[32]byte][]byte)
    paced := g.pol.WorkBudget > 0 || g.pol.yield != nil
    var retainedSizes map[[32]byte]int64
    if paced { retainedSizes = make(map[[32]byte]int64) }''')
replace('''			target, err := m.source(nd.obj.man)
			if err != nil {
				return err
			}
			_, targetGzip := gzipHeaderLen(target)
			prior := history[:at]''','''			var target []byte
            var targetGzip error
            if !paced {
                var err error
                target, err = m.source(nd.obj.man)
                if err != nil { return err }
                _, targetGzip = gzipHeaderLen(target)
            }
			prior := history[:at]''')
replace('''				bn := g.nodes[u]
				base, err := m.source(bn.obj.man)''','''				bn := g.nodes[u]
                if paced {
                    if err := g.compiledPacedPair(ctx,m,nd,bn,u,retainedSizes,&retainedBytes,retainedLimit);err != nil{return err}
                    continue
                }
				base, err := m.source(bn.obj.man)''')
replace('''			if o.compiled != nil {
				if err := s.stageCompiledAuthority(ctx, o.compiled, g.pol.ReserveFreeBytes); err != nil {''','''			if o.compiled != nil {
                fresh, err := g.recompileSelectedReceipt(ctx,nd,o)
                if err != nil {
                    if ctx.Err()!=nil{return ctx.Err()}
                    return fail(err)
                }
				if err := s.stageCompiledAuthority(ctx, fresh, g.pol.ReserveFreeBytes); err != nil {''')
impl=pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()
s+='\n'+impl+'\n'
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
