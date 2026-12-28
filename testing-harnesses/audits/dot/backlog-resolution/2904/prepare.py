import pathlib,sys,difflib,subprocess
from hashlib import sha256
base=pathlib.Path(sys.argv[1]);study=pathlib.Path(sys.argv[2])
raw=base.read_text();s=raw
def one(a,b):
 global s
 n=s.count(a)
 if n!=1:raise RuntimeError(f'expected one anchor, got {n}: {a[:130]}')
 s=s.replace(a,b,1)
one('|| k == repKindSource\n}', '|| k == repKindSource || k == repKindCRAMRANS\n}')
one('case repKindSource:\n\t\treturn repSourceDecoder{}, true','case repKindSource:\n\t\treturn repSourceDecoder{}, true\n\tcase repKindCRAMRANS:\n\t\treturn cramRANSRepDecoder{}, true')
one('case repAnalyzeELF:\n\t\treturn b.encodeELFSections(src, size)','case repAnalyzeELF:\n\t\treturn b.encodeELFSections(src, size)\n\tcase repAnalyzeCRAM:\n\t\treturn b.encodeCRAMRANS(src, size)')
one('case bytes.HasPrefix(hd, []byte("PAR1")):\n\t\treturn repKindParquet, true','case bytes.HasPrefix(hd, []byte("PAR1")):\n\t\treturn repKindParquet, true\n\tcase len(hd) >= 6 && bytes.HasPrefix(hd, []byte("CRAM")) && hd[4] == 3 && hd[5] <= 1:\n\t\treturn repAnalyzeCRAM, true')
one('case repKindGzip, repKindZstd, repKindSource:\n\t\tsk, err := repSeekerOf(c)','case repKindCRAMRANS:\n\t\treturn func(w io.Writer) error { return cramRANSRepRange(c, off, n, w) }, nil\n\tcase repKindGzip, repKindZstd, repKindSource:\n\t\tsk, err := repSeekerOf(c)')
one('repKindSplice: "splice", repKindSource: "source"}','repKindSplice: "splice", repKindSource: "source", repKindCRAMRANS: "codec", repAnalyzeCRAM: "cram"}')
one('if kind == repKindGzip || kind == repKindZstd {\n\t\t\tif !codecs {','if kind == repAnalyzeCRAM && !codecs {\n\t\t\tcontinue\n\t\t}\n\t\tif kind == repKindGzip || kind == repKindZstd {\n\t\t\tif !codecs {')
one('parquetExtFeature, sourceFeature},','parquetExtFeature, sourceFeature, cramRANSFeature},')
one('x != sourceFeature && x != manifestBinFeature','x != sourceFeature && x != cramRANSFeature && x != manifestBinFeature')
one('source            bool // DF133: a declared source','source            bool // DF133: a declared source\n\tcramRANS         bool // exact CRAM rANS4x8 primitive')
one('need.source = need.source || obj.Kind == repKindSource','need.source = need.source || obj.Kind == repKindSource\n\t\tneed.cramRANS = need.cramRANS || obj.Kind == repKindCRAMRANS')
one('if need.source {\n\t\t\t\taddFeature(sourceFeature)\n\t\t\t}', 'if need.source {\n\t\t\t\taddFeature(sourceFeature)\n\t\t\t}\n\t\t\tif need.cramRANS {\n\t\t\t\taddFeature(cramRANSFeature)\n\t\t\t}')
one('{need.pqExt, parquetExtFeature}, {need.source, sourceFeature}}','{need.pqExt, parquetExtFeature}, {need.source, sourceFeature}, {need.cramRANS, cramRANSFeature}}')
# Preserve existing helper signatures. New common requirements walk returns
# floor and capability flag in one traversal, no mutation of immutable roots.
one('func repFloorOf(env *repEnv, reach *repReach) (int, error) {\n\tfloor := storeFormatVersionRepresentations', '''type repPublicationReq struct {
 floor int
 cramRANS bool
}
func repFloorOf(env *repEnv, reach *repReach) (int, error) {
 req, err := repRequirementsOf(env, reach)
 return req.floor, err
}
func repRequirementsOf(env *repEnv, reach *repReach) (repPublicationReq, error) {
 var req repPublicationReq
 floor := storeFormatVersionRepresentations''')
a=s.index('func repRequirementsOf(');z=s.index('\n// ---- Mechanically extracted structured codec cores',a);f=s[a:z]
f=f.replace('return 0, err','return req, err').replace('return 0, fmt.Errorf','return req, fmt.Errorf')
f=f.replace('case repKindModel:', 'case repKindCRAMRANS:\n\t\t\treq.cramRANS = true\n\t\tcase repKindModel:')
f=f.replace('return floor, nil','req.floor = floor\n\treturn req, nil')
s=s[:a]+f+s[z:]
one('func (s *Store) repPublicationFloor(r *repRoot) (int, error) {\n\tsrc := s.newRepSource', '''func (s *Store) repPublicationFloor(r *repRoot) (int, error) {
 req, err := s.repPublicationRequirements(r)
 return req.floor, err
}
func (s *Store) repPublicationRequirements(r *repRoot) (repPublicationReq, error) {
 src := s.newRepSource''')
a=s.index('func (s *Store) repPublicationRequirements(');z=s.index('\n// repRootReplay',a);f=s[a:z].replace('return 0, err','return repPublicationReq{}, err').replace('return repFloorOf(env, reach)','return repRequirementsOf(env, reach)');s=s[:a]+f+s[z:]
one('floor, err := s.repPublicationFloor(r)\n\tif err != nil {\n\t\treturn err\n\t}\n\treturn s.publishRepRootAt(r, floor)','req, err := s.repPublicationRequirements(r)\n\tif err != nil {\n\t\treturn err\n\t}\n\treturn s.publishRepRootWithReq(r, req)')
one('func (s *Store) publishRepRootAt(r *repRoot, floor int) error {\n\tvar err error','''func (s *Store) publishRepRootAt(r *repRoot, floor int) error {
 req, err := s.repPublicationRequirements(r)
 if err != nil { return err }
 req.floor = max(floor, req.floor)
 return s.publishRepRootWithReq(r, req)
}
func (s *Store) publishRepRootWithReq(r *repRoot, req repPublicationReq) error {
 var err error''')
one('if err := s.ensureStoreFormat(floor); err != nil {\n\t\treturn err\n\t}\n\ts.rep.mayHaveRoots.Store(true)','''if req.cramRANS {
 if err := s.ensureFeature(cramRANSFeature); err != nil { return err }
}
if err := s.ensureStoreFormat(req.floor); err != nil {
 return err
}
s.rep.mayHaveRoots.Store(true)''')
one('root, floor, err := s.repConstructFor(man, live)\n\tif err != nil {\n\t\treturn err\n\t}\n\tt := time.Now()\n\tif err := s.publishRepRootAt(root, floor); err != nil {','''var req repPublicationReq
 root, _, err := s.repConstructOptReq(man,nil,live,0,false,nil,nil,false,&req)
 if err != nil { return err }
 t := time.Now()
 if err := s.publishRepRootWithReq(root, req); err != nil {''')
sig='func (s *Store) repConstructOpt(man manifestV1, src io.ReaderAt, live func() bool, reserve uint64, seek bool, mem map[[32]byte][]byte, canon *repCanon, zstdExplicit bool) (*repRoot, int, error) {'
one(sig, sig+'\n return s.repConstructOptReq(man,src,live,reserve,seek,mem,canon,zstdExplicit,nil)\n}\n'+sig.replace('repConstructOpt(', 'repConstructOptReq(').replace('zstdExplicit bool)', 'zstdExplicit bool, known *repPublicationReq)'))
one('floor, err := repFloorOf(b.env, reach)\n\tif err != nil {\n\t\treturn nil, 0, err\n\t}\n\treturn root, floor, nil','''req, err := repRequirementsOf(b.env, reach)
 if err != nil { return nil, 0, err }
 if known != nil { *known=req }
 return root, req.floor, nil''')
one('func (v *CRAMBlockView) build(ctx context.Context,allowPrefix bool,budget int64)error{\n\tsrc:=v.src;scan:=&cramViewScan{r:bufio.NewReaderSize(io.NewSectionReader(src,0,src.Info.Size),64<<10),size:src.Info.Size,hash:sha256.New()}','''func (v *CRAMBlockView) build(ctx context.Context,allowPrefix bool,budget int64)error{
 return v.buildFrom(ctx,v.src,v.src.Info.Size,allowPrefix,budget)
}
func (v *CRAMBlockView) buildFrom(ctx context.Context,src io.ReaderAt,size int64,allowPrefix bool,budget int64)error{
 scan:=&cramViewScan{r:bufio.NewReaderSize(io.NewSectionReader(src,0,size),64<<10),size:size,hash:sha256.New()}''')
# Format only the new/refactored CRAM code, preserving the existing owner's
# other source exactly. Diff efficiently via system diff rather than matching
# hundreds of thousands of lines in Python.
new=(study/'replay.go.txt').read_text()+'\n'+(study/'representation.go.txt').read_text()
mark=s.index('// CRAMBlockView is a pinned immutable FileTree CRAM v3 framing directory.')
region='package main\n\n'+s[mark:]+new
formatted=subprocess.run(['gofmt'],input=region,text=True,capture_output=True,check=True).stdout
s=s[:mark]+formatted.split('\n',2)[2]
# Format only changed core snippets through gofmt on temporary full source if
# the resulting diff remains scoped; keep raw owner formatting otherwise.
out=study/'candidate-source.tmp'
out.write_text(s)
r=subprocess.run(['diff','-u','--label','a/zeros3.go','--label','b/zeros3.go',str(base),str(out)],text=True,capture_output=True)
assert r.returncode==1,(r.returncode,r.stderr)
(study/'native.patch').write_text(r.stdout)
out.unlink()
print('dependency',sha256(base.read_bytes()).hexdigest(),'patch lines',len(r.stdout.splitlines()))
