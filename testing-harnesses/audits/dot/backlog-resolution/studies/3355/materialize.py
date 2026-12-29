import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
def one(a,b):
 global s
 if s.count(a)!=1:raise RuntimeError((a,s.count(a)))
 s=s.replace(a,b,1)
one('b, e := a.blockAt(int64(i))\n\tif e != nil {\n\t\treturn nil, e\n\t}\n\tn := int(b.rows * a.spec.Dimension)','b, e := a.blockAt(int64(i))\n if e!=nil{return nil,e};return a.readBlockDesc(b)\n}\nfunc(a *VectorPlaneArchive) readBlockDesc(b vectorPlaneBlock)([]byte,error){\n n := int(b.rows * a.spec.Dimension)')
one('func (a *VectorPlaneArchive) highBytes(i int) ([]byte, error) {\n\tb := a.blocks[i]','func (a *VectorPlaneArchive) highBytes(b vectorPlaneBlock) ([]byte, error) {')
one('func (a *VectorPlaneArchive) blockWithHigh(i int, h []byte) ([]byte, error) {\n\tb := a.blocks[i]\n\tif b.high == 0 || h == nil {\n\t\treturn a.readBlock(i)','func (a *VectorPlaneArchive) blockWithHigh(b vectorPlaneBlock, h []byte) ([]byte, error) {\n if b.high==0||h==nil{return a.readBlockDesc(b)')
one('type vectorPlanePlan struct {','type vectorPlanePlan struct {\n desc vectorPlaneBlock')
one('plans := make([]vectorPlanePlan, len(a.blocks))\n\tusePlan := int64(len(a.blocks)) <= l.MaxPlanStates/int64(len(qs))\n\tfor g, b := range a.blocks {\n\t\tplans[g].block = g\n\t\tif !usePlan {\n\t\t\tcontinue\n\t\t}','nb:=int(a.blockCount());usePlan:=int64(nb)<=l.MaxPlanStates/int64(len(qs));var plans []vectorPlanePlan\n if usePlan{plans=make([]vectorPlanePlan,nb)}\n for g:=range plans{b,e:=a.blockAt(int64(g));if e!=nil{return fail(e)};plans[g].block=g;plans[g].desc=b')
one('h, e := a.highBytes(g)','h, e := a.highBytes(b)')
one('for _, p := range plans {','for i:=0;i<nb;i++{var p vectorPlanePlan;if usePlan{p=plans[i]}else{b,e:=a.blockAt(int64(i));if e!=nil{return fail(e)};p=vectorPlanePlan{block:i,desc:b}}')
one('raw, e := a.blockWithHigh(p.block, p.high)','raw, e := a.blockWithHigh(p.desc, p.high)')
one('n := a.blocks[p.block].rows','n := p.desc.rows')
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
