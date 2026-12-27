from pathlib import Path
base=Path('/tmp/zs-base223/zeros3.go').read_text();s=base
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b,1)
rep('\tpsPySimple         = "pypi/simple/"','\tpsPySimple         = "pypi/simple/"\n\tpsNpmFiles = "npm/files/"')
rep('\tRequiresPython string `json:"requires_python,omitempty"` // pypi','\tRequiresPython string `json:"requires_python,omitempty"` // pypi\n\tNpmIntegrity string `json:"npm_integrity,omitempty"` // actual SHA512 SRI')
rep('''	case "pypi":
		ok = psPyNameOK(name) && psPyVersionOK(version)
	}
	if !ok {''','''	case "pypi":
		ok = psPyNameOK(name) && psPyVersionOK(version)
	case "npm":
		ok = psNpmNameOK(name) && psGoVersionOK("v"+version)
	}
	if !ok {''')
i=s.index('// psPyFileName reads')
s=s[:i]+'''// npm package identity is the canonical public registry name, including scope
// if present, and the exact release. The tarball-only path avoids a resolver.
func psNpmNameOK(n string)bool{
	if n==""||len(n)>214{return false}
	if strings.HasPrefix(n,"@"){a,b,ok:=strings.Cut(n[1:],"/");if !ok||!psNpmPartOK(a)||!psNpmPartOK(b){return false};return true}
	return psNpmPartOK(n)
}
func psNpmPartOK(n string)bool{
	if n==""||n[0]=='.'||n[0]=='_'{return false}
	for _,r:=range n{if !(r>='a'&&r<='z'||r>='0'&&r<='9'||strings.ContainsRune("-._",r)){return false}}
	return true
}
func psNpmTarPath(name,version string)string{return "/"+name+"/-/"+path.Base(name)+"-"+version+".tgz"}
func psNpmSRI(s string)(string,bool){
	v,ok:=strings.CutPrefix(s,"sha512-");if !ok{return "",false}
	b,e:=base64.StdEncoding.DecodeString(v);if e!=nil||len(b)!=sha512.Size{return "",false}
	return "sha512-"+base64.StdEncoding.EncodeToString(b),true
}
func psNpmMeta(ra io.ReaderAt,size int64,name,version string)error{
	g,e:=gzip.NewReader(io.NewSectionReader(ra,0,size));if e!=nil{return e};defer g.Close()
	t:=tar.NewReader(g)
	for{
		h,e:=t.Next();if e!=nil{return psConflict("npm %s %s: missing package.json",name,version)}
		if strings.TrimPrefix(h.Name,"./")!="package/package.json"||h.Typeflag!=tar.TypeReg{continue}
		b,e:=readAllLimited(t,psMetaMax);if e!=nil{return e}
		var m struct{Name,Version string}
		if json.Unmarshal(b,&m)!=nil||m.Name!=name||m.Version!=version{return psConflict("npm %s %s: package.json identity differs",name,version)}
		return nil
	}
}

'''+s[i:]
rep('''	case "pypi":
		base := path.Base(f.Path)
		switch f.Kind {''','''	case "npm":
		if f.Kind=="tgz"{return psNpmFiles+m.Name+"/"+m.Version+".tgz"}
	case "pypi":
		base := path.Base(f.Path)
		switch f.Kind {''')
rep('''		for _, f := range m.Files {
			if f.Path != psFilePath(m, f)''','''		for _, f := range m.Files {
			if m.Ecosystem=="npm"{if x,ok:=psNpmSRI(f.NpmIntegrity);!ok||x!=f.NpmIntegrity{return nil,psConflict("npm member %s: invalid SRI",m.key())}}
			if f.Path != psFilePath(m, f)''')
rep('''	if n.eco == "go" {
		return fmt.Sprintf("go %s %s %s", n.name, n.version, n.kind)
	}
	return fmt.Sprintf("pypi %s %s", n.name, n.version)''','''	if n.eco == "go" {
		return fmt.Sprintf("go %s %s %s", n.name, n.version, n.kind)
	}
	if n.eco=="npm"{return fmt.Sprintf("npm %s %s",n.name,n.version)}
	return fmt.Sprintf("pypi %s %s", n.name, n.version)''')
i=s.index('// psParseLock reads go.sum')
s=s[:i]+'''// Parse the public-registry packages map of lockfile v3. The lock already
// determines every installed path; preserve exact bytes and pin every archive.
// Git, local links, registries other than npmjs and unsupported integrity
// algorithms are reported instead of silently dropping required artifacts.
func psParseNpmLock(data []byte)([]psNeed,int,error){
	var l struct{
		Version int `json:"lockfileVersion"`
		Packages map[string]struct{Name,Version,Resolved,Integrity string;Link bool} `json:"packages"`
	}
	if json.Unmarshal(data,&l)!=nil||l.Version!=3||l.Packages==nil{return nil,0,psErr("npm requires a package-lock v3 packages map")}
	if _,ok:=l.Packages[""];!ok{return nil,0,psErr("npm lock missing root project")}
	seen:=map[string][]string{}
	var needs []psNeed
	for _,p:=range slices.Sorted(maps.Keys(l.Packages)){
		if p==""{continue};a:=l.Packages[p];i:=strings.LastIndex(p,"node_modules/")
		if i<0||a.Link{return nil,0,psErr("npm unsupported lock entry %q",p)}
		name:=a.Name;if name==""{name=p[i+len("node_modules/"):]}
		if psCheckName("npm",name,a.Version)!=nil{return nil,0,psErr("npm invalid locked package %q",p)}
		u,e:=url.Parse(a.Resolved);if e!=nil||u.Scheme!="https"||u.Host!="registry.npmjs.org"||u.User!=nil||u.RawQuery!=""||u.Fragment!=""||u.Path!=psNpmTarPath(name,a.Version){return nil,0,psErr("npm unsupported resolved archive for %s",p)}
		var hashes []string
		for _,x:=range strings.Fields(a.Integrity){h,ok:=psNpmSRI(x);if ok{hashes=append(hashes,h)}}
		slices.Sort(hashes);hashes=slices.Compact(hashes)
		if len(hashes)==0{return nil,0,psErr("npm SHA512 integrity required for %s",p)}
		k:=name+" "+a.Version
		if old,ok:=seen[k];ok{
			var both []string;for _,x:=range old{if slices.Contains(hashes,x){both=append(both,x)}}
			if len(both)==0{return nil,0,psConflict("npm conflicting lock integrity for %s",k)}
			seen[k]=both
			continue
		}
		seen[k]=hashes;needs=append(needs,psNeed{eco:"npm",name:name,version:a.Version,kind:"tgz"})
	}
	for i:=range needs{n:=&needs[i];n.hashes=seen[n.name+" "+n.version]}
	return needs,len(needs),nil
}

'''+s[i:]
rep('''	lines := strings.Split(strings.ReplaceAll(string(data), "\\r\\n", "\\n"), "\\n")
	if eco == "" {''','''	if eco=="npm"||eco==""&&bytes.HasPrefix(bytes.TrimSpace(data),[]byte("{")){n,c,e:=psParseNpmLock(data);return "npm",n,c,e}
	lines := strings.Split(strings.ReplaceAll(string(data), "\\r\\n", "\\n"), "\\n")
	if eco == "" {''')
rep('''		switch n.eco {
		case "go":''','''		switch n.eco {
		case "npm":
			m:=members["npm "+n.name+" "+n.version];var f *PackageFile;if m!=nil{f=m.file("tgz")}
			if f==nil{missing=append(missing,"npm "+n.name+" "+n.version);continue}
			if !slices.Contains(n.hashes,f.NpmIntegrity){return nil,nil,nil,psConflict("npm %s %s: lock integrity differs",n.name,n.version)}
			got[f.Path]=true
		case "go":''')
rep('''	sha256, h1 string
	meta       []byte''','''	sha256, h1 string
	npmIntegrity string
	meta       []byte''')
rep('''func psClassify(rel string) (eco, name, version, kind string, ok bool) {
	r :=''','''func psClassify(rel string) (eco, name, version, kind string, ok bool) {
	if x,yes:=strings.CutPrefix(rel,psNpmFiles);yes{
		i:=strings.LastIndexByte(x,'/');if i>0{n:=x[:i];v,ok:=strings.CutSuffix(x[i+1:],".tgz");if ok&&psCheckName("npm",n,v)==nil{return "npm",n,v,"tgz",true}}
		return "","","","",false
	}
	r :=''')
a=s.index('func (it *psItem) read() error')
i=s.index('\th := sha256.New()',a)
j=s.index('\tswitch it.kind {',i)
s=s[:i]+'''	h:=sha256.New()
	var nh hash.Hash;var out io.Writer=h
	if it.eco=="npm"{nh=sha512.New();out=io.MultiWriter(h,nh)}
	if n,err:=io.Copy(out,io.NewSectionReader(ra,0,it.size));err!=nil{return err}else if n!=it.size{return psConflict("%s changed while it was read",it.rel)}
	it.sha256=hex.EncodeToString(h.Sum(nil))
	if nh!=nil{it.npmIntegrity="sha512-"+base64.StdEncoding.EncodeToString(nh.Sum(nil))}
	if it.kind=="tgz"{return psNpmMeta(ra,it.size,it.name,it.version)}
'''+s[j:]
rep('''	if it.eco == "go" {
		return psFilePath(&PackageMember{Ecosystem: "go", Name: it.name, Version: it.version}, PackageFile{Kind: it.kind})
	}
	return psPyFiles''','''	if it.eco == "go" || it.eco=="npm"{
		return psFilePath(&PackageMember{Ecosystem: it.eco, Name: it.name, Version: it.version}, PackageFile{Kind: it.kind})
	}
	return psPyFiles''')
rep('''		goNeed, pyNeed := map[string]bool{}, map[string]bool{}''','''		goNeed, pyNeed,npmNeed := map[string]bool{}, map[string]bool{},map[string]bool{}''')
rep('''				} else {
					pyNeed[n.name] = true
				}
			}
		}
		kept := items[:0]
		for _, it := range items {
			if it.eco == "go" && goNeed[it.name+" "+it.version+" "+it.kind] || it.eco == "pypi" && pyNeed[it.name] {''','''				} else if n.eco=="npm"{
					npmNeed[n.name+" "+n.version]=true
				} else {
					pyNeed[n.name] = true
				}
			}
		}
		kept := items[:0]
		for _, it := range items {
			if it.eco == "go" && goNeed[it.name+" "+it.version+" "+it.kind] || it.eco == "pypi" && pyNeed[it.name] || it.eco=="npm"&&npmNeed[it.name+" "+it.version] {''')
rep('''			if it.eco == "go" || hashes[it.name+" "+it.sha256] {''','''			if it.eco == "go" || it.eco=="npm" || hashes[it.name+" "+it.sha256] {''')
rep('''H1: it.h1, RequiresPython: it.info.requiresPython}''','''H1: it.h1, RequiresPython: it.info.requiresPython,NpmIntegrity:it.npmIntegrity}''')
rep('''		if it.sha256 != f.SHA256 || it.h1 != f.H1 {''','''		if it.npmIntegrity!=f.NpmIntegrity{bad("%s: actual npm SRI differs",f.Path)}
		if it.sha256 != f.SHA256 || it.h1 != f.H1 {''')
rep('''	case strings.HasPrefix(p, "/files/"):
		rel := psPyFiles''','''	case strings.HasPrefix(p,"/npm/"):
		name,tail,ok:=strings.Cut(strings.TrimPrefix(p,"/npm/"),"/-/");if !ok||!psNpmNameOK(name){notFound();return}
		v,ok:=strings.CutPrefix(tail,path.Base(name)+"-");v,ok2:=strings.CutSuffix(v,".tgz")
		if !ok||!ok2||psCheckName("npm",name,v)!=nil{notFound();return}
		rel:=psNpmFiles+name+"/"+v+".tgz";if f:=x.files[rel];f!=nil&&f.Kind=="tgz"{x.file(w,r,rel,"application/octet-stream");return};notFound()
	case strings.HasPrefix(p, "/files/"):
		rel := psPyFiles''')
rep('''return "", "", "", psErr("%q is not go:MODULE@VERSION or pypi:PROJECT@VERSION", x)''','''return "", "", "", psErr("%q is not go:MODULE@VERSION, pypi:PROJECT@VERSION or npm:PACKAGE@VERSION", x)''')
d=Path('/tmp/zs-resume/studies/2187');(d/'modified.go').write_text(s)
