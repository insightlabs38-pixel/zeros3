from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go'
s=p.read_text()
x='''func (st *packState) dictFor(i int32) packDictFunc {
	return func(sha [32]byte) (packDictValue, error) {'''
assert s.count(x)==1
s=s.replace(x,x+'''
		if ma1593Trace {ma1593Resolves.Add(1)}''')
a=s.index('func (r *packRunReader) read(')
b=s.index('// nativeColdRecords makes',a)
t=s[a:b]
t='''var ma1593Local, ma1593Trace bool
var ma1593Resolves atomic.Int64
'''+t
x='''	arena := r.arena[:inflate]
	for k, l := range locs {'''
assert t.count(x)==1
t=t.replace(x,'''	arena := r.arena[:inflate]
	var memo packDictFunc
	if ma1593Local {
		load:=r.st.dictFor(first.pack)
		var lastSHA [32]byte
		var lastValue packDictValue
		var have bool
		memo=func(sha [32]byte)(packDictValue,error){
			if have && sha==lastSHA{return lastValue,nil}
			v,err:=load(sha)
			if err==nil{lastSHA,lastValue,have=sha,v,true}
			return v,err
		}
	}
	for k, l := range locs {''')
x='''		data, err := decodePackPayloadD(l.codec, buf[rec+int(rh):end], l.logical, sums[k], dst, r.st.dictFor(l.pack), false)'''
assert t.count(x)==1
t=t.replace(x,'''		dict:=memo
		if dict==nil{dict=r.st.dictFor(l.pack)}
		data, err := decodePackPayloadD(l.codec, buf[rec+int(rh):end], l.logical, sums[k], dst, dict, false)''')
p.write_text(s[:a]+t+s[b:])
