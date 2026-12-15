from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func repIRParseSkeleton(')
j=s.index('// Port source',i)
p=s[i:j]
old='func repIRParseSkeleton(b []byte, maxPlain int) (*repIRSkeleton, error) {'
assert p.count(old)==1
p=p.replace(old,'''type ma3682Summary struct{ stream,units,plain int }
var ma3682Mode int
func repIRParseSkeleton(b []byte,maxPlain int)(*repIRSkeleton,error){
	return ma3682ReadSkeleton(b,maxPlain,nil)
}
func ma3682ReadSkeleton(b []byte, maxPlain int, summary *ma3682Summary) (*repIRSkeleton, error) {''',1)
for x in ['s.Blocks = make([]repIRBlockMeta, 0, min(int(nb), 1024))','s.Blocks = append(s.Blocks, m)','s.Units = make([]repIRUnitIdx, 0, min(int(nu), 1024))','s.Units = append(s.Units, u)']:
	assert p.count(x)==1
	p=p.replace(x,'if summary==nil{'+x+'}',1)
x='''	return s, nil
}'''
assert p.count(x)==1
p=p.replace(x,'''	if summary!=nil {
		*summary=ma3682Summary{stream:s.StreamLen,units:int(nu),plain:sumPlain}
		return nil,nil
	}
	return s, nil
}''',1)
s=s[:i]+p+s[j:]
i=s.index('func zipParse(')
j=s.index('// zipWrite',i)
p=s[i:j]
x='''			sk, err := repIRParseSkeleton(s.skel, int(max(pl, 1)))
			if err != nil || int64(sk.StreamLen) != cl {
				return nil, bad("skeleton")
			}
			var sum int64
			for _, u := range sk.Units {
				sum += int64(u.PlainLen)
			}
			nu, ok := uv()
			if !ok || nu != int64(len(sk.Units)) || sum > pl {
				return nil, bad("units")
			}'''
assert p.count(x)==1
p=p.replace(x,'''			var size,unitN int
			var plainSum int64
			if ma3682Mode&1!=0 {
				var ss ma3682Summary
				_,err:=ma3682ReadSkeleton(s.skel,int(max(pl,1)),&ss)
				if err!=nil{return nil,bad("skeleton")}
				size,unitN,plainSum=ss.stream,ss.units,int64(ss.plain)
			}else{
				sk,err:=repIRParseSkeleton(s.skel,int(max(pl,1)))
				if err!=nil{return nil,bad("skeleton")}
				size,unitN=sk.StreamLen,len(sk.Units)
				for _,u:=range sk.Units{plainSum+=int64(u.PlainLen)}
			}
			if int64(size)!=cl{return nil,bad("skeleton")}
			nu,ok:=uv()
			if !ok || nu!=int64(unitN) || plainSum>pl {return nil,bad("units")}
			if ma3682Mode&2!=0 && nu>=16 {s.units=make([][]byte,0,nu)}''')
b.write_text(s[:i]+p+s[j:])
