from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func unmarshalAuthRecord(')
b=s.index('// ---- store-level state',a)
x=s[a:b]
# Keep the scope to the supplied decoder rather than making an adjacent helper copy.
end=x.index('\n}',x.index('return r, nil'))+2
x=x[:end]+'\n\n'
x=x.replace('func unmarshalAuthRecord(b []byte)', 'func ma2898Unmarshal(b []byte,arm int)',1)
x=x.replace('r := &authRecord{Form: body[5], Depth: body[6]}','r := authRecord{Form: body[5], Depth: body[6]}',1)
k='\tvar psum int64'
assert x.count(k)==1
x=x.replace(k,'''	var one authPiece
	inline := arm&1!=0&&np==1&&r.Form==authFormPin
	if arm&2!=0&&np>=8&&np<=4096 {r.Pieces=make([]authPiece,0,int(np))}
'''+k,1)
k='\t\tr.Pieces = append(r.Pieces, p)'
assert x.count(k)==1
x=x.replace(k,'\t\tif inline{one=p}else{r.Pieces=append(r.Pieces,p)}',1)
k='\treturn r, nil'
assert x.count(k)==1
x=x.replace(k,'''	if inline{
		dst:=new(struct{r authRecord; one [1]authPiece})
		dst.r=r;dst.one[0]=one;dst.r.Pieces=dst.one[:]
		return &dst.r,nil
	}
	dst:=new(authRecord)
	*dst=r
	return dst,nil''',1)
Path(sys.argv[2]).write_text(s[:b]+x+s[b:])
