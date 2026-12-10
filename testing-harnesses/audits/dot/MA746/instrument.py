from pathlib import Path
s=Path("ma744/source/zeros3.go").read_text().replace("ma744","ma746")
def transplant(src,patch,start,stop):
 i=src.index(start);j=src.index(stop,i+len(start))
 a=patch.index(start);b=patch.index(stop,a+len(start))
 return src[:i]+patch[a:b]+src[j:]
s=transplant(s,Path("ma743/source/zeros3.go").read_text(),"func (g *nsGen) decodeHistory(","// skipRef")
s=transplant(s,Path("ma733/source/zeros3.go").read_text(),"func (s *Store) collectHistory(","// nsFailed records")
a=s.index("func historyRoots(");b=s.index("// ---- page cache",a)
old=s[a:b]
br=old.index("{}") if False else old.index(" {\n")
header=old[:br]
field=old.replace(header,"func ma746RootFields(payload []byte,scratch []byte,strs []string,fn func(uuid []byte,sha [32]byte,version []byte,form byte))([]byte,error)",1)
start='\t\tif flags&nsFlagVersionID != 0 {'
pin="\t\tif r.err != nil {\n\t\t\treturn scratch, r.err\n\t\t}\n\t\tfn(scratch, sha)"
x=field.index(start); y=field.index(pin,x)
field=field[:x]+'''		var version []byte
		form:=byte(0)
		if flags&nsFlagVersionID!=0 {
			if flags&nsFlagIDUUID!=0 {
				version=r.take(16)
				form=1
			} else {
				version=r.lenBytes()
				form=2
			}
		}
'''+field[y:]
field=field.replace("fn(scratch, sha)","fn(scratch,sha,version,form)")
wrapper=old[:br+3]+'''	if ma746Count {
		return ma746RootFields(payload,scratch,strs,func(uuid []byte,sha [32]byte,_ []byte,_ byte){ fn(uuid,sha) })
	}
'''+old[br+3:]
s=s[:a]+wrapper+field+s[b:]
a=s.index("func ma746Project(")
b=s.index("func (s *Store) reachabilityScanOpts",a)
s=s[:a]+'''func ma746Project(payload []byte,dict []string,out []ma746Ref)([]ma746Ref,error) {
	var work,versionText [36]byte
	_,e:=ma746RootFields(payload,work[:0],dict,func(uuid []byte,sha [32]byte,raw []byte,form byte){
		id:=string(uuid)
		version:=id
		switch form {
		case 1: version=string(nsAppendUUID(versionText[:0],raw))
		case 2: version=string(raw)
		}
		out=append(out,ma746Ref{id:id,version:version,sum:sha})
	})
	if e!=nil {return nil,e}
	return out,nil
}

'''+s[b:]
before="""				buf, e = ma746Project(v.payload, t.g.strs, buf[:0])
				if e != nil {
					return s.nsFailed(e)
				}"""
after="""				buf, e = ma746Project(v.payload, t.g.strs, buf[:0])
				if e != nil {
					full, err := t.g.decodeHistory(v.payload)
					if err != nil { return s.nsFailed(err) }
					for _,x:=range full{buf=append(buf,ma746Ref{id:x.manifestUUID,version:x.versionID,sum:x.manifestSHA256})}
				}"""
assert s.count(before)==1
s=s.replace(before,after)
Path("ma746/source/zeros3.go").write_text(s)
x=Path("ma744/source/ma744_test.go").read_text().replace("MA744","MA746").replace("ma744","ma746")
x=x.replace('[]string{"checkpoint", "replay", "tail", "unknown"}','[]string{"checkpoint", "replay", "unknown", "tail"}')
old='if lane == "unknown" {\n\t\t\t\twantVersions += 48\n\t\t\t}'
assert x.count(old)==1
x=x.replace(old,'')
x=x.replace('if lane == "checkpoint" && r.ns.histMut.n != 0','if (lane == "checkpoint" || lane == "unknown") && r.ns.histMut.n != 0')
Path("ma746/source/ma746_test.go").write_text(x)
x=Path("ma743/source/ma743_test.go").read_text().replace("TestMA743HistoryVersionIDOwnership","TestMA746ProjectedIdentities")
pin='clear(payload) // only scratch buffer, demonstrates returned strings are owned'
assert x.count(pin)==1
x=x.replace(pin,'''z,e:=ma746Project(payload,gen.strs,nil);mustOK(t,e)
	for _,n:=range []int{0,len(payload)-1}{
	 _,fullErr:=gen.decodeHistory(payload[:n])
	 _,projectErr:=ma746Project(payload[:n],gen.strs,nil)
	 if fullErr!=errNSCorrupt||projectErr!=fullErr{t.Fatalf("incomplete input classification: %v / %v",fullErr,projectErr)}
	}
	'''+pin+'''
	if len(z)!=len(want){t.Fatal("projected length")}
	for i,v:=range z{if v.id!=want[i].manifestUUID||v.version!=want[i].versionID||v.sum!=want[i].manifestSHA256{t.Fatal("retained projected identity changed")}}
''')
Path("ma746/source/ma746_id_test.go").write_text(x)
