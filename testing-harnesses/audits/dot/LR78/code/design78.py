from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
lane=sys.argv[3]
tiny='tiny' in lane
gate=next((n for n in (1,2,3) if str(n) in lane),0)
if tiny:
 a=s.index('\tslices.Sort(s.key)',s.index('func pdHuffLens'))
 s=s[:a]+'''	if n == 2 {
		lens[s.key[0]&0xffff], lens[s.key[1]&0xffff] = 1, 1
		return
	}
	if n==3 && limit>=2 {
		high:=max(s.key[0],s.key[1],s.key[2])
		for _,k:=range s.key{lens[k&0xffff]=2}
		lens[high&0xffff]=1
		return
	}
	if n==4 && limit>=3 {
		slices.Sort(s.key)
		a,b,c,d:=s.key[0],s.key[1],s.key[2],s.key[3]
		if d>>16 <= (a>>16)+(b>>16) {
			for _,k:=range s.key{lens[k&0xffff]=2}
		}else{
			lens[a&0xffff],lens[b&0xffff],lens[c&0xffff],lens[d&0xffff]=3,3,2,1
		}
		return
	}
'''+s[a:]
if gate:
 helper='''// RFC 1951 dynamic header has at least 3 + 14 + 3*4 structural bits.
func lr78Bound(freq []int32, minLen int) (weighted,nz,extent int) {
	extent=minLen
	total,hi,second,third:=0,0,0,0
	for i,f:=range freq {
		if f<=0 {continue}
		nz++; total+=int(f);extent=max(extent,i+1)
		if int(f)>hi {hi,second,third=int(f),hi,second
		}else if int(f)>second{second,third=int(f),second
		}else if int(f)>third{third=int(f)}
	}
	weighted=total
	// With at least 3 leaves, two 1-bit words would exhaust the tree;
	// with at least 5 leaves, four words of <=2 bits are impossible.
	if nz>=3{weighted+=total-hi}
	if nz>=5{weighted+=total-hi-second-third}
	nz=max(nz,2) // stock's mandatory pair for empty/singleton alphabets
	return
}

'''
 if gate==1:
  helper=''
 a=s.index('func (e *pdEncoder) write(')
 s=s[:a]+helper+'''var lr78GateLimit = 128
var lr78Measure = os.Getenv("LR78_MEASURE")=="1"
var lr78Choices,lr78Skipped atomic.Int64

'''+s[a:]
 a=s.index('\t// Dynamic.',s.index('func (e *pdEncoder) write'))
 b=s.index('\tbest := min(fixed, dyn)',a)
 body=s[a:b]
 body=body.replace('hlit := 286','hlit = 286').replace('hdist := 30','hdist = 30').replace('hclen := 19','hclen = 19').replace('\tvar rle [286 + 30]uint16 // symbol | extra<<8\n\trs := rle[:0]','').replace('dyn := 3 +','dyn = 3 +')
 choose='''	var hlit,hdist,hclen int
	var rle [286+30]uint16
	rs:=rle[:0]
	dyn:=fixed // fixed wins on every tie
	skip:=false
	if len(rec)<=lr78GateLimit {
		lower:=29+extra
'''
 if gate==1:
  choose+='''		lower+=len(e.toks)+1
		for _,f:=range e.df{lower+=int(f)}
'''
 else:
  choose+='''		lb,ln,lx:=lr78Bound(e.lf[:],257)
		db,dn,dx:=lr78Bound(e.df[:],2)
		lower+=lb+db
'''
  if gate==3:
   choose+='''		// Nonzero runs cost at least a half bit per length. Zero runs cost
		// at least 8/138 bits per length. Round each independent floor up.
		z:=lx+dx-ln-dn
		lower+=(ln+dn+1)/2+(8*z+137)/138
'''
  else:
   choose+='''		_,_,_,_=ln,lx,dn,dx
'''
 choose+='''		skip=lower>=fixed
	}
	if lr78Measure { lr78Choices.Add(1);if skip{lr78Skipped.Add(1)} }
	if !skip {
'''
 s=s[:a]+choose+body+'\t}\n'+s[b:]
else:
 a=s.index('func (e *pdEncoder) write(')
 s=s[:a]+'''var lr78Choices,lr78Skipped atomic.Int64

'''+s[a:]
Path(sys.argv[2]).write_text(s)
