import pathlib,sys,subprocess,difflib
p=pathlib.Path(sys.argv[1]);s=p.read_text()
assert subprocess.check_output(['git','hash-object',str(p)],text=True).strip()=='1baf52aba7b0f17a40d9b176629462465becff13'
s2=s
for a,b in [
 ('''	id := sha256.Sum256(body)
	candidate.records[id] = body
	candidate.root = &repRoot{ManifestUUID: input.manifest.ManifestUUID, ObjSHA: idx.Root, ObjSize: rep.Size, Rep: id}''','''	if err:=candidate.setCompiledRoot(input.manifest.ManifestUUID,idx.Root,rep.Size,body);err!=nil{return nil,err}'''),
 ('''	id := add(content)
	out.root = &repRoot{Rep: id, ObjSHA: targetID, ObjSize: int64(len(target)), ManifestUUID: targetMan.ManifestUUID}''','''	if err:=out.setCompiledRoot(targetMan.ManifestUUID,targetID,int64(len(target)),content);err!=nil{return nil,err}'''),
 ('''g.layoutCompiled(o, r.Root.Rep, frames)''','''g.layoutCompiled(o, r.Root, frames)'''),
 ('''g.layoutCompiled(o, c.root.Rep, c.frames)''','''g.layoutCompiled(o, c.root, c.frames)'''),
 ('''func (g *rgGraph) layoutCompiled(o *rgOpt, root [32]byte, frames []compiledAuthFrame) error {
	id, ok := g.cid[root]
	if !ok {
		return errRepMismatch
	}
	o.hdr = []int32{id}''','''func (g *rgGraph) layoutCompiled(o *rgOpt, root *repRoot, frames []compiledAuthFrame) error {
	o.hdr=nil
	if d:=root.Descs[root.Rep];d!=nil{
		for _,r:=range d.Refs{id,ok:=g.cid[r.SHA];if !ok{return errRepMismatch};o.hdr=append(o.hdr,id)}
	}else{
		id,ok:=g.cid[root.Rep];if !ok{return errRepMismatch};o.hdr=[]int32{id}
	}'''),
 ('''				wire, e := g.s.casRead(r.Root.Rep)
				if e != nil {
					return nil, e
				}
				rep, e := unmarshalRep(wire, repProdLimits)
				if e != nil {
					return nil, e
				}''','''				var rep *repObject
				var e error
				if r.Root.Descs[r.Root.Rep]!=nil{
					src:=g.s.newRepSource(r.Root.Descs,nil)
					env:=&repEnv{Src:src,Limits:repProdLimits}
					rep,e=env.loadRep(r.Root.Rep)
					src.close()
				}else{
					wire,err:=g.s.casRead(r.Root.Rep);if err!=nil{return nil,err}
					rep,e=unmarshalRep(wire,repProdLimits)
				}
				if e!=nil{return nil,e}''')
]:
 assert s2.count(a)==1,a;s2=s2.replace(a,b)
s2+='\n'+pathlib.Path('studies/3634/root.go.txt').read_text()
s2=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s2,text=True)
pathlib.Path('studies/3634/native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),s2.splitlines(True),'a/zeros3.go','b/zeros3.go')))
