import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
def once(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b,1)
once('type LMDB09LogicalDB struct{Name string;Count,LogicalBytes uint64;SHA [32]byte}', 'type LMDB09LogicalDB struct{Name string;Primary bool;Count,LogicalBytes uint64;SHA [32]byte}')
once('digest:=func(name string,desc LMDB09DB)(LMDB09LogicalDB,error){v:=LMDB09LogicalDB{Name:name};h:=sha256.New();e:=walk(desc,name,0,func(k,p []byte,f uint16)error{if name=="main"&&f&2!=0','digest:=func(name string,primary bool,desc LMDB09DB)(LMDB09LogicalDB,error){v:=LMDB09LogicalDB{Name:name,Primary:primary};h:=sha256.New();mode:="named";if primary{mode="main"};e:=walk(desc,mode,0,func(k,p []byte,f uint16)error{if primary&&f&2!=0')
once('main,e:=digest("main",current.Main)','main,e:=digest("main",true,current.Main)')
once('v,e:=digest(name,named[name])','v,e:=digest(name,false,named[name])')
once('dbs:map[string]LMDB09DB{"main":d.Metas[d.Current].Main}','dbs:make(map[string]LMDB09DB,len(d.Named))')
once('if flags&2!=0{return 0,fmt.Errorf("LMDB lookup: reverse-key comparator unqualified")}', 'if flags&2!=0{for i:=1;i<=min(len(a),len(b));i++{x,y:=a[len(a)-i],b[len(b)-i];if x<y{return -1,nil};if x>y{return 1,nil}};if len(a)<len(b){return -1,nil};if len(a)>len(b){return 1,nil};return 0,nil}')
once('func(v *LMDB09LookupView)ReadPoint(ctx context.Context,name string,key []byte,maxPhysical,maxOutput int64,maxValues,maxDepth int)(LMDB09PointReceipt,error){','''// ReadPoint retains the conventional primary alias "main" for existing callers.
func(v *LMDB09LookupView)ReadPoint(ctx context.Context,name string,key []byte,maxPhysical,maxOutput int64,maxValues,maxDepth int)(LMDB09PointReceipt,error){
 return v.lmdb09ReadDatabasePoint(ctx,name,name=="main",key,maxPhysical,maxOutput,maxValues,maxDepth)
}
// ReadNamedPoint explicitly selects a catalog entry, including a database named main.
func(v *LMDB09LookupView)ReadNamedPoint(ctx context.Context,name string,key []byte,maxPhysical,maxOutput int64,maxValues,maxDepth int)(LMDB09PointReceipt,error){
 return v.lmdb09ReadDatabasePoint(ctx,name,false,key,maxPhysical,maxOutput,maxValues,maxDepth)
}
func(v *LMDB09LookupView)lmdb09ReadDatabasePoint(ctx context.Context,name string,primary bool,key []byte,maxPhysical,maxOutput int64,maxValues,maxDepth int)(LMDB09PointReceipt,error){''')
once('desc,ok:=v.dbs[name];if !ok{return bad("database selection")}', 'desc,ok:=v.dbs[name];if primary{desc,ok=v.directory.Metas[v.directory.Current].Main,true};if !ok{return bad("database selection")}')
once('a.flags&2!=0&&a.flags&4==0&&name=="main"','a.flags&2!=0&&a.flags&4==0&&primary')
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
if '--extract' in sys.argv:p.write_text(s)
