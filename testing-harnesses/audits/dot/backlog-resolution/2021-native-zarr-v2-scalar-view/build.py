from pathlib import Path
import difflib,subprocess
d=Path(__file__).parent;s=Path('/tmp/zs-resume/studies/2009/final/zeros3.go').read_text();o=s
def rep(a,b):
 global o
 assert o.count(a)==1,(a,o.count(a));o=o.replace(a,b,1)
a='func (s *Store) ZarrView(ctx context.Context, tree string, gen uint64, prefix string, lo, hi []int64, dest string) (ZarrViewResult, error) {'
rep(a,(d/'scalar-core.txt').read_text()+'\n'+a)
rep('l.NodeType != "array" || n == 0 ||','l.NodeType != "array" ||')
rep('l.Key.Name != "default" ||','(l.Key.Name != "default" && l.Key.Name != "v2") ||')
rep('start, end := make([]int64, n), make([]int64, n)','if n==0{if l.Shape==nil||g==nil{return res,fmt.Errorf("Zarr scalar shape and grid must be explicit empty arrays")};return s.zarrScalarView(ctx,r,tree,prefix,dest,l,b)}\nstart, end := make([]int64, n), make([]int64, n)')
# Existing slash traversal accepts only physical selected coordinate names; v2 root has zarr.json beside coordinate dirs.
a='for _, i := range rows {\n\t\t\tx, e := strconv.ParseInt(i.Path, 10, 64)'
rep(a,'for _,i:=range rows{\nif axis==0&&l.Key.Name=="v2"&&i.Path=="zarr.json"{continue}\n x,e:=strconv.ParseInt(i.Path,10,64)')
a='if !strings.HasPrefix(entry.Path, "c.") {\n\t\t\t\tcontinue\n\t\t\t}\n\t\t\tq := strings.Split(entry.Path[2:], ".")'
rep(a,'name:=entry.Path;if l.Key.Name=="default"{if !strings.HasPrefix(name,"c."){continue};name=name[2:]}else if name=="zarr.json"{continue}\nq:=strings.Split(name,".")')
rep('selected = append(selected, point{path.Join(prefix, entry.Path), "c." + strings.Join(q, "."), entry.Size})','key:=strings.Join(q,".");if l.Key.Name=="default"{key="c."+key};selected=append(selected,point{path.Join(prefix,entry.Path),key,entry.Size})')
rep('} else if e = visit(path.Join(prefix, "c"), "c", 0); e != nil {\n\t\treturn res, e\n\t}', '}else{a,b:=path.Join(prefix,"c"),"c";if l.Key.Name=="v2"{a,b=prefix,""};if e=visit(a,b,0);e!=nil{return res,e}}')
rep('parse := func(s string) []int64 {\n\t\tvar v []int64','parse := func(s string) []int64 {\nif s=="[]"{return nil}\nvar v []int64')
o=subprocess.run(['gofmt'],input=o,text=True,capture_output=True,check=True).stdout
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),o.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
