from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i,j=s.index("func (s *Store) looseList("),s.index("func looseShardName(")
w=s[i:j]
def sub(a,b):
    global w
    assert w.count(a)==1,a
    w=w.replace(a,b,1)
sub('root := filepath.Join(s.root, "chunks")','''root := filepath.Join(s.root, "chunks")
	fast := ma2978FastPaths.Load() && (s.chunksDir=="" || s.chunksDir==root)''')
sub('''	shard := func(aa int, dir string) error {
		bbs, err :=''', '''	shard := func(aa int, dir string) error {
		var top string
		if fast {top=filepath.Base(dir)}
		bbs, err :=''')
sub('''				path := filepath.Join(sub, e.Name())
				if e.IsDir() {
					if err := walk(aa, path); err != nil {
						return err
					}
					continue
				}
				sum, ok := hexDigest(e.Name())
				if !ok {
					continue
				}
				if path != s.chunkPath(sum) {
					putOdd(aa, path, sum)
					continue
				}''','''				name:=e.Name()
				if e.IsDir() {
					if err := walk(aa, filepath.Join(sub,name)); err != nil {
						return err
					}
					continue
				}
				sum, ok := hexDigest(name)
				if !ok {
					continue
				}
				if fast {
					if name[:2]!=top || name[2:4]!=b.Name() {
						putOdd(aa, filepath.Join(sub,name), sum)
						continue
					}
				} else {
					path:=filepath.Join(sub,name)
					if path!=s.chunkPath(sum) {
						putOdd(aa,path,sum)
						continue
					}
				}''')
Path(sys.argv[2]).write_text(s[:i]+"var ma2978FastPaths atomic.Bool\n\n"+w+s[j:])
