from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text()
i=s.index('func (srv *Server) handleListObjectsV2(')
j=s.index('// =============================================================================',i)
f=s[i:j]
x='\tb := append(make([]byte, 0, size), xml.Header+"<ListBucketResult>"...)'
assert f.count(x)==1
f=f.replace(x,'''	if urlKeys && ma4336Mode.Load()&5!=0 && len(page.contents)>=16 && size>32<<10 {
		n:=len(page.contents)
		var added, sampleBytes int
		for k:=range 8 {
			key:=page.contents[k*(n-1)/7].key
			sampleBytes+=len(key)
			for m:=0;m<len(key);m++{if !isUnreservedByte(key[m]){added+=2}}
			added-=len(key)/8
		}
		// If the sampled escaped overhead is substantial, reserve the
		// excess proportionally to total raw key bytes; cap extra capacity.
		if added>sampleBytes/8 && sampleBytes!=0 {
			total:=0
			for _,obj:=range page.contents {total+=len(obj.key)}
			if ma4336Mode.Load()&4==0 {
				size+=min(2*total,int(int64(added)*int64(total)/int64(sampleBytes)))
			} else {
				// Treat a sample as a gate, never as an allocation value.
				actual:=0
				for _,obj:=range page.contents {
					for i:=0;i<len(obj.key);i++{if !isUnreservedByte(obj.key[i]){actual+=2}}
					actual-=len(obj.key)/8
				}
				size+=max(0,actual)
			}
		}
	}
'''+x)
x="\tfor _, obj := range page.contents {\n\t\tcreatedAt,"
assert f.count(x)==1
f=f.replace(x, """	reserveLeft:=urlKeys && ma4336Mode.Load()&8!=0 && size>32<<10
	for i, obj := range page.contents {
		if reserveLeft && len(obj.key)>=64 && cap(b)-len(b)<176+3*len(obj.key)+len(obj.entry.etag) {
			reserveLeft=false
			want:=len(b)+len("</ListBucketResult>")
			for k:=i;k<len(page.contents);k++{
				row:=page.contents[k]
				want+=176+len(row.key)+len(row.entry.etag)
				for l:=0;l<len(row.key);l++{if !isUnreservedByte(row.key[l]){want+=2}}
			}
			for _,p:=range page.commonPrefixes{
				want+=48+len(p)
				for l:=0;l<len(p);l++{if !isUnreservedByte(p[l]){want+=2}}
			}
			if want>cap(b){
				n:=make([]byte,len(b),want)
				copy(n,b);b=n
			}
		}
		createdAt,""")
x='\tb = sigv4AppendEncoded(b, key)'
assert f.count(x)==1
f=f.replace(x,'''	if ma4336Mode.Load()&2!=0 && len(key)>=64 {
		b = ma4336AppendRuns(b,key)
	} else {
		b = sigv4AppendEncoded(b, key)
	}''')
f+='''func ma4336AppendRuns(b []byte,key string)[]byte {
	last:=0
	for i:=0; i<len(key);i++ {
		c:=key[i]
		if !isUnreservedByte(c) {
			if i>last {b=append(b,key[last:i]...)}
			b=append(b,'%',upperHexDigits[c>>4],upperHexDigits[c&15])
			last=i+1
		}
	}
	return append(b,key[last:]...)
}

'''
q.write_text(s[:i]+f+s[j:])
