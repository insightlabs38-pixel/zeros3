import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
def rep(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
rep('descs    []byte\n\toffsets  []int64','descs    []byte\n\toffsets16 []uint16\n offsets32 []uint32\n nonemptyMask []uint64\n nonemptyBase []uint16')
rep('x := &mumblingBitmapView{r: r, size: size, card: card, descs: make([]byte, 0, n), offsets: make([]int64, n+1)}','x := &mumblingBitmapView{r:r,size:size,card:card,descs:make([]byte,0,n)}')
a='''for i, d := range x.descs {
		x.offsets[i] = at
		size := int64(d)
		if d&32 != 0 {
			size = 32
		}
		at += size
	}
	x.offsets[n] = at
	if at != size {'''
b='''// All offsets fit the original bounded wire (at most 300000 bytes).
 width:=2
 if size>math.MaxUint16{width=4}
 nonempty:=0;for _,d:=range x.descs{if d!=0{nonempty++}}
 groups:=(n+63)/64
 directBytes:=(n+1)*width
 sparseBytes:=(nonempty+1)*width+groups*8+(groups+1)*2
 sparse:=groups>0 && sparseBytes<=directBytes*3/4
 slots:=n+1
 if sparse{x.nonemptyMask=make([]uint64,groups);x.nonemptyBase=make([]uint16,groups+1);slots=nonempty+1}
 if width==2{x.offsets16=make([]uint16,slots)}else{x.offsets32=make([]uint32,slots)}
 j:=0
 for i,d:=range x.descs{
  if at>size{return nil,fmt.Errorf("mumbling payload size")}
  if !sparse{x.setOffset(i,at)}else{
   if i%64==0{x.nonemptyBase[i/64]=uint16(j)}
   if d!=0{x.nonemptyMask[i/64]|=uint64(1)<<uint(i%64);x.setOffset(j,at);j++}
  }
  span:=int64(d);if d&32!=0{span=32};at+=span
 }
 if at!=size{return nil,fmt.Errorf("mumbling payload size")}
 if sparse{x.nonemptyBase[groups]=uint16(j);x.setOffset(j,at)}else{x.setOffset(n,at)}
 if at != size {'''
rep(a,b)
# Remove redundant final check already made before safe cast.
rep('if sparse{x.nonemptyBase[groups]=uint16(j);x.setOffset(j,at)}else{x.setOffset(n,at)}\n if at != size {\n\t\treturn nil, fmt.Errorf("mumbling payload size")\n\t}', 'if sparse{x.nonemptyBase[groups]=uint16(j);x.setOffset(j,at)}else{x.setOffset(n,at)}')
rep('func (x *mumblingBitmapView) container(i int, p *[32]byte) (int, bool, error) {\n\tif i < 0 || i >= len(x.descs) {\n\t\treturn 0, false, nil\n\t}\n\td := x.descs[i]','''func(x *mumblingBitmapView)setOffset(i int,at int64){if x.offsets16!=nil{x.offsets16[i]=uint16(at)}else{x.offsets32[i]=uint32(at)}}
func(x *mumblingBitmapView)offsetValue(i int)int64{if x.offsets16!=nil{return int64(x.offsets16[i])};return int64(x.offsets32[i])}
// The sparse directory maps a logical container to the number of nonempty
// containers preceding it, with bounded prefix + word popcount (no scan).
func(x *mumblingBitmapView)offset(i int)int64{
 j:=i
 if x.nonemptyMask!=nil{g:=i/64;j=int(x.nonemptyBase[g])+bits.OnesCount64(x.nonemptyMask[g]&((uint64(1)<<uint(i%64))-1))}
 return x.offsetValue(j)
}
func (x *mumblingBitmapView) container(i int,p *[32]byte)(int,bool,error){
 if i<0||i>=len(x.descs)||x.descs[i]==0{return 0,false,nil}
 return x.containerAt(i,x.offset(i),p)
}
func(x *mumblingBitmapView)containerAt(i int,at int64,p *[32]byte)(int,bool,error){
 d:=x.descs[i]''')
rep('mumblingRead(x.r, x.size, x.offsets[i], p[:n])','mumblingRead(x.r, x.size, at, p[:n])')
rep('func (x *mumblingBitmapView) validate(ctx context.Context) error {\n\tvar b [32]byte\n\ttotal := 0','func (x *mumblingBitmapView) validate(ctx context.Context) error {\n var b [32]byte\n total:=0\n at:=x.offsetValue(0)')
rep('n, d, e := x.container(i, &b)\n\t\tif e != nil {','n,d,e:=x.containerAt(i,at,&b)\n at+=int64(n)\n if e!=nil{')
rep('if total != x.card {\n\t\treturn fmt.Errorf("mumbling cardinality")','if total != x.card || at!=x.size {\n\t\treturn fmt.Errorf("mumbling cardinality")')
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
