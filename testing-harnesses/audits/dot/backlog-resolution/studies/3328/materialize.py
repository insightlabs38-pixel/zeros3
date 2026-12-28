import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent
old=pathlib.Path(sys.argv[1]).read_text();s=old
def one(a,b):
 global s
 if s.count(a)!=1: raise RuntimeError((a,s.count(a)))
 s=s.replace(a,b,1)
one('decimalMax *big.Int','decimalMax *big.Int\n decimalScale int') if 'decimalMax *big.Int' in s and 'decimalMax *big.Int' in s[s.index('type pqFiniteElement struct'):s.index('type pqFiniteColumn struct')] else one('decimalMax  *big.Int','decimalMax  *big.Int\n decimalScale int')
one('x.decimalMax = new(big.Int).Exp','x.decimalScale=int(scale)\n x.decimalMax = new(big.Int).Exp')
sig='func (s *Store) InspectParquetFiniteVectors(ctx context.Context, src ComposeSource, paths [][]string, groups []int, l ParquetFiniteVectorLimits) (ParquetFiniteVectorReceipt, error) {'
one(sig,sig+'\n return s.inspectParquetFiniteVectors(ctx,src,paths,groups,l,nil)\n}\nfunc (s *Store) inspectParquetFiniteVectors(ctx context.Context, src ComposeSource, paths [][]string, groups []int, l ParquetFiniteVectorLimits,hooks *pqFiniteVectorHooks) (ParquetFiniteVectorReceipt, error) {')
one('res := ParquetFiniteVectorColumn{Path: c.path, Dimension: c.dim, ElementType: c.elem.name}', 'res := ParquetFiniteVectorColumn{Path: c.path, Dimension: c.dim, ElementType: c.elem.name}\n if hooks!=nil {if e:=hooks.column(c);e!=nil{return fail(e)}}')
one('res.Values = append(res.Values, v)','if hooks==nil {res.Values = append(res.Values, v)}')
one('v.SHA256 = hex.EncodeToString(h.Sum(nil))','if hooks==nil{v.SHA256 = hex.EncodeToString(h.Sum(nil))}else{hooks.finish(v)}')
one('active = true\n\t\t\t\t\tcount = 0','active = true\n\t\t\t\t\tcount = 0\n if hooks!=nil{hooks.start(v)}')
one('count++\n\t\t\t\th.Write(b)','if hooks!=nil{if e:=hooks.element(count,b);e!=nil{return e}}else{h.Write(b)}\n count++')
s+='\n'+p.joinpath('query.go.txt').read_text()
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
