import pathlib,sys
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
def replace(a,b):
 global s
 assert s.count(a)==1,a[:80]
 s=s.replace(a,b)
replace('Trees []BtrfsPhysicalTree}', 'Trees []BtrfsPhysicalTree;rootItems []BtrfsPhysicalItem}')
sig='func BuildBtrfsPhysicalDirectory(ctx context.Context,r io.ReaderAt,size int64,expected [32]byte,maxSource,maxMeta int64,maxChunks,maxNodes,maxItems,maxDepth int)(*BtrfsPhysicalDirectory,error){'
replace(sig,sig+'return buildBtrfsPhysicalDirectory(ctx,r,size,expected,maxSource,maxMeta,maxChunks,maxNodes,maxItems,maxDepth,0)}\nfunc buildBtrfsPhysicalDirectory(ctx context.Context,r io.ReaderAt,size int64,expected [32]byte,maxSource,maxMeta int64,maxChunks,maxNodes,maxItems,maxDepth,rootBudget int)(*BtrfsPhysicalDirectory,error){allRoots:=rootBudget>0;')
replace('d.RootNodes=rt.Nodes;roots:=map[uint64]BtrfsPhysicalRoot{}','d.RootNodes=rt.Nodes;if allRoots{d.rootItems=rt.Items};roots:=map[uint64]BtrfsPhysicalRoot{};owners:=[]uint64{5,7}')
replace('if x.Key.Type!=132||x.Key.Object!=5&&x.Key.Object!=7{continue};z:=x.Data;', 'if x.Key.Type!=132||x.Key.Object!=5&&x.Key.Object!=7&&!(allRoots&&x.Key.Object>=256&&x.Key.Object<=math.MaxUint64-255){continue};z:=x.Data;if allRoots&&x.Key.Object>=256{if x.Key.Offset!=0||len(z)<439{return fail("subvolume item profile")};if u32(z[216:])==0{continue};if len(owners)-1>=rootBudget{return fail("subvolume root budget")};owners=append(owners,x.Key.Object)};')
replace('for _,owner:=range []uint64{5,7}{root,ok:=roots[owner]', 'for _,owner:=range owners{root,ok:=roots[owner]')
s+='\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()+'\n'
p.write_text(s)
