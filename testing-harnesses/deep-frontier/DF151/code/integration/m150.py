# three-way merge of zeros3.go with DF150, its section 16za taken out first and put back whole
import re,subprocess,sys
S='/tmp/claude-0/-home-user-zeros3/7ebdb4ac-2573-5ce2-ac4f-72c1662b1aad/scratchpad/'
BASE='1fc9e1f78ea8fee80fd1e4dcdf62f056dd8012de'
git=lambda *a: subprocess.run(['git',*a],check=True,stdout=subprocess.PIPE,text=True).stdout
ours,theirs,base=git('show','HEAD:zeros3.go'),git('show',sys.argv[1]+':zeros3.go'),git('show',BASE+':zeros3.go')
bar='// '+'='*77+'\n'
def section(s,head,nxt):
    a=s.index(bar+head); b=s.index(bar+nxt,a); return a,b
a,b=section(theirs,'// 16za. ','// 17. Lifecycle'); sec=theirs[a:b]; theirs=theirs[:a]+theirs[b:]
for n,t in (('o',ours),('b',base),('t',theirs)): open(S+'mf.'+n,'w').write(t)
s=subprocess.run(['git','merge-file','-p',S+'mf.o',S+'mf.b',S+'mf.t'],stdout=subprocess.PIPE,text=True).stdout
i=s.index(bar+'// 17. Lifecycle'); s=s[:i]+sec+s[i:]
def pick(m):
    o,t=m[1],m[2]
    if 'so do volume roots' in o: return o.replace('x != volLogFeature //','x != volLogFeature && x != fileTreeFeature //').replace('volume roots and logs','volume and file tree roots and logs')
    if 'x != authZN7Feature' in o: return o.replace('x != volumeFeature &&','x != volumeFeature && x != fileTreeFeature &&')
    if 'n := v.size()' in o: return o+'	if v.ft != nil {\n		n += v.ft.cost\n	}\n'
    if 'return s.rootGenerations(volumeKind, vol)' in t:
        return t.replace('	ents, err := os.ReadDir(s.rootDir(k, id))\n','	if s.bundles != nil {\n		return s.bundles.generations(k, id)\n	}\n	ents, err := os.ReadDir(s.rootDir(k, id))\n')
    if 'strings.HasSuffix(e.Name(), volLogExt)' in o:
        return o.replace('if strings.HasSuffix(e.Name(), volLogExt) {','if k == volumeKind && strings.HasSuffix(e.Name(), volLogExt) {').replace('volRootExt','k.ext')
    if 'return s.rootIDs(volumeKind)' in t:
        return t.replace('	ents, err := os.ReadDir(filepath.Join(s.root, k.dir))\n','	if s.bundles != nil {\n		return slices.Sorted(maps.Keys(s.bundles.roots[k])), nil\n	}\n	ents, err := os.ReadDir(filepath.Join(s.root, k.dir))\n')
    if 'r.seal(); r.ver > 1' in o: return t
    if 'blocks []chunkSum' in o or 'range p.blocks' in o or 'range ps[i].blocks' in o: return o
    if 'rows := []volRow(nil)' in o: return '	if geo == (volGeo{}) {\n		return ftParseEdges(b, ref.level)\n	}\n'+o
    if 'head.commit != [32]byte(hdr[40:72])' in o: return t
    raise SystemExit('unknown conflict:\n'+m[0][:1500])
s=re.sub(r'<<<<<<< [^\n]*\n(.*?)=======\n(.*?)>>>>>>> [^\n]*\n',pick,s,flags=re.S)
open('zeros3.go','w').write(s)
s=open('zeros3.go').read()
def rep(a,b,n=1):
    global s
    assert s.count(a)==n,(s.count(a),a[:90]); s=s.replace(a,b)
rep('''	r.seal()
	return s.publishRoot(volumeKind, ''','''	if r.seal(); r.ver > 1 {
		if err := cmp.Or(s.ensureFeature(volumeFeature), s.ensureFeature(volExtFeature)); err != nil {
			return err
		}
	}
	return s.publishRoot(volumeKind, ''')
rep('''head.Gen, head.commit[:4])
			} else {
				base = head
''','''head.Gen, head.commit[:4])
			} else if n, lerr := s.VolumeLog(r.Volume); lerr != nil || n.Records > 0 {
				err = cmp.Or(lerr, fmt.Errorf("%w: the store holds flushed edits after generation %d", errVolumeConflict, head.Gen))
			} else {
				base = head
''')
rep('''			p.blocks, p.lens = append(p.blocks, e.sum), append(p.lens, uint32(e.clen))
''','''			p.blocks = append(p.blocks, chunkSum{e.sum, int64(e.clen)})
''')
open('zeros3.go','w').write(s)
s=open('zeros3.go').read()
rep('''		if all {
			if err := s.volDropLogs(vol, 0); err != nil {''','''		if all && k == volumeKind { // a file tree has no flush logs
			if err := s.volDropLogs(vol, 0); err != nil {''')
open('zeros3.go','w').write(s)
