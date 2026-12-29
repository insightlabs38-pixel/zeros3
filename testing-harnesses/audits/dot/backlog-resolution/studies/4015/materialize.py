import pathlib,sys,subprocess,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();a=old.index('type ORCPhysicalStripe struct');b=old.index('// ---- protocol buffers',a);s=old[a:b]
def edit(needle,value):
 global s
 assert s.count(needle)==1,needle
 s=s.replace(needle,value)
edit('Streams                                    []ORCPhysicalStream','Streams                                    []ORCPhysicalStream\n\tEncodingKinds []uint64')
edit('Types                                                                  int','Types                                                                  int\n\tTypeKinds, RootChildren []uint64\n\tRowIndexStride uint64')
edit('''	for _, v := range f[4] {
		if v.typ != 2 {
			return bad("type field")
		}
	}''','''	out.RowIndexStride,e=one(f,8,0,false);if e!=nil{return bad("row index stride")}
	for i, v := range f[4] {
		if v.typ != 2 {return bad("type field")}
		t,e:=parse(v.data);if e!=nil{return bad("type protobuf")}
		k,e:=one(t,1,0,false);if e!=nil{return bad("type kind")}
		out.TypeKinds=append(out.TypeKinds,k)
		if i==0{
			for _,child:=range t[2]{
				if child.typ==0{out.RootChildren=append(out.RootChildren,child.v);continue}
				if child.typ!=2{return bad("root child field")}
				p:=child.data;for len(p)>0{v,n:=binary.Uvarint(p);if n<=0{return bad("root child varint")};out.RootChildren=append(out.RootChildren,v);p=p[n:]}
			}
			seen:=map[uint64]bool{};for _,v:=range out.RootChildren{if v==0||v>=uint64(out.Types)||seen[v]{return bad("root child identity")};seen[v]=true}
		}
	}''')
edit('''		pos := s.Offset
		indexEnd := s.Offset + s.IndexBytes''','''		for _,v:=range q[2]{if v.typ!=2{return bad("column encoding field")};f,e:=parse(v.data);if e!=nil{return bad("column encoding")};k,e:=one(f,1,0,false);if e!=nil{return bad("column encoding kind")};s.EncodingKinds=append(s.EncodingKinds,k)}
		pos := s.Offset
		indexEnd := s.Offset + s.IndexBytes''')
body=pathlib.Path(__file__).with_name('implementation.go.txt').read_text()
part=subprocess.check_output(['gofmt'],input=('package main\n'+s+body).encode()).decode().split('package main\n',1)[1].strip('\n')+'\n\n'
s=old[:a]+part+old[b:]
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
