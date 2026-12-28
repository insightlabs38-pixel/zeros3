import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
def one(a,b):
 global s
 if s.count(a)!=1:raise RuntimeError((a,s.count(a)))
 s=s.replace(a,b,1)
one('type VectorPlaneArchive struct {','type VectorPlaneArchive struct {\n nblocks int64\n pages []vectorPlanePage\n pageMu sync.Mutex\n pageCacheIndex int64\n pageCache []vectorPlaneBlock')
one('if e := vectorPlaneWrite(w, make([]byte, vectorPlaneHeader+int(dirBytes))); e != nil {\n\t\treturn fail(e)\n\t}\n\tdir := make([]byte, 0, int(dirBytes))\n\tpos := int64(vectorPlaneHeader) + dirBytes','pageRows,topBytes:=vectorPlanePageLayout(nb,dirBytes,l)\n pos:=int64(vectorPlaneHeader)+dirBytes+topBytes\n if _,e:=w.Seek(pos,io.SeekStart);e!=nil{return fail(e)}\n dir:=make([]byte,0,int(dirBytes))')
one('copy(header, vectorPlaneMagic[:])','copy(header, vectorPlaneMagic[:]);if pageRows!=0{copy(header,vectorPlaneMagicPaged[:]);binary.LittleEndian.PutUint16(header[37:39],uint16(pageRows))}')
one('ds := sha256.Sum256(dir)','var top []byte;ds:=sha256.Sum256(dir);if pageRows!=0{top=vectorPlaneBuildTop(dir,nb,topBytes);ds=sha256.Sum256(top)}')
one('if e := vectorPlaneWrite(w, dir); e != nil {','if e:=vectorPlaneWrite(w,top);e!=nil{return fail(e)}\n if e := vectorPlaneWrite(w, dir); e != nil {')
start=s.index('func OpenVectorPlaneArchive(');end=s.index('func (a *VectorPlaneArchive) Receipt()',start)
s=s[:start]+p.joinpath('paged-open.go.txt').read_text()+'\n'+s[end:]
one('b := a.blocks[i]\n\tn := int(b.rows * a.spec.Dimension)','b,e:=a.blockAt(int64(i));if e!=nil{return nil,e}\n n := int(b.rows * a.spec.Dimension)')
one('k := min(n, a.blocks[g].rows-at)','d,e:=a.blockAt(g);if e!=nil{return e};k := min(n, d.rows-at)')
one('func (a *VectorPlaneArchive) Verify(ctx context.Context, expected *[32]byte) error {','func (a *VectorPlaneArchive) Verify(ctx context.Context, expected *[32]byte) error {\n a.pageMu.Lock();a.pageCacheIndex=-1;a.pageCache=nil;a.pageMu.Unlock()')
# Existing flat layout remains byte readable and only paged rows chosen by writer.
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
