from pathlib import Path
import sys,re
s=Path(sys.argv[1]).read_text()
a,b=s.index('type authReachCtx struct {'),s.index('// verifyBodiesDeep')
w=s[a:b]
def r(x,y):
 global w
 assert w.count(x)==1,x
 w=w.replace(x,y,1)
for f in ('visited','live','depth'):
 w,n=re.subn(r'(?m)^\t'+f+r'\s+map\[\[32\]byte\](?:bool|int)\n','',w)
 assert n==1,f
r('// load returns a record once per scan; a record is immutable while the scan holds the store.', '// load caches the pending record; completed nodes use their checked size and depth instead.')
r('type authReachCtx struct {','type authReachDone struct { size int64; depth uint8 }\n\ntype authReachCtx struct {\n\tdone map[[32]byte]authReachDone')
r('visited: map[[32]byte]bool{}, faulty: map[[32]byte]bool{}, live: map[[32]byte]bool{}, depth: map[[32]byte]int{}','faulty: map[[32]byte]bool{}, done: map[[32]byte]authReachDone{}')
r('if a.visited[sha] {\n\t\treturn a.depth[sha], nil','if done,ok:=a.done[sha];ok {\n\t\treturn int(done.depth), nil')
r('if brec, _ := a.load(b.SHA); brec != nil && brec.Size != b.Size {','if done,ok:=a.done[b.SHA];!ok || done.size != b.Size {')
r('\ta.visited[sha] = true\n\ta.live[sha] = true\n\ta.depth[sha] = int(rec.Depth)','\ta.done[sha]=authReachDone{size:rec.Size,depth:rec.Depth}')
r('\ta.recs[sha] = &authRecord{SHA: rec.SHA, Size: rec.Size, Depth: rec.Depth, Form: rec.Form} // later lookups need only the summary','\tdelete(a.recs,sha) // only in-progress and faulted nodes retain full records')
r('''	rec, err := a.load(sha)
	if err == nil && rec == nil {
		return false // retired since the listing
	}
	if err == nil && rec.Size != man.TotalLength {
		err = fmt.Errorf("%w: record is %d bytes, manifest says %d", errAuthMismatch, rec.Size, man.TotalLength)
	}''','''	var size int64
	if done,ok:=a.done[sha];ok {
		size=done.size
	} else {
		rec,e:=a.load(sha)
		err=e
		if err==nil && rec==nil {return false} // retired since the listing
		if rec!=nil {size=rec.Size}
	}
	if err==nil && size!=man.TotalLength {
		err=fmt.Errorf("%w: record is %d bytes, manifest says %d", errAuthMismatch,size,man.TotalLength)
	}''')
r('\tfor _, f := range files {\n\t\tswitch {\n\t\tcase a.live[f]:','\tfor _, f := range files {\n\t\t_,live:=a.done[f]\n\t\tswitch {\n\t\tcase live:')
Path(sys.argv[2]).write_text(s[:a]+w+s[b:])
