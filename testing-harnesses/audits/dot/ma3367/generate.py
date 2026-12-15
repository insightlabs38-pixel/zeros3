"""Lab: can a checked age proof avoid constructing fully protected histories?"""
from pathlib import Path
import re,subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/"ma3362/generate.py"),str(a),str(b)],check=True)
s=b.read_text()
q='opt.Key,opt.KeepLast,func(key []byte,rows []*historyVersionEntry,count int){'
assert s.count(q)==1
s=s.replace(q,'opt.Key,opt.KeepLast,cutoff,func(key []byte,rows []*historyVersionEntry,count int){')
q='only string,keep *int,add func([]byte,[]*historyVersionEntry,int))error{'
assert s.count(q)==1
s=s.replace(q,'only string,keep *int,cutoff *time.Time,add func([]byte,[]*historyVersionEntry,int))error{')
i=s.index('func (s *Store) walkHistoryPruneRows(')
j=s.index('\n// buildPruneFrames',i)
v=s[i:j]
q='        l,err:=v.value()'
assert v.count(q)==1
v=v.replace(q,'''        if ma3367Age.Load()&&v.from<0&&cutoff!=nil{
            n,tmp,ok:=ma3367ProtectedAge(v.payload,v.base.t.g.strs,*cutoff,scratch)
            scratch=tmp
            if ok{add(key,nil,n);continue}
        }
'''+q)
s=s[:i]+v+s[j:]
i=s.index('func historyRoots(')
j=s.index('\n// ---- page cache ----',i)
v=s[i:j]
q='func historyRoots(payload []byte, scratch []byte, strs []string, fn func(uuid []byte, sha [32]byte)) ([]byte, error) {'
assert v.count(q)==1
v=v.replace(q,'func ma3367ProtectedAge(payload []byte,strs []string,cutoff time.Time,scratch []byte)(int,[]byte,bool){')
v=re.sub(r'return scratch, (?:errNSCorrupt|r.err)',r'return 0, scratch, false',v)
q="""		if flags&nsFlagUTC != 0 {
			r.uv() // seconds, zigzag varint
			r.uv()
		} else if when := r.lenBytes(); r.err == nil {
			var t time.Time
			if t.UnmarshalBinary(when) != nil {
				r.fail()
			}
		}"""
assert v.count(q)==1
v=v.replace(q,"""		var t time.Time
		if flags&nsFlagUTC != 0 {
			sec, w := binary.Varint(r.b)
			if w < 1 {return 0,scratch,false}
			r.b=r.b[w:]
			t=time.Unix(sec,int64(r.uv())).UTC()
		} else if when := r.lenBytes(); r.err == nil {
			if t.UnmarshalBinary(when) != nil {
				r.fail()
			}
		}
		if r.err!=nil||t.Before(cutoff){
			return 0,scratch,false // the real decoder owns any selected rows and every error
		}""")
assert v.count('		fn(scratch, sha)')==1
v=v.replace('		fn(scratch, sha)\n','').replace('	return scratch, nil','	return int(n), scratch, true')
b.write_text(s+'\nvar ma3367Age atomic.Bool\n'+v)
