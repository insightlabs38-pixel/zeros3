from pathlib import Path
import difflib
base=Path('/tmp/zs-base223/zeros3.go').read_text();s=base
def rep(a,b):
 global s
 assert s.count(a)==1,(a[:80],s.count(a))
 s=s.replace(a,b)
rep('func psPyVersionEq(a, b string) bool {\n\treturn strings.EqualFold(strings.TrimPrefix(strings.ToLower(a), "v"), strings.TrimPrefix(strings.ToLower(b), "v"))\n}',r'''func psPyVersionTextEq(a,b string) bool {
 return strings.EqualFold(strings.TrimPrefix(strings.ToLower(a),"v"),strings.TrimPrefix(strings.ToLower(b),"v"))
}

// psPyVersionKey is PEP 440 equality normalization, not presentation or sorting.
var psPyVersionPattern = regexp.MustCompile(`(?i)^v?(?:([0-9]+)!)?([0-9]+(?:\.[0-9]+)*)(?:[._-]?(alpha|a|beta|b|preview|pre|rc|c)[._-]?([0-9]+)?)?(?:(?:-([0-9]+)|[._-]?(post|rev|r)[._-]?([0-9]+)?))?(?:[._-]?(dev)[._-]?([0-9]+)?)?(?:\+([a-z0-9]+(?:[._-][a-z0-9]+)*))?$`)
func psPyVersionKey(v string)(string,bool){
 if len(v)>128{return "",false}
 m:=psPyVersionPattern.FindStringSubmatch(v);if m==nil{return "",false}
 num:=func(x string)string{x=strings.TrimLeft(x,"0");if x==""{return "0"};return x}
 r:=strings.Split(m[2],".");for i:=range r{r[i]=num(r[i])};for len(r)>1&&r[len(r)-1]=="0"{r=r[:len(r)-1]}
 var b strings.Builder
 b.WriteString(num(m[1]));b.WriteByte('!');b.WriteString(strings.Join(r,"."))
 if m[3]!=""{switch strings.ToLower(m[3]){case "a","alpha":b.WriteByte('a');case "b","beta":b.WriteByte('b');default:b.WriteString("rc")};b.WriteString(num(m[4]))}
 if m[5]!=""||m[6]!=""{b.WriteString(".post");b.WriteString(num(cmp.Or(m[5],m[7])))}
 if m[8]!=""{b.WriteString(".dev");b.WriteString(num(m[9]))}
 if m[10]!=""{b.WriteByte('+');parts:=strings.FieldsFunc(strings.ToLower(m[10]),func(r rune)bool{return r=='.'||r=='_'||r=='-'});for i,p:=range parts{if strings.Trim(p,"0123456789")==""{parts[i]=num(p)}};b.WriteString(strings.Join(parts,"."))}
 return b.String(),true
}
func psPyVersionEq(a,b string) bool {
 x,ok:=psPyVersionKey(a);y,yes:=psPyVersionKey(b)
 if ok&&yes{return x==y};return psPyVersionTextEq(a,b)
}
func psPyLockVersionEq(a,b string)bool{
 x,ok:=psPyVersionKey(a);y,yes:=psPyVersionKey(b)
 if ok&&yes{if !strings.Contains(y,"+"){x,_,_=strings.Cut(x,"+")};return x==y}
 return psPyVersionTextEq(a,b)
}''')
# only lock semantic change committed explicitly by new immutable mode; old lock selection stays byte-for-byte.
rep('Conditional []string `json:"conditional,omitempty"` // requirements under markers that the set lacks','Conditional []string `json:"conditional,omitempty"` // requirements under markers that the set lacks\n\tVersionMatch string `json:"version_match,omitempty"` // empty: historical textual rule')
rep('fmt.Fprintf(h, "lock %s %s\\n", l.Name, l.SHA256)','fmt.Fprintf(h, "lock %s %s\\n", l.Name, l.SHA256)\n\t\tif l.VersionMatch!=""{fmt.Fprintf(h,"lock-version-match %s %s\\n",l.Name,l.VersionMatch)}')
rep('if psRoot(h.Content, h.Locks) != h.Root {','for _,l:=range h.Locks{if l.VersionMatch!=""&&(l.VersionMatch!="pep440-v1"||l.Ecosystem!="pypi"){return nil,psConflict("unknown lock version matching %q",l.VersionMatch)}}\n\tif psRoot(h.Content, h.Locks) != h.Root {')
rep('marker             string   // pypi: an environment marker','marker             string   // pypi: an environment marker\n\tpep440 bool\n\tarbitrary bool')
rep('func psParseLock(data []byte, eco string) (string, []psNeed, int, error) {','func psParseLock(data []byte, eco string) (string, []psNeed, int,error){return psParseLockMode(data,eco,true)}\nfunc psParseLockMode(data []byte, eco string,pep440 bool)(string,[]psNeed,int,error){')
rep('name, ver, ok := strings.Cut(req, "===")\n\t\t\tif !ok {','name, ver, ok := strings.Cut(req, "===")\n\t\t\tn.arbitrary=ok; n.pep440=pep440\n\t\t\tif !ok {')
rep('if !ok || len(n.hashes) == 0 || strings.ContainsAny(ver, "*,<>!~ ") || !psPyNameOK(n.name) || !psPyVersionOK(ver) {','badVersion := strings.ContainsAny(ver,"*,<>~ ")\n\t\t\tif strings.Contains(ver,"!"){_,valid:=psPyVersionKey(ver);badVersion=badVersion||!pep440||!valid}\n\t\t\tif !ok || len(n.hashes) == 0 || badVersion || !psPyNameOK(n.name) || !psPyVersionOK(ver) {')
rep('if seen[n.String()+n.marker] {\n\t\t\t\tcontinue\n\t\t\t}\n\t\t\tseen[n.String()+n.marker] = true','key:=n.String()+n.marker\n\t\t\tif pep440&&n.arbitrary{key+=" ==="}\n\t\t\tif seen[key]{continue};seen[key]=true')
rep('if !psPyVersionEq(m.Version, n.version) {','equal:=psPyVersionTextEq(m.Version,n.version)\n\t\t\t\tif n.pep440&&!n.arbitrary{equal=psPyLockVersionEq(m.Version,n.version)}\n\t\t\t\tif !equal {')
# lock mode use for old copied locks; newly supplied locks marked automatically after ecosystem parsed
rep('baseKeys := map[string]bool{}','baseKeys := map[string]bool{}\n\tlockMode:=map[string]string{}')
rep('locks[l.Name], lockEco[l.Name] = b, l.Ecosystem','locks[l.Name], lockEco[l.Name] = b, l.Ecosystem\n\t\t\t\tlockMode[l.Name]=l.VersionMatch')
rep('delete(locks, n)\n\t}\n\tfor _, l := range q.Locks','delete(locks, n)\n\t\tdelete(lockMode,n)\n\t}\n\tfor _, l := range q.Locks')
rep('locks[l.Name], lockEco[l.Name] = l.Data, l.Ecosystem','locks[l.Name], lockEco[l.Name] = l.Data, l.Ecosystem\n\t\tlockMode[l.Name]="pep440-v1"')
rep('eco, l, _, err := psParseLock(data, lockEco[n])','eco, l, _, err := psParseLockMode(data, lockEco[n],lockMode[n]=="pep440-v1")')
rep('lockEco[n], needs[n] = eco, l','lockEco[n], needs[n] = eco, l\n\t\tif eco!="pypi"{delete(lockMode,n)}')
rep('Needs: paths, Conditional: cond})','Needs: paths, Conditional: cond,VersionMatch:lockMode[n]})')
rep('_, needs, _, err := psParseLock(b, l.Ecosystem)','_, needs, _, err := psParseLockMode(b,l.Ecosystem,l.VersionMatch=="pep440-v1")')
# preserve existing raw arbitrary === behavior in both modes (do not more permissively match it)
p=Path('/tmp/zs-resume/studies/2169');p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
