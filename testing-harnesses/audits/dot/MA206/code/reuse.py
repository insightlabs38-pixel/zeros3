from pathlib import Path
import sys
p=Path(sys.argv[1]);mode=sys.argv[2];s=p.read_text()
if mode in ('keypath','both'):
 a=s.index('func (c *rgPlanCache) key(');b=s.index('// rgPlanCacheRank',a);f=s[a:b]
 f=f.replace('copy(k[:], h.Sum(nil))','h.Sum(k[:0])',1)
 f=f.replace('return filepath.Join(c.dir, string(rune(kind))+hex.EncodeToString(k[:]))','''	if kind>=128{return filepath.Join(c.dir,string(rune(kind))+hex.EncodeToString(k[:]))}
	var base [65]byte
	base[0]=kind
	hex.Encode(base[1:],k[:])
	return filepath.Join(c.dir,string(base[:]))''',1)
 assert f!=s[a:b];s=s[:a]+f+s[b:]
 a=s.index('func (c *rgPlanCache) put(');b=s.index('// touch marks',a)
 f=s[a:b].replace('''	if err == nil {
		err = os.Rename(f.Name(), c.path(kind, k))
	}''','''	path:=c.path(kind,k)
	if err == nil {
		err = os.Rename(f.Name(), path)
	}''',1).replace('c.use(c.path(kind, k))','c.use(path)',1)
 assert f!=s[a:b];s=s[:a]+f+s[b:]
if mode in ('scan','both'):
 a=s.index('func (c *rgPlanCache) scan(');b=s.index('// room charges',a)
 f=s[a:b].replace('''	ents, err := os.ReadDir(c.dir)
	if err != nil {
		return
	}''','''	dir,err:=os.Open(c.dir)
	if err!=nil{return}
	// Recency and basename are sorted together below. Avoid the eager
	// filename sort of os.ReadDir before reading the file metadata.
	ents,err:=dir.ReadDir(-1)
	dir.Close()
	if err!=nil{return}''',1)
 assert f!=s[a:b];s=s[:a]+f+s[b:]
p.write_text(s)
