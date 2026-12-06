from pathlib import Path
import sys
src,out=map(Path,sys.argv[1:]);s=src.read_text()
def span(src,a,b):
 i=src.index(a);return i,src.index(b,i)
def sub(src,a,b):
 assert src.count(a)==1,(a[:90],src.count(a))
 return src.replace(a,b)
sec,tail=span(s,'func repCLbuildSecsAt(', '// Port source: zeros3-z3/clrz3/helpers_at.go\nfunc repCLbodyPredAt')
pred,end=span(s,'func repCLbodyPredAt(', '// Port source: zeros3-z3/clrz3/ident.go\nconst (')
blob,be=span(s,'func (c *repCLCtx) entryIdentity(', '// Port source: zeros3-z3/clrz3/ident.go\n// id returns')
old=s[sec:tail]
ref=(s[sec:tail]+s[pred:end]+s[blob:be]).replace('repCLbuildSecsAt(', 'secs115Reference(',1).replace('repCLbodyPredAt(', 'pred115Reference(',1).replace('entryIdentity(', 'entry115Reference(',1)
(out/'tools'/'reference115_test.go').write_text('package main\n\nimport "sort"\n\n'+ref)
def reserve(x):
 x=sub(x,'''		var it []int64
		str := d''','''		var it []int64
		str := d
		if len(str) > 0 {
			it = make([]int64, 0, 1+bytes.Count(str[:len(str)-1], []byte{0}))
		}''')
 x=sub(x,'''		var it []int64
		for o := int64(0); o < f.GUID.Size;''','''		var it []int64
		if f.GUID.Size > 0 {
			it = make([]int64, 0, 1+(f.GUID.Size-1)/16)
		}
		for o := int64(0); o < f.GUID.Size;''')
 x=sub(x,'repCLsortInt64(it)','slices.Sort(it)')
 x=sub(x,'''		for _, x := range items {
			s.Items = append(s.Items, pm.payload(x))
		}''','''		if len(items) > 0 {
			s.Items = make([]int, len(items))
			for i, x := range items {
				s.Items[i] = pm.payload(x)
			}
		}''')
 return x
def direct(batched):
 x='''func repCLbuildSecsAt(f *repCLFile, d []byte, hv *repCLHeapView, bodies []repCLbodyGeom, pm repCLposMap, plen int) []repIXSec {
	type cand struct {
		off, end int64
		typ uint16
		n int
	}
	var cs []cand
	for t := 0; t < repCLNumTables; t++ {
		tb := &f.Tables[t]
		if tb.Rows > 0 {
			cs=append(cs,cand{tb.Off,tb.Off+int64(tb.Rows)*int64(tb.RowSize),uint16(0x100+t),int(tb.Rows)})
		}
	}
	if f.HasStr {
		n:=0
		if len(d)>0 { n=1+bytes.Count(d[:len(d)-1],[]byte{0}) }
		cs=append(cs,cand{f.Str.Off,f.Str.Off+f.Str.Size,0x200,n})
	}
	if f.HasBlob { cs=append(cs,cand{f.Blob.Off,f.Blob.Off+f.Blob.Size,0x201,len(hv.Blobs)}) }
	if f.HasUS { cs=append(cs,cand{f.US.Off,f.US.Off+f.US.Size,0x202,len(hv.USes)}) }
	if f.HasGUID {
		n:=0
		if f.GUID.Size>0 { n=int(1+(f.GUID.Size-1)/16) }
		cs=append(cs,cand{f.GUID.Off,f.GUID.Off+f.GUID.Size,0x203,n})
	}
	if len(bodies)>0 {
		n:=0
		lo,hi:=int64(1<<62),int64(0)
		for _,b:=range bodies {
			if b.Opaque && b.End==0{continue}
			n++;lo=min(lo,b.Off);hi=max(hi,b.End)
		}
		if n>0 {cs=append(cs,cand{lo,hi,0x204,n})}
	}
	// Preserve original insertion order and sort.Slice's equal-offset semantics.
	sort.Slice(cs,func(i,j int)bool{return cs[i].off<cs[j].off})
	var out []repIXSec
	cur:=int64(0)
	add:=func(s cand){
		pa,pb:=pm.payload(s.off),pm.payload(s.end)
		if pb<=pa{return}
		o:=repIXSec{Type:s.typ,Off:pa,End:pb}
		if s.n>0 {
			o.Items=make([]int,s.n)
			mapOne:=pm.payload
			switch {
			case s.typ<0x200:
				w:=int64(f.Tables[s.typ-0x100].RowSize)
				for j:=range o.Items{o.Items[j]=mapOne(s.off+int64(j)*w)}
			case s.typ==0x200:
				start:=0
				for j:=range o.Items {
					o.Items[j]=mapOne(s.off+int64(start))
					if j+1<len(o.Items){
						start+=1+bytes.IndexByte(d[start:],0)
					}
				}
			case s.typ==0x201:
				for j,e:=range hv.Blobs{o.Items[j]=mapOne(s.off+int64(e.Off))}
			case s.typ==0x202:
				for j,e:=range hv.USes{o.Items[j]=mapOne(s.off+int64(e.Off))}
			case s.typ==0x203:
				for j:=range o.Items{o.Items[j]=mapOne(s.off+int64(j)*16)}
			case s.typ==0x204:
				offs:=make([]int64,0,s.n)
				for _,b:=range bodies{if !b.Opaque||b.End!=0{offs=append(offs,b.Off)}}
				slices.Sort(offs)
				for j,v:=range offs{o.Items[j]=mapOne(v)}
			}
		}
		out=append(out,o)
	}
	for _,s:=range cs{
		if s.off<cur{continue}
		add(cand{off:cur,end:s.off})
		add(s)
		cur=s.end
	}
	add(cand{off:cur,end:f.Size})
	if len(out)>0&&out[len(out)-1].End!=plen{out[len(out)-1].End=plen}
	return out
}

'''
 if batched:
  x=sub(x,'\t\t\tmapOne:=pm.payload','''			mapOne:=pm.payload
			if sorted {
				m:=0
				var dropped,last int64
				mapOne=func(off int64)int{
					if off<last {m,dropped=0,0}
					last=off
					for m<len(pm.regs)&&pm.regs[m].End()<=off{dropped+=pm.regs[m].Len;m++}
					return int(off-dropped)
				}
			}''')
  x=sub(x,'\tvar out []repIXSec','''	sorted:=slices.IsSortedFunc(pm.regs,func(a,b repCLRegion)int{return cmp.Compare(a.End(),b.End())})
	var out []repIXSec''')
 return x
def replace_secs(src,mode):
 a,b=span(src,'func repCLbuildSecsAt(', '// Port source: zeros3-z3/clrz3/helpers_at.go\nfunc repCLbodyPredAt')
 return src[:a]+({'reserve':reserve(src[a:b]),'direct':direct(False),'batch':direct(True)}[mode])+src[b:]
def body(src):
 a,b=span(src,'func repCLbodyPredAt(', '// Port source: zeros3-z3/clrz3/ident.go\nconst (')
 return src[:a]+'''func repCLbodyPredAt(f *repCLFile, d *repCLclrSource, prevEnd int64) (uint32, error) {
	p:=prevEnd
	for k:=0;k<4 && p<d.size;{
		b:=d.span(p,1)
		if d.err!=nil{return 0,d.err}
		if b[0]!=0{break}
		// Only test bytes already fetched by the original one-byte request.
		p++;k++
		a:=p-d.lo
		limit:=min(int64(4-k), d.size-p, int64(len(d.buf))-a)
		if limit>0 && a>=0{
			v:=d.buf[a:a+limit]
			j:=0
			for j<len(v)&&v[j]==0{j++}
			p+=int64(j);k+=j
			if j<len(v){break}
		}
	}
	return repCLoffToRVA(f,p),nil
}

'''+src[b:]
def prefix(src):
 return sub(src,'func repCLlp(b []byte) []byte { return append(binary.AppendUvarint(nil, uint64(len(b))), b...) }','''func repCLlp(b []byte) []byte {
	var prefix [binary.MaxVarintLen64]byte
	p:=binary.AppendUvarint(prefix[:0],uint64(len(b)))
	out:=make([]byte,len(p)+len(b))
	copy(out,p)
	copy(out[len(p):],b)
	return out
}''')
def identity(src,mode):
 a,b=span(src,'func (c *repCLCtx) entryIdentity(', '// Port source: zeros3-z3/clrz3/ident.go\n// id returns')
 x=src[a:b]
 if mode=='stream':
  x=sub(x,'\tvar n []byte','\th:=sha256.New()\n\th.Write([]byte{repCLtagSig,m})')
  x=sub(x,'n = append(n, b[p:s.Off]...)','h.Write(b[p:s.Off])')
  x=sub(x,'n = append(n, id[:]...)','h.Write(id[:])')
  x=sub(x,'\tn = append(n, b[p:]...)\n\tc.blobID[i] = repIXHash(repCLtagSig, []byte{m}, n)','\th.Write(b[p:])\n\th.Sum(c.blobID[i][:0])')
 if mode=='cap':
  x=sub(x,'\tvar n []byte','''	size:=len(b)
	for _,s:=range sl{size+=len(repIXIdentity{})-s.Width}
	n:=make([]byte,0,size)''')
 if mode=='scratch':
  x=sub(x,'sl, ok := repCLParseSig(m, b, false)','var small [24]repCLSigSlot\n\tsl, _, ok := repCLparseSigInto(m, b, false, false, small[:0])')
 return src[:a]+x+src[b:]
all={'base':s,'reserve':replace_secs(s,'reserve'),'direct':replace_secs(s,'direct'),'batch':replace_secs(s,'batch'),
'body':body(s),'prefix':prefix(s),'icap':identity(s,'cap'),'istream':identity(s,'stream'),'iscratch':identity(s,'scratch'),
'candidate':identity(prefix(body(replace_secs(s,'direct'))),'stream')}
for name,x in all.items():
 d=out/name;d.mkdir(exist_ok=True);(d/'zeros3.go').write_text(x)
