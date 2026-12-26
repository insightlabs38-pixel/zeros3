import pathlib,sys,difflib,subprocess,os
base=pathlib.Path(sys.argv[1]);d=pathlib.Path(sys.argv[2]);s=base.read_text();o=s
def one(a,b):
 global o
 assert o.count(a)==1,(a[:120],o.count(a));o=o.replace(a,b,1)
one('\tzl           map[int]*authZN7Info // tensor layouts of model-shaped contents (nil entry: not a model)','\tzl           map[int]*authZN7Info // tensor layouts of model-shaped contents (nil entry: not a model)\n\tznFallback *authCand // fresh generic comparison for this numeric target, consumed once')
one('func (m *authMigrator) process(i int, o *authObj) error {\n\tpol := m.pol','func (m *authMigrator) process(i int, o *authObj) error {\n\tm.znFallback=nil\n\tpol := m.pol')
a=o.index('func (m *authMigrator) process(i int');z=o.index('// --- structural representation candidate',a)
f=o[a:z];old='\tif pol.AllowDelta {\n\t\tcands := m.candidates(i, sk, false)'
assert f.count(old)==1
f=f.replace(old,'\tif pol.AllowDelta {\n\t\tif m.znFallback!=nil {best=m.znFallback;m.znFallback=nil}else{\n\t\tcands := m.candidates(i, sk, false)')
old='\t\tif pol.cache != nil && best != nil && !pol.Apply {'
assert f.count(old)==1;f=f.replace(old,'\t\t}\n'+old)
o=o[:a]+f+o[z:]
anchor='// tryZN7 plans (and, when applying, commits) a ZN7 container'
helper='''// A stale scalar for a generic envelope cannot decide against a numeric
// candidate. Rebuild only that prior generic path at the current frontier,
// using its normal ordered base roster and exact native pricing. If it wins,
// process consumes this new candidate rather than building it twice.
func (m *authMigrator) freshGenericForZN7(i int,o *authObj) *authCand {
    if o.man.TotalLength>authWindowMin{return nil}
    target,e:=m.source(o.man);if e!=nil{return nil}
    sk:=authFeatures(target,16)
    cands:=m.candidates(i,sk,false)
    var srcs []xdSrc
    var idxs []int
    for _,j:=range cands {
        bo:=m.order[j];b,e:=m.source(bo.man);if e!=nil{continue}
        srcs=append(srcs,xdSrc{bo.sha,b});idxs=append(idxs,j)
    }
    if len(srcs)==0{return nil}
    return m.bestDelta(o,target,sk,srcs,idxs)
}

'''
one(anchor,helper+anchor)
one('if c := pol.cache; c != nil && !pol.CompactNumericBases && c.znAdded[o.sha] != 0 {','if c := pol.cache; c != nil && !c.stale && !pol.CompactNumericBases && c.znAdded[o.sha] != 0 {')
old='''\t// A generic delta plan that is already known and cheaper wins; otherwise the container is the better model of float data.
\tif c := pol.cache; c != nil {
\t\tif g, ok := c.deltaAdd[o.sha]; ok && g <= added {
\t\t\treturn false, nil
\t\t}
\t}
\tif plan.Saving < pol.MinSaving {
\t\treturn false, nil
\t}'''
new='''    if plan.Saving < pol.MinSaving {
        return false,nil
    }
    // Existing non-stale generic hint semantics are unchanged. A stale hint
    // only triggers a fresh actual generic comparison, not a price decision.
    if c:=pol.cache;c!=nil {
        if g,ok:=c.deltaAdd[o.sha];ok {
            if c.stale {
                if current:=m.freshGenericForZN7(i,o);current!=nil&&current.added<=added {
                    m.znFallback=current
                    return false,nil
                }
                if e:=m.ctx.Err();e!=nil{return false,e}
            }else if g<=added{return false,nil}
        }
    }'''
one(old,new)
o=subprocess.run([os.environ.get('GOFMT','gofmt')],input=o,text=True,capture_output=True,check=True).stdout
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),o.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
