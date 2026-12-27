from pathlib import Path
import difflib
p=Path('/tmp/zs-base223/zeros3.go');base=p.read_text();s=base
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b,1)
rep('\tpsPySimple         = "pypi/simple/"','\tpsPySimple         = "pypi/simple/"\n\tpsCargoFiles = "cargo/crates/"\n\tpsCargoRecords = "cargo/records/"\n\tpsCargoIndex = "cargo/index/"')
rep('\tRequiresPython string `json:"requires_python,omitempty"` // pypi','\tRequiresPython string `json:"requires_python,omitempty"` // pypi\n\tCargoRecord string `json:"cargo_index_record,omitempty"` // exact public sparse index row')
rep('''	case "pypi":
		ok = psPyNameOK(name) && psPyVersionOK(version)
	}
	if !ok {''','''	case "pypi":
		ok = psPyNameOK(name) && psPyVersionOK(version)
	case "cargo":
		ok = psCargoNameOK(name) && psGoVersionOK("v"+version)
	}
	if !ok {''')
anchor='// psPyFileName reads a wheel\'s'
i=s.index(anchor)
s=s[:i]+'''func psCargoNameOK(n string) bool {
	if n == "" || len(n)>64 {return false}
	for _, r := range n { if !(r>='a'&&r<='z'||r>='A'&&r<='Z'||r>='0'&&r<='9'||r=='-'||r=='_') {return false} }
	return true
}
func psCargoIndexName(n string) string {
	n=strings.ToLower(n)
	switch len(n) {case 1,2:return fmt.Sprintf("%d/%s",len(n),n);case 3:return "3/"+n[:1]+"/"+n;default:return n[:2]+"/"+n[2:4]+"/"+n}
}
// The canonical public row is stored verbatim. Its exact SHA is part of the
// package file identity; the registry's declared crate checksum must match.
func psCargoRecord(raw []byte,name,version string)(string,error){
	var x struct{Name string `json:"name"`;Version string `json:"vers"`;Checksum string `json:"cksum"`}
	if len(raw)==0||bytes.ContainsAny(raw,"\\r\\n")||json.Unmarshal(raw,&x)!=nil||x.Name!=name||x.Version!=version {
		return "",psConflict("cargo %s %s: invalid exact index row",name,version)
	}
	if _,e:=decodeHexSHA256(x.Checksum);e!=nil{return "",psConflict("cargo %s %s: invalid checksum",name,version)}
	return x.Checksum,nil
}
func psCargoMemberCheck(m *PackageMember) error {
	if m.Ecosystem!="cargo" {return nil}
	c,r:=m.file("crate"),m.file("index")
	if c==nil||r==nil{return psConflict("cargo %s %s: crate and exact index row required",m.Name,m.Version)}
	sum:=sha256.Sum256([]byte(r.CargoRecord))
	check,e:=psCargoRecord([]byte(r.CargoRecord),m.Name,m.Version)
	if e!=nil{return e}
	if hex.EncodeToString(sum[:])!=r.SHA256 || int64(len(r.CargoRecord))!=r.Size||check!=c.SHA256{return psConflict("cargo %s %s: index, crate and digest differ",m.Name,m.Version)}
	return nil
}

'''+s[i:]
rep('''	case "pypi":
		base := path.Base(f.Path)
		switch f.Kind {''','''	case "cargo":
		switch f.Kind {case "crate": return psCargoFiles+m.Name+"/"+m.Version+".crate";case "index":return psCargoRecords+m.Name+"/"+m.Version+".json"}
	case "pypi":
		base := path.Base(f.Path)
		switch f.Kind {''')
rep('''		for _, f := range m.Files {
			if f.Path != psFilePath(m, f)''','''		if err:=psCargoMemberCheck(m);err!=nil{return nil,err}
		for _, f := range m.Files {
			if f.Path != psFilePath(m, f)''')
rep('''	if n.eco == "go" {
		return fmt.Sprintf("go %s %s %s", n.name, n.version, n.kind)
	}
	return fmt.Sprintf("pypi %s %s", n.name, n.version)''','''	if n.eco == "go" {
		return fmt.Sprintf("go %s %s %s", n.name, n.version, n.kind)
	}
	if n.eco=="cargo" {return fmt.Sprintf("cargo %s %s",n.name,n.version)}
	return fmt.Sprintf("pypi %s %s", n.name, n.version)''')
anchor='// psParseLock reads go.sum'
i=s.index(anchor)
s=s[:i]+'''// Cargo's generated lockfile subset (v3/v4): crates.io registry packages and
// local workspace entries. No solver and no silent omission of other registries
// or git dependencies; dependency arrays are parsed structurally but do not
// replace the explicit lock's complete list of registry identities.
func psParseCargoLock(lines []string)([]psNeed,int,error){
	var needs []psNeed
	version:=false
	var fields map[string]string
	seen:=map[string]string{}
	inDeps:=false
	depsSeen:=false
	flush:=func()error{
		if fields==nil{return nil}
		name,ver,src,sum:=fields["name"],fields["version"],fields["source"],fields["checksum"]
		if psCheckName("cargo",name,ver)!=nil{return psErr("Cargo.lock invalid package %q %q",name,ver)}
		if src==""&&sum=="" {return nil}
		if src!="registry+https://github.com/rust-lang/crates.io-index"{return psErr("Cargo.lock unsupported source %q",src)}
		if _,e:=decodeHexSHA256(sum);e!=nil{return psErr("Cargo.lock missing checksum for %s %s",name,ver)}
		k:=name+" "+ver
		if v,ok:=seen[k];ok&&v!=sum{return psConflict("Cargo.lock conflicting %s",k)}else if !ok{seen[k]=sum;needs=append(needs,psNeed{eco:"cargo",name:name,version:ver,kind:"crate",hashes:[]string{sum}})}
		return nil
	}
	for i,line:=range lines{
		l:=strings.TrimSpace(line);if l==""||strings.HasPrefix(l,"#"){continue}
		if inDeps {
			if l=="]"{inDeps=false;continue}
			if _,e:=strconv.Unquote(strings.TrimSuffix(l,","));e!=nil{return nil,0,psErr("Cargo.lock line %d: array entry",i+1)}
			continue
		}
		if l=="[[package]]" {if !version{return nil,0,psErr("Cargo.lock missing format version")};if e:=flush();e!=nil{return nil,0,e};fields=map[string]string{};depsSeen=false;continue}
		key,value,ok:=strings.Cut(l,"=");key,value=strings.TrimSpace(key),strings.TrimSpace(value)
		if !ok{return nil,0,psErr("Cargo.lock line %d: unsupported syntax",i+1)}
		if fields==nil{if key!="version"||version||value!="3"&&value!="4"{return nil,0,psErr("Cargo.lock unsupported header at line %d",i+1)};version=true;continue}
		if key=="dependencies"{if depsSeen||value!="["&&value!="[]"{return nil,0,psErr("Cargo.lock line %d: unsupported dependency array",i+1)};depsSeen=true;inDeps=value=="[";continue}
		if key!="name"&&key!="version"&&key!="source"&&key!="checksum"{return nil,0,psErr("Cargo.lock line %d: unsupported field %q",i+1,key)}
		if _,ok:=fields[key];ok{return nil,0,psErr("Cargo.lock repeated %q",key)}
		v,e:=strconv.Unquote(value);if e!=nil||v==""{return nil,0,psErr("Cargo.lock line %d: invalid value",i+1)};fields[key]=v
	}
	if inDeps||!version||fields==nil{return nil,0,psErr("incomplete Cargo.lock")}
	if e:=flush();e!=nil{return nil,0,e}
	return needs,len(needs),nil
}

'''+s[i:]
rep('''	if eco == "" {
		eco = "go"
		for _, l := range lines {''','''	if eco == "" {
		if slices.ContainsFunc(lines,func(l string)bool{return strings.TrimSpace(l)=="[[package]]"}){eco="cargo"}else{
		eco = "go"
		for _, l := range lines {''')
rep('''				break
			}
		}
	}
	var out []psNeed''','''				break
			}
		}
		}
	}
	if eco=="cargo"{n,c,e:=psParseCargoLock(lines);return eco,n,c,e}
	var out []psNeed''')
rep('''		switch n.eco {
		case "go":''','''		switch n.eco {
		case "cargo":
			m:=members["cargo "+n.name+" "+n.version]
			if m==nil{missing=append(missing,n.String());continue}
			if e:=psCargoMemberCheck(m);e!=nil{return nil,nil,nil,e}
			c,r:=m.file("crate"),m.file("index")
			if c.SHA256!=n.hashes[0]{return nil,nil,nil,psConflict("%s does not match Cargo.lock checksum",n.String())}
			got[c.Path],got[r.Path]=true,true
		case "go":''')
rep('''	sha256, h1 string
	meta       []byte''','''	sha256, h1 string
	cargoRecord string
	meta       []byte''')
rep('''func psClassify(rel string) (eco, name, version, kind string, ok bool) {
	r :=''','''func psClassify(rel string) (eco, name, version, kind string, ok bool) {
	for _,q:=range []struct{prefix,suffix,kind string}{{psCargoFiles,".crate","crate"},{psCargoRecords,".json","index"}}{
		if x,yes:=strings.CutPrefix(rel,q.prefix);yes{n,f,yes:=strings.Cut(x,"/");v,yes2:=strings.CutSuffix(f,q.suffix)
			if yes&&yes2&&psCheckName("cargo",n,v)==nil{return "cargo",n,v,q.kind,true};return "","","", "",false}
	}
	r :=''')
rep('''	if it.eco == "go" {
		return psFilePath(&PackageMember{Ecosystem: "go", Name: it.name, Version: it.version}, PackageFile{Kind: it.kind})
	}
	return psPyFiles''','''	if it.eco == "go" || it.eco=="cargo" {
		return psFilePath(&PackageMember{Ecosystem: it.eco, Name: it.name, Version: it.version}, PackageFile{Kind: it.kind})
	}
	return psPyFiles''')
rep('''	case "wheel", "sdist":
		b, err := psPyMeta''','''	case "index":
		if it.size>psMetaMax{return psConflict("cargo index row too large")}
		b:=make([]byte,it.size);if _,e:=ra.ReadAt(b,0);e!=nil&&e!=io.EOF{return e}
		if _,e:=psCargoRecord(b,it.name,it.version);e!=nil{return e};it.cargoRecord=string(b)
	case "wheel", "sdist":
		b, err := psPyMeta''')
rep('''	py := map[string][]*PackageMember{}
	for i := range members {''','''	py := map[string][]*PackageMember{}
	cargo := map[string][]string{}
	for i := range members {''')
rep('''		case "pypi":
			py[m.Name] = append(py[m.Name], m)
		}
	}
	for mod, vs := range goVers {''','''		case "pypi":
			py[m.Name] = append(py[m.Name], m)
		case "cargo":
			if f:=m.file("index");f!=nil{key:=psCargoIndex+psCargoIndexName(m.Name);cargo[key]=append(cargo[key],f.CargoRecord)}
		}
	}
	for p,rows:=range cargo{out[p]=[]byte(strings.Join(rows,"\\n")+"\\n")}
	for mod, vs := range goVers {''')
rep('''		goNeed, pyNeed := map[string]bool{}, map[string]bool{}''','''		goNeed, pyNeed,cargoNeed := map[string]bool{}, map[string]bool{},map[string]bool{}''')
rep('''				} else {
					pyNeed[n.name] = true
				}
			}
		}
		kept := items[:0]
		for _, it := range items {
			if it.eco == "go" && goNeed[it.name+" "+it.version+" "+it.kind] || it.eco == "pypi" && pyNeed[it.name] {''','''				} else if n.eco=="cargo"{
					cargoNeed[n.name+" "+n.version]=true
				} else {
					pyNeed[n.name] = true
				}
			}
		}
		kept := items[:0]
		for _, it := range items {
			if it.eco == "go" && goNeed[it.name+" "+it.version+" "+it.kind] || it.eco == "pypi" && pyNeed[it.name] || it.eco=="cargo"&&cargoNeed[it.name+" "+it.version] {''')
rep('''			if it.eco == "go" || hashes[it.name+" "+it.sha256] {''','''			if it.eco == "go" || it.eco=="cargo" || hashes[it.name+" "+it.sha256] {''')
rep('''H1: it.h1, RequiresPython: it.info.requiresPython}''','''H1: it.h1, RequiresPython: it.info.requiresPython,CargoRecord:it.cargoRecord}''')
rep('''	if len(members) > psMembersMax {''','''	for _,m:=range members{if e:=psCargoMemberCheck(m);e!=nil{return nil,e}}
	if len(members) > psMembersMax {''')
rep('''		if it.sha256 != f.SHA256 || it.h1 != f.H1 {''','''		if it.cargoRecord!=f.CargoRecord{bad("%s: exact cargo index row differs",f.Path)}
		if it.sha256 != f.SHA256 || it.h1 != f.H1 {''')
rep('''	case strings.HasPrefix(p, "/files/"):
		rel := psPyFiles''','''	case p=="/cargo/index/config.json":
		if !slices.ContainsFunc(x.head.Content,func(m PackageMember)bool{return m.Ecosystem=="cargo"}){notFound();return}
		scheme:="http";if r.TLS!=nil{scheme="https"}
		b,_:=json.Marshal(map[string]string{"dl":scheme+"://"+r.Host+"/cargo/crates/{crate}/{version}.crate"})
		x.small(w,r,"application/json",b)
	case strings.HasPrefix(p,"/cargo/index/"):
		if b:=x.lists[strings.TrimPrefix(p,"/")];b!=nil{x.small(w,r,"text/plain; charset=utf-8",b);return};notFound()
	case strings.HasPrefix(p,"/cargo/crates/"):
		rel:=strings.TrimPrefix(p,"/");if f:=x.files[rel];f!=nil&&f.Kind=="crate"{x.file(w,r,rel,"application/octet-stream");return};notFound()
	case strings.HasPrefix(p, "/files/"):
		rel := psPyFiles''')
rep('''return "", "", "", psErr("%q is not go:MODULE@VERSION or pypi:PROJECT@VERSION", x)''','''return "", "", "", psErr("%q is not go:MODULE@VERSION, pypi:PROJECT@VERSION or cargo:CRATE@VERSION", x)''')
d=Path('/tmp/zs-resume/studies/2179');(d/'native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
