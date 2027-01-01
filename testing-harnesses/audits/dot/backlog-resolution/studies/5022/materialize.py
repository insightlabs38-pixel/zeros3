import pathlib,sys,difflib,subprocess
old=pathlib.Path(sys.argv[1]).read_text()
a=old.index('func (h *FileTreeFile) finish(want string, a FileTreeAttr) error {');z=old.index('\n}\n',a)+2
body=old[a:z];assert body.count('make([]byte, 1<<20)')==1
newbody=body.replace('make([]byte, 1<<20)','make([]byte, min(1<<20, max(int64(1), i.Size)))')
s=old[:a]+newbody+old[z:]
p=pathlib.Path(__file__).parent
(p/'native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
helper='package main\nimport("crypto/sha256";"fmt";"io")\n'+body.replace('finish(want string','finishStock5022(want string')+'\n'
(p/'stock_oracle_test.go').write_bytes(subprocess.run(['gofmt'],input=helper.encode(),stdout=subprocess.PIPE,check=True).stdout)
