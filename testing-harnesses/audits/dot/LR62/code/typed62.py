from pathlib import Path
import sys
src,dst=sys.argv[1:];s=Path(src).read_text()
needle='\n\tlr62TaggedFast\n)'
assert s.count(needle)==1;s=s.replace(needle,'\n\tlr62TaggedFast\n\tlr62TypedFast\n)')
a=s.index('func (s *repIXRefSpool) lr62Append('); z=s.index('\nfunc (s *repIXRefSpool) lr62Payload',a)
f=s[a:z]
old='''	} else {
		h = binary.AppendUvarint(append(h, 0x80, stream, class), uint64(len(b)))
	}'''
assert f.count(old)==1
f=f.replace(old,'''	} else if s.lr62Codec==lr62TypedFast && stream<8 && class<16 && len(b)<256 && (stream!=7 || class!=15) {
		h=append(h,0x80|stream<<4|class,byte(len(b)))
	} else {
		marker:=byte(0x80)
		if s.lr62Codec==lr62TypedFast {marker=0xff}
		h = binary.AppendUvarint(append(h, marker, stream, class), uint64(len(b)))
	}''')
f=f.replace('if s.lr62Codec == lr62TaggedFast {','if s.lr62Codec == lr62TaggedFast || s.lr62Codec==lr62TypedFast {')
s=s[:a]+f+s[z:]
a=s.index('func (s *repIXRefSpool) lr62Next()'); z=s.index('\nfunc lr62Expected(',a)
s=s[:a]+'''func (s *repIXRefSpool) lr62Next() (repIXSpoolRef, error) {
	if s.lr62Codec==lr62TaggedFast || s.lr62Codec==lr62TypedFast {
		nPeek:=17
		if s.lr62Codec==lr62TypedFast {nPeek=258}
		if q:=min(nPeek,s.reader.Buffered());q>=2 {
			p,e:=s.reader.Peek(q)
			if e==nil&&p[0]<128 {
				nSkip,n:=0,0
				var stream,class byte
				if p[1]<128 {
					stream=p[1]>>4
					nSkip,n=2,int(p[1]&15)
				} else if s.lr62Codec==lr62TypedFast && p[1]!=0xff && q>=3 {
					stream,class=(p[1]>>4)&7,p[1]&15
					nSkip,n=3,int(p[2])
				}
				if nSkip!=0 && nSkip+n<=q {
					d:=int64(p[0])
					if d>math.MaxInt64-s.lr62Prev {return repIXSpoolRef{},repIXbad("reference position")}
					b:=s.lr62Payload(n);copy(b,p[nSkip:nSkip+n])
					if _,e:=s.reader.Discard(nSkip+n);e!=nil{return repIXSpoolRef{},e}
					s.lr62Prev+=d;s.readCount++
					return repIXSpoolRef{s.lr62Prev,stream,class,b},nil
				}
			}
		}
	}
	return s.lr62NextSlow()
}
'''+s[z:]
a=s.index('func (s *repIXRefSpool) lr62NextSlow(');z=s.index('\n// Port source:',a)
f=s[a:z]
old='''	} else {
		if head != 0x80 {
			return repIXSpoolRef{}, repIXbad("reference tag")
		}'''
assert f.count(old)==1
f=f.replace(old,'''	} else if s.lr62Codec==lr62TypedFast && head!=0xff {
		stream,class=(head>>4)&7,head&15
		k,e:=s.reader.ReadByte()
		if e!=nil{return repIXSpoolRef{},lr62Expected(e)}
		n=uint64(k)
	} else {
		marker:=byte(0x80);if s.lr62Codec==lr62TypedFast {marker=0xff}
		if head != marker {
			return repIXSpoolRef{}, repIXbad("reference tag")
		}''')
Path(dst).write_text(s[:a]+f+s[z:])
