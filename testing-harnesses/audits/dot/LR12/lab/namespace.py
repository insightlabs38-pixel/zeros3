from pathlib import Path
s=Path('lr12_test.go').read_text()
run=s[s.index('func lr12Roster'):s.index('\ntype lr12Env')].replace('func lr12Roster','func lr12NamespaceRoster')
key='if h.Size > left {'
assert run.count(key)==1
run=run.replace(key,'''_, path, found := strings.Cut(h.Name, "/")
		if !found || sha256.Sum256([]byte(path))[0]&7 != 3 {
			continue
		}
		'''+key)
Path('namespace_test.go').write_text('''package main
import("archive/tar";"compress/gzip";"crypto/sha256";"fmt";"io";"os";"path/filepath";"strings";"testing")
'''+run+'''
func TestLR12NamespaceSensitivity(t *testing.T) {
	for _, x := range [][3]string{{"go","go-0","go-1"},{"kubernetes","kube-0","kube-1"},{"cpython","python-0","python-1"},{"unrelated","go-0","python-1"}} {
		old := lr12NamespaceRoster(t,x[1],nil)
		new := lr12NamespaceRoster(t,x[2],nil)
		basis := lr12MakeIndex(old)
		matched := 0
		for _,r:=range new { if basis.pos[r]!=0 {matched++} }
		fmt.Printf("NAMESPACE,%s,%d,%d,%d,%d,%d,%d,%d\\n",x[0],len(old),len(new),matched,lr12All(t,lr12JSON,new,nil),lr12All(t,lr12Gzip,new,nil),lr12All(t,lr12Raw,new,nil),lr12All(t,lr12Basis,new,basis))
	}
}
''')
