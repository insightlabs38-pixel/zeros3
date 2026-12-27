from pathlib import Path
import difflib
d=Path(__file__).parent
base=Path('/tmp/zs-base223/zeros3.go').read_text()
s=base
def rep(a,b):
 global s
 if s.count(a)!=1:raise ValueError((a[:100],s.count(a)))
 s=s.replace(a,b)
# The explicit canonical archive layout is distinct from incidental Go cache.
rep('func psCheckName(eco, name, version string) error {','''const psSumDBDir = "go/sumdb/sum.golang.org/"

 // The native package set promises bytes, not log signatures. The official Go
 // client remains the authority that verifies signed heads and consistency.
func psSumDBRecord(p string) bool {
 if !strings.HasPrefix(p,psSumDBDir)||len(p)>2048||p!=path.Clean(p){return false}
 q:=strings.TrimPrefix(p,psSumDBDir)
 for _,c:=range q {if !(c>='a'&&c<='z'||c>='0'&&c<='9'||strings.ContainsRune("!@/._-+~",c)){return false}}
 if n,ok:=strings.CutPrefix(q,"lookup/");ok{
  k:=strings.LastIndexByte(n,'@');if k<=0{return false}
  m,mok:=psGoUnescape(n[:k]);v,vok:=psGoUnescape(n[k+1:])
  return mok&&vok&&psGoPathOK(m)&&psGoVersionOK(v)
 }
 if n,ok:=strings.CutPrefix(q,"tile/8/");ok{
  // Public checksum log uses fixed height 8, nonnegative level and decimal
  // hierarchical tile number, optionally a partial width below 256.
  a:=strings.Split(n,"/");if len(a)<2{return false}
  digit:=func(z string)bool{if z==""{return false};for _,r:=range z{if r<'0'||r>'9'{return false}};return true}
  if !digit(a[0]){return false}
  a=a[1:];if len(a)>1&&strings.HasSuffix(a[len(a)-2],".p"){
   w,e:=strconv.Atoi(a[len(a)-1]);if e!=nil||w<1||w>=256||!digit(a[len(a)-1]){return false}
   a=a[:len(a)-1];a[len(a)-1]=strings.TrimSuffix(a[len(a)-1],".p")
  }
  for _,z:=range a[:len(a)-1]{if len(z)!=4||z[0]!='x'||!digit(z[1:]){return false}}
  return len(a[len(a)-1])==3&&digit(a[len(a)-1])
 }
 return false
}

func psCheckName(eco, name, version string) error {''')
rep('''case "pypi":
		ok = psPyNameOK(name) && psPyVersionOK(version)
	}''','''case "pypi":
		ok = psPyNameOK(name) && psPyVersionOK(version)
 case "go-proof":
  ok=name=="sum.golang.org"&&version=="v1"
	}''')
rep('''func psFilePath(m *PackageMember, f PackageFile) string {
	switch m.Ecosystem {''','''func psFilePath(m *PackageMember, f PackageFile) string {
	switch m.Ecosystem {
 case "go-proof":
  if f.Kind=="sumdb-record"&&psSumDBRecord(f.Path)&&f.H1==""&&f.Of==""{return f.Path}''')
# Existing ordinary scanner ignores incidental cache records. The canonical
# export/source path is the explicit admission boundary.
rep('''func psClassify(rel string) (eco, name, version, kind string, ok bool) {
	r := strings.TrimPrefix''','''func psClassify(rel string) (eco, name, version, kind string, ok bool) {
 if strings.HasPrefix(rel,psSumDBDir){
  if psSumDBRecord(rel){return "go-proof","sum.golang.org","v1","sumdb-record",true}
  return "","","","",false
 }
	r := strings.TrimPrefix''')
rep('''func (it *psItem) target() string {
	if it.eco == "go"''','''func (it *psItem) target() string {
 if it.eco=="go-proof"{return it.rel}
	if it.eco == "go"''')
# All exact proof records kept for Go locks, no speculative per-module selection.
rep('''	got := map[string]bool{}
	for i := range needs {
		n := &needs[i]
		switch n.eco {''','''	got := map[string]bool{}
 for _,n:=range needs{
  if n.eco=="go"{
   for _,m:=range members{if m.Ecosystem=="go-proof"{for _,f:=range m.Files{got[f.Path]=true}}}
   break
  }
 }
	for i := range needs {
		n := &needs[i]
		switch n.eco {''')
rep('''		goNeed, pyNeed := map[string]bool{}, map[string]bool{}''','''		goNeed, pyNeed := map[string]bool{}, map[string]bool{}
  goProof:=false''')
rep('''				if n.eco == "go" {
					goNeed[n.name''','''				if n.eco == "go" {
     goProof=true
					goNeed[n.name''')
rep('''if it.eco == "go" && goNeed[it.name+" "+it.version+" "+it.kind] || it.eco == "pypi" && pyNeed[it.name] {''','''if it.eco == "go" && goNeed[it.name+" "+it.version+" "+it.kind] || it.eco == "pypi" && pyNeed[it.name] || it.eco=="go-proof"&&goProof {''')
rep('''if it.eco == "go" || hashes[it.name+" "+it.sha256] {''','''if it.eco == "go" || it.eco=="go-proof" || hashes[it.name+" "+it.sha256] {''')
# Explicit kind read validation and committed record hash remain incumbent.
rep('''	switch it.kind {
	case "zip":
		it.h1, err = psGoZipCheck''','''	switch it.kind {
 case "sumdb-record":
  if it.eco!="go-proof"||!psSumDBRecord(it.rel)||it.size<=0{return psConflict("invalid checksum record %s",it.rel)}
	case "zip":
		it.h1, err = psGoZipCheck''')
rep('''	case strings.HasPrefix(p, "/go/"):
		rel := psGoDir + strings.TrimPrefix(p, "/go/")
		if b := x.lists''','''	case strings.HasPrefix(p, "/go/"):
		rel := psGoDir + strings.TrimPrefix(p, "/go/")
  if strings.HasPrefix(rel,psSumDBDir){
   if rel==psSumDBDir+"supported"{
    if slices.ContainsFunc(x.head.Content,func(m PackageMember)bool{return m.Ecosystem=="go-proof"&&len(m.Files)>0}){x.small(w,r,"text/plain",nil);return}
    notFound();return
   }
   if x.files[rel]!=nil&&x.files[rel].Kind=="sumdb-record"{x.file(w,r,rel,"application/octet-stream");return}
   notFound();return
  }
		if b := x.lists''')
# Do not advertise native signature checking; usage labels proof source.
rep('''        Go's proxy layout or GOMODCACHE, wheels and source distributions anywhere below; a lock is go.sum or''','''        Go's proxy layout or GOMODCACHE, explicit go/sumdb/sum.golang.org/ signed records,
        wheels and source distributions anywhere below; a lock is go.sum or''')
(d/'modified.go').write_text(s)
