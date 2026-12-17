from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text()
a=s.index("func historyRoots(");b=s.index("\n}\n",a)+3
r=s[a:b]
r=r.replace("func historyRoots(payload []byte, scratch []byte, strs []string, fn func(uuid []byte, sha [32]byte)) ([]byte, error)",
            "func historyRootsOrTotalsMA4936(payload []byte, scratch []byte, strs []string, fn func(uuid []byte, sha [32]byte), project bool) ([]byte, int64, int64, error)")
r=r.replace("return scratch, errNSCorrupt", "return scratch,0,0,errNSCorrupt").replace("return scratch, r.err","return scratch,0,0,r.err")
r=r.replace("	for range n {","\tvar total int64\n\tfor range n {",1)
old="""		copy(sha[:], r.take(sha256.Size))
		if int64(r.uv()) < 0 {
			r.fail()
		}
		scratch = r.identityUUID(flags, scratch[:0])"""
new="""		blob:=r.take(sha256.Size)
		if fn != nil {copy(sha[:], blob)}
		size:=int64(r.uv())
		if size<0{r.fail()}
		if project && fn==nil {
			if flags&nsFlagUUID!=0{r.take(16)}else{r.lenBytes()}
			if flags&nsFlagETag!=0{r.take(16)}else{r.lenBytes()}
		} else {scratch=r.identityUUID(flags,scratch[:0])}
		total+=size"""
assert r.count(old)==1
r=r.replace(old,new).replace("		fn(scratch, sha)","		if fn!=nil{fn(scratch,sha)}").replace("return scratch, nil","return scratch,int64(n),total,nil")
assert "return scratch,int64(n),total,nil" in r
a=s.index("func (s *Store) statsHistoryTotalsMA4912")
pre=s[:a];sub=s[a:]
needle='''        list,err:=v.value()
        if err!=nil{return 0,0,s.nsFailed(err)}
        bucket,key,_:=bytes.Cut(v.key, []byte{0})'''
new='''        bucket,key,_:=bytes.Cut(v.key, []byte{0})
        if v.from<0 && statsViewMA4912.Load()&12!=0 {
            _,n1,b1,err:=historyRootsOrTotalsMA4936(v.payload, scratch[:0], v.base.t.g.strs,nil,statsViewMA4912.Load()&8!=0)
            if err==nil{
                if sel.matches(string(bucket),string(key)){n+=n1;b+=b1}
                continue
            }
            // Failure follows the established typed decoder's exact first
            // error, including inline time errors, not the root abstraction.
        }
        list,err:=v.value()
        if err!=nil{return 0,0,s.nsFailed(err)}'''
assert sub.count(needle)==1
sub=sub.replace(needle,new).replace('    defer release()','    defer release()\n    var scratch [64]byte',1)
q.write_text(pre+sub+"\n"+r)
