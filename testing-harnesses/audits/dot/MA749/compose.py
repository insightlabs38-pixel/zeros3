from pathlib import Path
base=Path("ma745/source/zeros3.go").read_text()
diag=Path("ma746/source/zeros3.go").read_text()
def swap(src,start,stop,with_):
 a=src.index(start)
 b=src.index(stop,a+len(start))
 return src[:a]+with_+src[b:]
cp_start="func (g *nsGen) check() error"
cp_end="// nsPage is a parsed page:"
check=diag[diag.index(cp_start):diag.index(cp_end)]
check=check.replace("rows := make([][3]int, workers)","rows := make([][2]int, workers)")
needle='buckets := make([]map[string]int, workers)'
assert check.count(needle)==1
check=check.replace(needle,'versions := make([]uint64,workers)\n '+needle)
start=check.index("var versionCount int")
end=check.index("for j := range jobs",start)
check=check[:start]+"var versionCount uint64\n"+check[end:]
check=check.replace("buckets[w], counted)","buckets[w], &versionCount)").replace("rows[w][2] = versionCount","versions[w] = versionCount")
a=check.index("if ma746Count {")
b=check.index("\n\treturn nil",a)
check=check[:a]+'''// Count belongs to this immutable generation, and is usable only after
	// every page and payload passed the existing validation path.
	var totalVersions uint64
	for _,n:=range versions { totalVersions+=n }
	g.verifiedHistoryVersions=totalVersions
'''.rstrip()+check[b:]
check=check.replace("counted *int","counted *uint64")
assert "ma746" not in check and "versions[w] = versionCount" in check and "&versionCount" in check
base=base.replace("type nsGen struct {","type nsGen struct {\n verifiedHistoryVersions uint64 // zero if unknown or empty")
s=swap(base,cp_start,cp_end,check)
a=diag.index("func ma746RootFields")
b=diag.index("// ---- page cache",a)
block=diag[a:b].replace("ma746RootFields","historyRootFields")
wrap='''func historyRoots(payload []byte,scratch []byte,strs []string,fn func(uuid []byte,sha [32]byte))([]byte,error){
	return historyRootFields(payload,scratch,strs,func(uuid []byte,sha [32]byte,_ []byte,_ byte){ fn(uuid,sha) })
}

// historyRootFields checks archive framing, lending identity bytes only during fn.
// form is 0 for the manifest ID, 1 for a raw UUID, or 2 for inline version text.
'''
s=swap(s,"func historyRoots(","// ---- page cache",wrap+block)
a=diag.index("type ma746Ref")
b=diag.index("func (s *Store) reachabilityScanOpts",a)
helper=diag[a:b].replace("ma746Ref","historyReachRef").replace("ma746RootFields","historyRootFields").replace("ma746Project","projectHistoryRefs")
assert "ma746" not in helper
base_func="func (s *Store) reachabilityScanOpts"
ea=s.index(base_func)
s=s[:ea]+helper+'''// appendVerifiedCheckpointHistory projects only a whole view of a fully
// verified generation with no competing history rows. The caller still owns
// the generation reference. It falls back to the authoritative decoder for
// any row the projection cannot read.
func(s *Store) appendVerifiedCheckpointHistory(v *nsView[[]*historyVersionEntry],steps []reachStep)([]reachStep,bool,error){
	t:=v.base.t
	if t==nil || len(v.layers)!=1 || v.layers[0].valid() {return steps,false,nil}
	n:=t.g.verifiedHistoryVersions
	if n==0 || n>uint64(^uint(0)>>1)-uint64(len(steps)){return steps,false,nil}
	before:=len(steps)
	steps=slices.Grow(steps,int(n))
	var tmp [8]historyReachRef
	buf:=tmp[:0]
	for v.next(){
		if v.from>=0 {return nil,true,s.nsFailed(errNSCorrupt)}
		var e error
		buf,e=projectHistoryRefs(v.payload,t.g.strs,buf[:0])
		if e!=nil {
			full,err:=t.g.decodeHistory(v.payload)
			if err!=nil{return nil,true,s.nsFailed(err)}
			for _,x:=range full{buf=append(buf,historyReachRef{id:x.manifestUUID,version:x.versionID,sum:x.manifestSHA256})}
		}
		bucket,key,_:=strings.Cut(string(v.key),"\\x00")
		for _,r:=range buf{steps=append(steps,reachStep{kind:stepManifest,scope:scopeHistory,bucket:bucket,key:key,key2:r.version,uuid:r.id,sha:r.sum})}
	}
	if v.err!=nil{return nil,true,s.nsFailed(v.err)}
	if uint64(len(steps)-before)!=n{return nil,true,s.nsFailed(errNSCorrupt)}
	return steps,true,nil
}

'''+s[ea:]
a=s.index("\tvar histObjs []historyNamespaceObject",s.index(base_func));b=s.index("\n\t// Stage 2:",a)
stock=s[a:b]
z=stock.index("\tif err != nil")
prefix=stock[:z]
prefix=prefix.replace("if o.mark != nil {",'''projected:=false
	if obs==nil && o.mark==nil {
		s.mu.Lock()
		v,release,e:=s.nsHistoryView("")
		s.mu.Unlock()
		if e!=nil{return reachabilityResult{},e}
		steps,projected,err=s.appendVerifiedCheckpointHistory(v,steps)
		if err==nil&&!projected{histObjs,err=s.collectHistory(v)}
		release()
	} else if o.mark != nil {''',1)
suffix=stock[z:]
# Only the collecting paths populate histObjs. Keep their exact reservation.
assert "steps = slices.Grow(steps, len(histObjs))" in suffix
s=s[:a]+prefix+suffix+s[b:]
assert "ma746" not in s
Path("ma749/source/zeros3.go").write_text(s)
x=Path("ma746/source/ma746_id_test.go").read_text().replace("MA746","MA749").replace("ma746Project","projectHistoryRefs")
Path("ma749/source/ma749_id_test.go").write_text(x)
