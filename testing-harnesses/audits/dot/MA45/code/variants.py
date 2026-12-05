from pathlib import Path
import sys

src=Path(sys.argv[1]).read_text()
out=Path(sys.argv[2])
out.mkdir(parents=True,exist_ok=True)

def span(src,start,end,fn):
    a=src.index(start)
    b=src.index(end,a+len(start))
    return src[:a]+fn(src[a:b])+src[b:]

def one(s,a,b):
    assert s.count(a)==1,(s.count(a),a[:110])
    return s.replace(a,b,1)

def exec_edit(src,mode):
    def patch(s):
        if mode=="residual":
            s=one(s,"\tn := 0\n","\tn := 0\n\tvar hasResidual bool\n")
            s=one(s,"\t\to := ops[i]\n","\t\to := ops[i]\n\t\thasResidual = hasResidual || o.res != nil\n")
            s=one(s,"\t// residual copies:","\tif !hasResidual {\n\t\treturn n, nil\n\t}\n\t// residual copies:")
        if mode=="first":
            s=one(s,"\ti := sort.Search(len(ops), func(i int) bool { return ops[i].tpos+ops[i].n > off })","""	i := 0
	if len(ops) != 0 && ops[0].tpos+ops[0].n <= off {
		i = sort.Search(len(ops), func(i int) bool { return ops[i].tpos+ops[i].n > off })
	}""")
        if mode=="ordered":
            s=one(s,"\tn := 0\n","\tn := 0\n\tvar disordered bool\n")
            s=one(s,"\t\t\tcs = append(cs, authCopy{o.base, o.off + skip, int64(take), n})","""			c := authCopy{o.base, o.off + skip, int64(take), n}
			if j := len(cs)-1; !disordered && j >= 0 {
				prev := cs[j]
				disordered = prev.base > c.base || prev.base == c.base && prev.src > c.src
			}
			cs = append(cs, c)""")
            s=one(s,"\t\tslices.SortFunc(cs, func(a, b authCopy) int { return cmp.Or(cmp.Compare(a.base, b.base), cmp.Compare(a.src, b.src)) })","""		if disordered {
			slices.SortFunc(cs, func(a, b authCopy) int { return cmp.Or(cmp.Compare(a.base, b.base), cmp.Compare(a.src, b.src)) })
		}""")
        return s
    return span(src,"func (x *authExecState) exec(","\nfunc authReadFull(",patch)

def residual_hint(src):
    src=span(src,"func (d *authDeltaBody) ReadAt(","// ---- windowed delta bodies",lambda s:one(one(s,"d.x.exec(","d.x.execMode("),"f.tpos+f.span-off))], off)","f.tpos+f.span-off))], off, f.mode&xdModeResid != 0)"))
    src=span(src,"func (b *authWinBody) exec(","// unit returns",lambda s:one(one(s,"ops, err := b.unit(","ops, mayResidual, err := b.unit("),"b.x.exec(ops, b.bases, p[n:], off+int64(n))","b.x.execMode(ops, b.bases, p[n:], off+int64(n), mayResidual)"))
    def unit(s):
        s=one(s,"([]xdOp, error) {","([]xdOp, bool, error) {")
        s=one(s,"return nil, err","return nil, false, err")
        return one(s,"return pr.ops, err","return pr.ops, b.wr.coded && sg.mode&xdModeResid != 0, err")
    src=span(src,"func (b *authWinBody) unit(","// cached returns",unit)
    def executor(s):
        s=one(s,"func (x *authExecState) exec(ops []xdOp, bases []authBody, p []byte, off int64) (int, error) {","""func (x *authExecState) exec(ops []xdOp, bases []authBody, p []byte, off int64) (int, error) {
	return x.execMode(ops, bases, p, off, true)
}

// execMode can skip the residual pass only for a program validated without the residual mode.
func (x *authExecState) execMode(ops []xdOp, bases []authBody, p []byte, off int64, mayResidual bool) (int, error) {""")
        return one(s,"\t// residual copies:","\tif !mayResidual {\n\t\treturn n, nil\n\t}\n\t// residual copies:")
    return span(src,"func (x *authExecState) exec(","\nfunc authReadFull(",executor)

def global_mru(src):
    for key,end,indent in [("get","// load returns","\t"),("load","// authWinBody serves","\t\t")]:
        src=span(src,f"func (c *authWinCache) {key}(",end,lambda s:one(s,indent+"c.unlink(e)\n"+indent+"c.pushFront(e)",indent+"if e != c.head {\n"+indent+"\tc.unlink(e)\n"+indent+"\tc.pushFront(e)\n"+indent+"}"))
    return src

def local_mru(src):
    return span(src,"func (b *authWinBody) cached(","// authExecState",lambda s:one(s,"""		if i := slices.Index(b.porder, k); i < len(b.porder)-1 {
			b.porder = append(slices.Delete(b.porder, i, i+1), k)
		}""","""		if last := len(b.porder)-1; last > 0 && b.porder[last] != k {
			i := slices.Index(b.porder, k)
			copy(b.porder[i:last], b.porder[i+1:])
			b.porder[last] = k
		}"""))

def near_mru(src):
    return span(local_mru(src),"func (b *authWinBody) cached(","// authExecState",lambda s:one(s,"""			i := slices.Index(b.porder, k)
			copy(b.porder[i:last], b.porder[i+1:])
			b.porder[last] = k""","""			if b.porder[last-1] == k {
				// A segment hit often alternates with its directory.
				b.porder[last-1], b.porder[last] = b.porder[last], k
			} else {
				i := slices.Index(b.porder, k)
				copy(b.porder[i:last], b.porder[i+1:])
				b.porder[last] = k
			}"""))

def window_cursor(src):
    def patch(s):
        a=s.index("\t\tfi := b.wr.frameAt(off)")
        e=s.index("\n\t\tk := copy(p[n:], b.win[off-fs:])",a)
        old=s[a:e]
        new=one(old,"\t\tfs, fl :=","\t\tfs, fl =")
        new=one(new,"\t\tfi := b.wr.frameAt(off)","\t\tfi := b.wr.frameAt(off)\n\t\tvar fl int64")
        new='\n'.join('\t'+line if line else line for line in new.splitlines())
        return s[:a]+"""		fs := b.off
		if fs < 0 || off < fs || off-fs >= int64(len(b.win)) {
"""+new+"\n\t\t}"+s[e:]
    return span(src,"func (b *authWinBody) ReadAt(","// window reconstructs",patch)

def digest(src):
    return span(src,"func (s *Store) authOpenReader(","// ---- reachability",lambda s:one(s,"""	rd := &authObjReader{ctx: ctx, body: body, off: rng.start, end: rng.end, whole: whole, h: sha256.New(), want: sha}
	first, err := rd.next()""","""	rd := &authObjReader{ctx: ctx, body: body, off: rng.start, end: rng.end, whole: whole, want: sha}
	if whole {
		rd.h = sha256.New()
	}
	first, err := rd.next()"""))

variants={"stock":src,**{m:exec_edit(src,m) for m in ("first","residual","ordered")},
          "mru-global":global_mru(src),"mru-local":local_mru(src),"near-mru":near_mru(src),"residual-hint":residual_hint(src),"digest":digest(src),"cursor":window_cursor(src)}
modes=sys.argv[3:] or list(variants)
if modes and modes[0]=="compose":
    s=src
    for m in modes[1:]:
        s=({"mru-global":global_mru,"mru-local":local_mru,"near-mru":near_mru,"residual-hint":residual_hint,"digest":digest,"cursor":window_cursor}[m](s) if m in ("mru-global","mru-local","near-mru","residual-hint","digest","cursor") else exec_edit(s,m))
    (out/"zeros3.go").write_text(s)
else:
    for m in modes:
        md=out/m
        md.mkdir(exist_ok=True)
        (md/"zeros3.go").write_text(variants[m])
