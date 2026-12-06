from pathlib import Path
import sys
p=Path(sys.argv[1]);mode=sys.argv[2];s=p.read_text()
if mode in ('keys','both'):
 a=s.index('\tfor k := range c.params {',s.index('func (s *Store) newPlanCache'));b=s.index('\treturn c\n}',a)
 old=s[a:b]
 assert 'fmt.Sprintf("exe %x", exe)' in old
 s=s[:a]+'''	// Kind is still bound by key; many kinds share the same parameter
	// identity. Hash each distinct identity once.
	param := func(ident string) [32]byte {
		h:=sha256.New()
		fmt.Fprintf(h, "%s\\x00%s\\x00%s\\x00%s\\x00%s\\x00",rgPlanCacheVersion,ident,build,js,sw)
		var out [32]byte
		copy(out[:],h.Sum(nil))
		return out
	}
	fallback:=param(fmt.Sprintf("exe %x",exe))
	for k:=range c.params {c.params[k]=fallback}
	if trusted&&!exeIdent {
		seen:=make(map[string][32]byte,len(rgProducerSums))
		for k,sum:=range rgProducerSums{
			if sum=="" {continue}
			v,ok:=seen[sum]
			if !ok {v=param("producer "+sum);seen[sum]=v}
			c.params[k]=v
		}
	}
'''+s[b:]
if mode in ('codec','both'):
 a=s.index('// get returns an entry\'s payload')
 s=s[:a]+'''var rgPlanCacheInflate = sync.Pool{New:func()any{return flate.NewReader(bytes.NewReader(nil))}}
var rgPlanCacheDeflate = sync.Pool{New:func()any{
	w,_:=flate.NewWriter(io.Discard,flate.BestSpeed)
	return w
}}

func rgPlanCacheInflateBytes(src []byte)([]byte,error) {
	r:=rgPlanCacheInflate.Get().(io.ReadCloser)
	reset:=r.(flate.Resetter)
	err:=reset.Reset(bytes.NewReader(src),nil)
	var out []byte
	if err==nil {out,err=io.ReadAll(io.LimitReader(r,rgPlanCacheEntry+1))}
	r.Close()
	reset.Reset(bytes.NewReader(nil),nil)
	rgPlanCacheInflate.Put(r)
	return out,err
}

'''+s[a:]
 old='payload, err = io.ReadAll(io.LimitReader(flate.NewReader(bytes.NewReader(payload)), rgPlanCacheEntry+1))'
 assert old in s;s=s.replace(old,'payload, err = rgPlanCacheInflateBytes(payload)',1)
 a=s.index('func (c *rgPlanCache) put(');b=s.index('// touch marks',a)
 f=s[a:b].replace('''	zw, _ := flate.NewWriter(&z, flate.BestSpeed)
	zw.Write(raw)
	zw.Close()''','''	zw:=rgPlanCacheDeflate.Get().(*flate.Writer)
	zw.Reset(&z)
	zw.Write(raw)
	zw.Close()
	zw.Reset(io.Discard)
	rgPlanCacheDeflate.Put(zw)''',1)
 assert f!=s[a:b];s=s[:a]+f+s[b:]
p.write_text(s)
