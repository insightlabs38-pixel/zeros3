import pathlib,sys,subprocess,difflib
p=pathlib.Path(sys.argv[1]);s=p.read_text()
assert subprocess.check_output(['git','hash-object',str(p)],text=True).strip()=='1baf52aba7b0f17a40d9b176629462465becff13'
a='func (c *rgPlanCache) get(kind byte, k [32]byte) []byte {'
b='''func (c *rgPlanCache) get(kind byte, k [32]byte) (out []byte) {
	traceStart := time.Now()
	defer func(){backlogPlanGet3626(kind,k,out!=nil,time.Since(traceStart))}()'''
assert s.count(a)==1;s2=s.replace(a,b)
a='func (c *rgPlanCache) put(kind byte, k [32]byte, raw []byte) {'
b='''func (c *rgPlanCache) put(kind byte, k [32]byte, raw []byte) {
	tracePutStart := time.Now()'''
assert s2.count(a)==1;s2=s2.replace(a,b)
# Exact local tuple: only this function has both payload and name.
a='''	payload := z.Bytes()
	name := rgPlanName(kind, k)
	c.mu.Lock()'''
b='''	payload := z.Bytes()
	backlogPlanPut3626(kind,k,len(raw),len(payload),tracePutStart,time.Since(tracePutStart))
	name := rgPlanName(kind, k)
	c.mu.Lock()'''
assert s2.count(a)==1;s2=s2.replace(a,b)
pathlib.Path('studies/3626/instrumentation.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),s2.splitlines(True),'a/zeros3.go','b/zeros3.go')))
