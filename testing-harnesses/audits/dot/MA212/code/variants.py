from pathlib import Path
s=Path("base/zeros3.go").read_text()

def make(minimum):
    q=s
    a=q.index("type nsTableWriter struct")
    b=q.index("\n}",a)
    q=q[:b]+"\n\tprior *nsDirectory\n\tpriorIndex int"+q[b:]
    a=q.index("func (w *nsTableWriter) add(")
    b=q.index("func (w *nsTableWriter) flush(",a)
    f=q[a:b]
    intro="""	if w.prior != nil {
		for w.priorIndex < len(w.prior.Ends) {
			i := w.priorIndex
			var begin uint32
			if i > 0 {
				begin = w.prior.Ends[i-1]
			}
			pivot := w.prior.Keys[begin:w.prior.Ends[i]]
			if bytes.Compare(key, pivot) < 0 {
				break
			}
			w.priorIndex++
			if i > 0 && w.nrows > 0 && len(w.page) >= MINIMUM {
				if err := w.flush(); err != nil {
					return err
				}
			}
		}
	}
""".replace("MINIMUM",str(minimum))
    mark="	if w.nrows == 0 {"
    assert f.count(mark)==1
    f=f.replace(mark,intro+mark)
    limit="	if len(w.page) >= nsPageTarget {"
    assert f.count(limit)==1
    f=f.replace(limit,"""	target:=nsPageTarget
	if w.prior != nil && w.priorIndex < len(w.prior.Ends) {
		target=nsPageTarget*3/2
	}
	if len(w.page) >= target {""",1)
    q=q[:a]+f+q[b:]
    a=q.index("func (s *Store) nsWriteGeneration(")
    b=q.index("// ---- generation file: reader",a)
    f=q[a:b]
    for w,t in (("ow","Obj"),("hw","Hist")):
        x=f"{w} := &nsTableWriter{{out: out}}"
        assert f.count(x)==1
        f=f.replace(x,x+f"""
	if snap.gen != nil {{
		{w}.prior = &snap.gen.meta.{t}
	}}""")
    return q[:a]+f+q[b:]

Path("anchored/zeros3.go").write_text(make(0))
Path("fill/zeros3.go").write_text(make(8192))
