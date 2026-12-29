import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
def rep(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
rep('card     int\n\tverified bool\n}', 'card     int\n\tverified bool\n\trankPrefix []uint32\n}')
rep('func (x *mumblingBitmapView) validate(ctx context.Context) error {\n\tvar b [32]byte\n\ttotal := 0\n\tfor i := range x.descs {','''func (x *mumblingBitmapView) validate(ctx context.Context) error {
 var b [32]byte
 total := 0
 prefix:=make([]uint32,(len(x.descs)+mumblingRankStride-1)/mumblingRankStride+1)
 for i := range x.descs {
  if i%mumblingRankStride==0{prefix[i/mumblingRankStride]=uint32(total)}''')
rep('x.verified = true\n\treturn nil\n}\nfunc (x *mumblingBitmapView) contains','prefix[len(prefix)-1]=uint32(total)\n x.rankPrefix=prefix\n x.verified = true\n\treturn nil\n}\nfunc (x *mumblingBitmapView) contains')
s+='\n'+p.joinpath('rank.go.txt').read_text()
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
