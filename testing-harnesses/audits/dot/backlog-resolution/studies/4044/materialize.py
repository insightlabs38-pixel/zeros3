import pathlib,sys,difflib,subprocess
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
a=s.index('func newProjectionTree(');b=s.index('func (t *projectionTree) root()',a);f=s[a:b]
needle='''\tfor level := namespaceProjectionDepth - 1; level >= 0; level-- {
\t\tdown := t.levels[level+1]
\t\tfor n := range t.levels[level] {
\t\t\tt.levels[level][n] = projectionBranch(level, (*[namespaceProjectionWidth][32]byte)(down[n*namespaceProjectionWidth:]))
\t\t}
\t}''';assert f.count(needle)==1
replacement='''\t// Sparse initial scopes leave the same dense zero-valued levels in place,
\t// but need only hash parents with verified nonempty child leaves. A sorted
\t// list shrinks in place through each level; dense construction stays stock.
\tif len(t.leaves) <= 256 {
\t\tvar active [256]int
\t\tids := active[:0]
\t\tfor n := range t.leaves { ids = append(ids, n) }
\t\tslices.Sort(ids)
\t\tfor level := namespaceProjectionDepth - 1; level >= 0; level-- {
\t\t\tdown := t.levels[level+1]
\t\t\tparents := ids[:0]
\t\t\tprev := -1
\t\t\tfor _, n := range ids {
\t\t\t\tparent := n / namespaceProjectionWidth
\t\t\t\tif parent == prev { continue }
\t\t\t\tt.levels[level][parent] = projectionBranch(level, (*[namespaceProjectionWidth][32]byte)(down[parent*namespaceProjectionWidth:]))
\t\t\t\tparents = append(parents, parent); prev = parent
\t\t\t}
\t\t\tids = parents
\t\t}
\t} else {
'''+needle+'''\n\t}'''
f=f.replace(needle,replacement);f=subprocess.check_output(['gofmt'],input=('package main\n'+f).encode()).decode().split('package main\n',1)[1].strip('\n')+'\n\n';s=s[:a]+f+s[b:];pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
