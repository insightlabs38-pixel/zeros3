import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent
old=pathlib.Path(sys.argv[1]).read_text()
s=old
def replace_scope(start,end,needle,repl):
 global s
 a=s.index(start);b=s.index(end,a);z=s[a:b]
 assert z.count(needle)==1,(start,needle,z.count(needle))
 s=s[:a]+z.replace(needle,repl,1)+s[b:]
replace_scope('type repPQLimits struct {','func (l repPQLimits) norm()', '\tThrift       repTCLimits\n', '\tThrift       repTCLimits\n    metadataChunkCredit int // native footer-only bounded credit per parsed chunk\n')
replace_scope('type repTCReader struct {','func repTCNewReader(', '\tvalues int\n','\tvalues int\n    metadataCreditPerChunk,metadataCreditMaxChunks,metadataCreditChunks,metadataCreditRemaining,metadataCreditUsed int\n')
replace_scope('func (r *repTCReader) count() error {','func (r *repTCReader) byte()', '\tr.values++\n\tif r.values > r.lim.MaxValues {','''\tr.values++
    if r.metadataCreditRemaining>0 {r.metadataCreditRemaining--;r.metadataCreditUsed++}
    if r.values-r.metadataCreditUsed > r.lim.MaxValues {''')
replace_scope('func (f *repPQFile) parseMeta(raw []byte) error {','func repPQparseSchemaElem(', '\tr := repTCNewReader(raw, f.lim.Thrift)','''\tr := repTCNewReader(raw, f.lim.Thrift)
    // Explicit caller changes to the total work budget remain authoritative.
    if f.lim.metadataChunkCredit>0 && f.lim.Thrift.MaxValues==repStructuredParquetMetadataBaseValues{
        r.metadataCreditPerChunk=f.lim.metadataChunkCredit
        r.metadataCreditMaxChunks=f.lim.MaxChunks
    }''')
replace_scope('func (f *repPQFile) parseRowGroup(','func repPQparseChunk(', '\t\t\t\tc, err := repPQparseChunk(r)','''                r.beginMetadataChunkCredit()
                c,err:=repPQparseChunk(r)
                r.endMetadataChunkCredit()''')
replace_scope('func repStructuredParquetLimits()','func (c *repCall) structuredGet(', 'MaxValues: 262144}}','MaxValues: repStructuredParquetMetadataBaseValues}, metadataChunkCredit:32}')
s+='\n'+p.joinpath('credit.go.txt').read_text()
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
