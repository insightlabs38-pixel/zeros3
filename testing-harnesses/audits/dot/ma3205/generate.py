from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);p=Path(__file__).resolve().parent.parent
subprocess.run([sys.executable,str(p/'ma3204/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
sub('var ma3204InventoryRows atomic.Int64','''var ma3204InventoryRows atomic.Int64
var ma3205Sized atomic.Bool
var ma3205Loads atomic.Int64''')
a=s.index('func (a *authReachCtx) load(')
b0=s.index('\nfunc (a *authReachCtx) fault',a)
q=s[a:b0].replace('r, err := a.s.authLoad(sha)','ma3205Loads.Add(1)\n\tr, err := a.s.authLoad(sha)')
s=s[:a]+q+s[b0:]
old='func (a *authReachCtx) mark(sha [32]byte, want func([]chunkRef), path map[[32]byte]bool, depth int) (int, error) {'
sub(old,old+'''
    return a.markSized(sha,want,path,depth,nil)
}

func (a *authReachCtx) markSized(sha [32]byte, want func([]chunkRef), path map[[32]byte]bool, depth int, length *int64)(int,error){''')
sub('''	path[sha] = true
	defer delete(path, sha)
	own, cerr := a.s.authOwnChunks(rec)''','''    if length!=nil&&rec.Size!=*length{return 0,errAuthMismatch}
	path[sha] = true
	defer delete(path, sha)
	own, cerr := a.s.authOwnChunks(rec)''')
a=s.index('func (s *Store) authAvailable(')
b0=s.index('type authVLoc struct',a)
q=s[a:b0]
q=q.replace('if r, lerr := s.authLoad(sha);','ma3205Loads.Add(1)\n\tif r, lerr := s.authLoad(sha);')
old='''	rec, lerr := s.authLoad(sha)
	if lerr != nil {
		return true, lerr
	}
	if rec.Size != man.TotalLength {
		return true, errAuthMismatch
	}
	if _, merr := a.mark(sha, func(c []chunkRef) { chunks = append(chunks, c...) }, map[[32]byte]bool{}, 1); merr != nil {
		return true, merr
	}'''
new='''    take:=func(c []chunkRef){chunks=append(chunks,c...)}
    if ma3205Sized.Load(){
        if _,merr:=a.markSized(sha,take,map[[32]byte]bool{},1,&man.TotalLength);merr!=nil{return true,merr}
    }else{
        ma3205Loads.Add(1)
        rec,lerr:=s.authLoad(sha)
        if lerr!=nil{return true,lerr}
        if rec.Size!=man.TotalLength{return true,errAuthMismatch}
        if _,merr:=a.mark(sha,take,map[[32]byte]bool{},1);merr!=nil{return true,merr}
    }'''
assert q.count(old)==1;q=q.replace(old,new)
b.write_text(s[:a]+q+s[b0:])
