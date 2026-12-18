from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
i=s.index('func (s *Store) statsHistoryTotals(')
j=s.index('// computeStats',i)
t=s[i:j]
a='''		list, err := v.value()
		if err != nil {
			return 0, 0, s.nsFailed(err)
		}
		if sel.bucket != "" {
			bucket, key, _ := strings.Cut(string(v.key), "\\x00")
			if !sel.matches(bucket, key) {
				continue
			}
		}'''
b='''		inScope := true
		if sel.bucket != "" {
			bucket, key, _ := strings.Cut(string(v.key), "\\x00")
			inScope = sel.matches(bucket, key)
		}
		if v.from < 0 {
			count, size, ok := statsEncodedHistoryTotals(v.payload, v.base.t.g.strs)
			if ok {
				if inScope {n+=count; b+=size}
				continue
			}
		}
		// Fall back to the unchanged decoder for exact error identity.
		list, err := v.value()
		if err != nil {
			return 0, 0, s.nsFailed(err)
		}
		if !inScope {continue}'''
assert t.count(a)==1
helper='''
// statsEncodedHistoryTotals only prices persisted row metadata. It checks
// the same framing and lengths as decodeHistory without building entries.
func statsEncodedHistoryTotals(payload []byte, strs []string) (int64,int64,bool) {
	r:=nsReader{b:payload,strs:strs}
	n:=r.uv()
	if r.err!=nil||n==0||n>uint64(len(payload)){return 0,0,false}
	var total int64
	for range n {
		fl:=r.take(1)
		if r.err!=nil{return 0,0,false}
		flags:=fl[0]
		r.uv()
		if flags&nsFlagUTC!=0 {
			r.uv()
			r.uv()
		} else {
			var stamp time.Time
			if stamp.UnmarshalBinary(r.lenBytes())!=nil{return 0,0,false}
		}
		r.skipRef()
		r.skipRef()
		r.take(sha256.Size)
		size:=int64(r.uv())
		if size<0{return 0,0,false}
		total+=size
		if flags&nsFlagUUID!=0 {r.take(16)} else {r.lenBytes()}
		if flags&nsFlagETag!=0 {r.take(16)} else {r.lenBytes()}
		if flags&nsFlagVersionID!=0 {
			if flags&nsFlagIDUUID!=0 {r.take(16)} else {r.lenBytes()}
		}
		if r.err!=nil{return 0,0,false}
	}
	return int64(n),total,len(r.b)==0
}

'''
p.write_text(s[:i]+t.replace(a,b)+helper+s[j:])
