from pathlib import Path
import subprocess,tempfile
d=Path(__file__).parent;p=Path('/tmp/zs-base219/zeros3.go');a=p.read_text();s=a
def r(x,y):
 global s
 assert s.count(x)==1,(s.count(x),x[:100]);s=s.replace(x,y,1)
r('page  int    // of a generation that was read: its page', 'page, line uint32 // exact occurrence in a verified page (line starts at 1)')
r('''	for _, r := range l {
		r.page = i
	}
	return l, err''','''	for j, r := range l {
		r.page, r.line = uint32(i), uint32(j+1)
	}
	return l, err''')
r('g.spans[cpSpanKey{r.page, p.item}]','g.spans[cpSpanKey{int(r.page), p.item}]')
r('g.spansOf(l[0].page, l)','g.spansOf(int(l[0].page), l)')
r('g.dropSpans(l[0].page)','g.dropSpans(int(l[0].page))')
start=s.index('\tfor i := range g.head.Pages {',s.index('x := &CorpusSampleProof{'));end=s.index('\n\tif w != nil {',start)
s=s[:start]+'''	// page() already checked the selected record's exact occurrence.
	// Do not rediscover it by an identity shared by repeated samples.
	x.Page, x.Line = int(hit.page), int(hit.line)
	if proof {
		p := &g.head.Pages[x.Page]
		b, err := treeReadAll(g.rd, p.path(), 1<<30)
		if err != nil { return nil, err }
		if sha256.Sum256(b) != mustDecodeCorpusPageSHA2086(p.SHA256) {
			return nil, fmt.Errorf("%w: page %s has other bytes", errCorpus, p.SHA256)
		}
		x.HeadText, x.PageText = string(g.raw), string(b)
	}'''+s[end:]
# Compare hexadecimal digest like incumbent, rather than introduce a panic-capable helper.
s=s.replace('if sha256.Sum256(b) != mustDecodeCorpusPageSHA2086(p.SHA256) {','if sum := sha256.Sum256(b); hex.EncodeToString(sum[:]) != p.SHA256 {')
with tempfile.TemporaryDirectory() as td:
 q=Path(td)/'zeros3.go';q.write_text(s);subprocess.run(['gofmt','-w',str(q)],check=True)
 a=subprocess.run(['diff','-u','--label','a/zeros3.go','--label','b/zeros3.go',str(p),str(q)],capture_output=True)
 assert a.returncode==1;(d/'native.patch').write_bytes(a.stdout)
