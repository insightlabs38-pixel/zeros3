"""merge.py THEIRS OUT: a trial merge of section 16zz16 and its changes elsewhere (zeros3.go of this tree) with THEIRS, zeros3.go of research/df255 at 81d547adc
(which has DF252 and DF253), on the pin. It answers the 15 places that conflict there, and sends indexes of cells (16zz14) past repair and packing. From the repository root."""
import re,subprocess,sys,tempfile
mine=open('zeros3.go').read()
line='// =============================================================================\n'
i=mine.index(line+'// 16zz16. Vector indexes at scale'); j=mine.index(line+'// 17. Lifecycle / main')
sec=mine[i:j]
d=tempfile.mkdtemp()
open(d+'/mine','w').write(mine[:i]+mine[j:])
open(d+'/base','wb').write(subprocess.run(['git','show','7498f738d:zeros3.go'],stdout=subprocess.PIPE,check=True).stdout)
subprocess.run(['git','merge-file','-L','DF254','-L','base','-L','DF255',d+'/mine',d+'/base',sys.argv[1]])
s=open(d+'/mine').read()
parts=re.split(r'(?ms)^<<<<<<< DF254\n(.*?)^=======\n(.*?)^>>>>>>> DF255\n',s)
# parts: text, mine, theirs, text, ...
n=(len(parts)-1)//3
assert n==15,n
def res(i,m,t):
    if i==0: return t.replace('func (st *AnnState) due(','func (st *AnnState) DROP(')
    if i==1: return m+t
    if i==2: return t.replace('g.kept.Load() > annCacheBytes','g.kept.Load() > cmp.Or(g.room, annCacheBytes)')
    if i==3: return t
    if i==4: return m.replace('''		if err = s.annChange(w, p, head, src, m != nil); err != errAnnDense {
''','''		if p.def.cells() {
			err = s.cellChange(w, p, head, src)
		} else {
			err = s.annChange(w, p, head, src, m != nil)
		}
		if err != errAnnDense {
''')
    if i==5: return t
    if i==6: return m.replace('"steps", "abandon")','"steps", "abandon", "field", "snapshot")')
    if i==7: return t.replace('[-unmeasured]\n','[-unmeasured] [-steps N]\n')
    if i==8: return m+t
    if i==9: return t.replace('*part > 128 {','*part > 128 || *steps < 0 {')
    if i==10: return t.replace('Without: *unmeasured}','Without: *unmeasured, Steps: *steps}')
    if i==11: return m.split('\n')[0]+'\n'+t
    if i==12: return m.replace('== st.Built','== built')
    if i==13:
        pause=m[m.index('	if errors.Is(err, errAnnPaused) {'):m.index('	if err != nil {\n		return nil, err\n')]
        pause=pause.replace('\n','\n	')[:-1]
        return t.replace('''Copies: q.Copies}, AnnRefreshOptions{Gen: t.rd.root.Gen})
''','''Copies: q.Copies}, AnnRefreshOptions{Gen: t.rd.root.Gen, Steps: q.Steps})
	'''+pause.rstrip('\t').rstrip(' '))
    if i==14: return t.replace('rebuild bool, report','rebuild bool, steps int, report').replace('Rebuild: rebuild}','Rebuild: rebuild, Steps: steps}').replace('report.Table != nil {','(report.Table != nil || report.Asked) {')
out=parts[0]
for i in range(n):
    out+=res(i,parts[1+3*i],parts[2+3*i])+parts[3+3*i]
s=out
i=s.index('func (st *AnnState) DROP('); i=s.rindex('\n// due says',0,i)+1; j=s.index('const annPatience = 8',i); s=s[:i]+s[j:]
def r(a,b,n=1):
    global s
    assert s.count(a)==n,(s.count(a),a); s=s.replace(a,b)
bar='// =============================================================================\n// 17. Lifecycle / main'
r(bar,sec+bar)
r('''func (s *Store) annChange(w *annWriter, p *annPlan, head, src *RecordsReader) error {
	r, err := s.annOpen(head)
	if err != nil {
		return err
	}
''','''func (s *Store) annChange(w *annWriter, p *annPlan, head, src *RecordsReader, staged bool) error {
	r, err := s.annOpen(head)
	if err != nil {
		return err
	}
	up, err := annUpkeepOf(head, &r.g.st)
	if err != nil {
		return err
	}
''')
# --- section 16zz16: cells have no graph: their own dues, changes and builds
r('''		r, err := s.annOpen(base)
		if err != nil {
			return false, false, err
		}
		up, err := annUpkeepOf(base, &st)
		if err != nil {
			return false, false, err
		}
		if build, link, repair, pack := r.g.wants(up, st.Vertices, 1, m != nil); base != head || to != st.IndexBinding || build || link || repair || pack {
			w.res.How, w.over = "refreshed", over
			switch err = s.annChange(w, p, base, src, m != nil); err {
''','''		due, change := false, func() error { return s.annChange(w, p, base, src, m != nil) }
		if p.def.cells() { // section 16zz14: no graph, and nothing of it to repair or to pack
			build, enter := st.cellsDue(1)
			due, change = build || enter, func() error { return s.cellChange(w, p, base, src) }
		} else {
			r, err := s.annOpen(base)
			if err != nil {
				return false, false, err
			}
			up, err := annUpkeepOf(base, &st)
			if err != nil {
				return false, false, err
			}
			build, link, repair, pack := r.g.wants(up, st.Vertices, 1, m != nil)
			due = build || link || repair || pack
		}
		if base != head || to != st.IndexBinding || due {
			w.res.How, w.over = "refreshed", over
			switch err = change(); err {
''')
r('''	if m == nil && (to.Records*p.bytes() <= annPartBytes ||''','''	if m == nil && (p.def.cells() || to.Records*p.bytes() <= annPartBytes ||''')
b='''	if m, err := annStageOf(rd, p); err == nil && m != nil {
		x.Building = m.progress()
	}
'''
assert s.count(b)==1
s=s.replace(b,'')
a='''st.Vertices-st.Linked+st.Recent, p.def
		built = st.Built
'''
assert s.count(a)==1
s=s.replace(a,a+b.replace('\n\t','\n\t\t').replace('\tif m','\t\tif m',1).replace('\t\t}\n','\t\t}\n'))
open(sys.argv[2],'w').write(s)
subprocess.run(['gofmt','-w',sys.argv[2]],check=True)
