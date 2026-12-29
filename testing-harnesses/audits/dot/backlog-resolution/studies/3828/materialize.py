import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
def rep(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
rep('descs    []byte\n\toffsets  []int64','descs    []byte\n\toffsets  []uint32\n\tstride int')
rep('x := &mumblingBitmapView{r: r, size: size, card: card, descs: make([]byte, 0, n), offsets: make([]int64, n+1)}','''stride:=1
 if n>512{stride=32}
 x := &mumblingBitmapView{r: r, size: size, card: card, descs: make([]byte, 0, n), offsets: make([]uint32,(n+stride-1)/stride+1),stride:stride}''')
rep('x.offsets[i] = at\n\t\tsize := int64(d)','if i%x.stride==0{x.offsets[i/x.stride]=uint32(at)}\n\t\tsize := int64(d)')
rep('x.offsets[n] = at\n\tif at != size','x.offsets[len(x.offsets)-1]=uint32(at)\n\tif at != size')
rep('func (x *mumblingBitmapView) container(i int, p *[32]byte) (int, bool, error) {\n\tif i < 0 || i >= len(x.descs) {\n\t\treturn 0, false, nil\n\t}\n\td := x.descs[i]','''// The wire size is bounded to 300000, so each checkpoint offset fits uint32.
func (x *mumblingBitmapView) offset(i int)int64{
 group:=i/x.stride;at:=int64(x.offsets[group])
 for j:=group*x.stride;j<i;j++{d:=x.descs[j];if d&32!=0{at+=32}else{at+=int64(d)}}
 return at
}
func (x *mumblingBitmapView) container(i int, p *[32]byte) (int, bool, error) {
 if i<0||i>=len(x.descs)||x.descs[i]==0{return 0,false,nil}
 return x.containerAt(i,x.offset(i),p)
}
func (x *mumblingBitmapView) containerAt(i int,at int64,p *[32]byte)(int,bool,error){
 d:=x.descs[i]''')
rep('mumblingRead(x.r, x.size, x.offsets[i], p[:n])','mumblingRead(x.r, x.size, at, p[:n])')
rep('func (x *mumblingBitmapView) validate(ctx context.Context) error {\n\tvar b [32]byte\n\ttotal := 0','func (x *mumblingBitmapView) validate(ctx context.Context) error {\n var b [32]byte\n total:=0\n at:=int64(x.offsets[0])')
rep('n, d, e := x.container(i, &b)\n\t\tif e != nil {','n,d,e:=x.containerAt(i,at,&b)\n at+=int64(n)\n if e!=nil{')
rep('if total != x.card {\n\t\treturn fmt.Errorf("mumbling cardinality")','if total != x.card || at!=x.size {\n\t\treturn fmt.Errorf("mumbling cardinality")')
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
