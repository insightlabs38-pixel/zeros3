from pathlib import Path
import sys
q=Path(sys.argv[1])
s=(q/'zeros3.go').read_text()
a=s.index('func (d *authDeltaBody) loadFrame')
b=s.index('func (d *authDeltaBody) keepFrame',a)
x=s[a:b].replace('\tf := d.hdr.frames[i]', '\tdefer lr66ExtraDecode(0)()\n\tf := d.hdr.frames[i]',1)
s=s[:a]+x+s[b:]
p='j.ops, j.err = xdDecodeFrameWith(&d.hdr, j.i, j.buf, nil)'
assert s.count(p)==1
s=s.replace(p,'done := lr66ExtraDecode(1)\n\t\t\t'+p+'\n\t\t\tdone()')
a=s.index('func (d *authDeltaBody) ReadAt'); b=s.index('// ---- windowed delta',a)
x=s[a:b].replace('k, err := d.execShared(pr, q, off)','if lr66BasisOn { lr66NoteRoute(1,fi,off,len(q)) }\n\t\t\t\tk, err := d.execShared(pr, q, off)').replace('ops, err := d.loadFrame(fi)','if lr66BasisOn { lr66NoteRoute(0,fi,off,len(q)) }\n\t\tops, err := d.loadFrame(fi)')
assert x.count('lr66NoteRoute')==2
s=s[:a]+x+s[b:]
(q/'zeros3.go').write_text(s)
p=q/'instrument66_test.go'
x=p.read_text()
x+='''
var lr66Extra [2]struct{n,ns atomic.Int64}

func lr66ExtraDecode(lane int) func() {
	now := time.Now()
	return func() { lr66Extra[lane].n.Add(1); lr66Extra[lane].ns.Add(time.Since(now).Nanoseconds()) }
}

var lr66Route struct{
	mu sync.Mutex
	cold, compiled int
	h uint64
}
func lr66NoteRoute(isCompiled,fi int, off int64,n int) {
	lr66Route.mu.Lock()
	const prime uint64=1099511628211
	if isCompiled==1{lr66Route.compiled++}else{lr66Route.cold++}
	lr66Route.h=(lr66Route.h^uint64(isCompiled))*prime
	lr66Route.h=(lr66Route.h^uint64(fi))*prime
	lr66Route.h=(lr66Route.h^uint64(off))*prime
	lr66Route.h=(lr66Route.h^uint64(n))*prime
	lr66Route.mu.Unlock()
}
func lr66TakeRoute()(a,b int,h uint64){
	lr66Route.mu.Lock()
	a,b,h=lr66Route.cold,lr66Route.compiled,lr66Route.h
	lr66Route.cold,lr66Route.compiled,lr66Route.h=0,0,0
	lr66Route.mu.Unlock()
	return
}
'''
p.write_text(x)
p=q/'service66_test.go'
s=p.read_text()
needle='t.Logf("basis66\\t%d\\t%s\\t%d\\t%d\\t%d\\t%d\\t%016x", j, items[p.ix].Name, lo, hi, n, total, hash)'
assert needle in s
s=s.replace(needle,'''ca,cp,route:=lr66TakeRoute()
		'''+needle+'''
			t.Logf("route66\\t%d\\t%d\\t%d\\t%016x",j,ca,cp,route)''')
k='key = append(key, hex.EncodeToString(h.Sum(nil)))'
assert k in s
s=s.replace(k,'''for _,v:=range []int64{lr66Extra[0].n.Load(),lr66Extra[0].ns.Load(),lr66Extra[1].n.Load(),lr66Extra[1].ns.Load(),st.Waits}{key=append(key,strconv.FormatInt(v,10))}
	'''+k)
p.write_text(s)
