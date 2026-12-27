from pathlib import Path
import hashlib
p=Path('/tmp/zs-resume/studies/2113/final/zeros3.go');s=p.read_text();assert hashlib.sha256(s.encode()).hexdigest()=='7b487e42ac76c415855f9837753b64b444fdca5d1bbdc02a2d60481f7537c2f3'
a=s.index('func (s *Store) DatasetTree(');b=s.index('func runDatasetTree(',a);f=s[a:b]
g=f
old='''sources := map[string]ComposeSource{}'''
assert g.count(old)==1;g=g.replace(old,'''// A retained directory path cannot become a file: paths contains the
    // complete immutable catalog before any tree is staged.
    checkedDirs:=map[string]bool{}
    sources := map[string]ComposeSource{}''')
old='''for q := path.Dir(r.key); q != "."; q = path.Dir(q) {
			if paths[q] {
				return nil, fmt.Errorf("catalog: %q is both file and directory", q)
			}
		}'''
new='''for q:=path.Dir(r.key);q!="."&&!checkedDirs[q];q=path.Dir(q){
        if paths[q]{return nil,fmt.Errorf("catalog: %q is both file and directory",q)}
        checkedDirs[q]=true
    }'''
assert g.count(old)==1;g=g.replace(old,new)
old='''transferred = true
	for _, r := range refs {'''
new='''transferred = true
    // This is a new tree; nothing in the plan removes a directory.
    createdDirs:=map[string]bool{}
    for _, r := range refs {'''
assert g.count(old)==1;g=g.replace(old,new)
old='''if dir := path.Dir(r.key); dir != "." {
			if err := t.MkdirAll(dir, 0755); err != nil {
				return nil, err
			}
		}'''
new='''if dir:=path.Dir(r.key);dir!="."&&!createdDirs[dir]{
        if err:=t.MkdirAll(dir,0755);err!=nil{return nil,err}
        createdDirs[dir]=true
    }'''
assert g.count(old)==1;g=g.replace(old,new)
d=Path(__file__).parent;(d/'candidate.go').write_text(s[:a]+g+s[b:]);(d/'stock_oracle_test.go').write_text('package main\nimport("context";"errors";"fmt";"math";"path";"encoding/hex")\n'+f.replace('func (s *Store) DatasetTree(', 'func (s *Store) stockDatasetTree2159(',1))
