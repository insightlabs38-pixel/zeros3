from pathlib import Path
import subprocess,sys
s=Path(sys.argv[1]).read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a[:100]
 s=s.replace(a,b,1)
one('''\tdict        *repPQdict
}''','''\tdict        *repPQdict
    zproofs map[int][32]byte // optional proof receipts only, no page bytes retained
}''')
one('''\tNoPredict bool
\tretained  int64 // cumulative retained layout metadata across planning passes''','''\tNoPredict bool
    noZProof bool // focused incumbent test control
    zProofHits int
\tretained  int64 // cumulative retained layout metadata across planning passes''')
one('''func (a *repPQAnalyzer) readPage(c *repPQChunk, p *repPQPage, spec repPQcolSpec) (levels, values []byte, rec repPQCompRec, err error) {''','''func (a *repPQAnalyzer) readPage(c *repPQChunk, p *repPQPage, spec repPQcolSpec) (levels, values []byte, rec repPQCompRec, err error) {return a.readPageProof(c,p,spec,nil,nil)}
func (a *repPQAnalyzer) readPageProof(c *repPQChunk, p *repPQPage, spec repPQcolSpec, prior,receipt *[32]byte) (levels, values []byte, rec repPQCompRec, err error) {
    hit:=false
    defer func(){if hit{a.zProofHits++}}()''')
one('cp.Analyze(sect, int64(p.Uncomp)-lv)','cp.analyzeProof(sect,int64(p.Uncomp)-lv,prior,receipt,&hit)')
one('cp.Analyze(payload, int64(p.Uncomp))','cp.analyzeProof(payload,int64(p.Uncomp),prior,receipt,&hit)')
one('''\tif plan.Opaque {
		return plan, nil
	}
	return plan, a.chunkPass(c, plan, sk)''','''\tif plan.Opaque {
		return plan, nil
	}
    defer func(){plan.zproofs=nil}()
	return plan, a.chunkPass(c, plan, sk)''')
one('''\t\tlevels, values, rec, err := a.readPage(c, p, spec)''','''        // Receipts are per chunk and bounded independently of the logical
        // page admission budget. Cache absence is never a rejection.
        var prior,receipt *[32]byte
        var digest [32]byte
        if c.Codec==repPQCodecZstd&&!a.noZProof{
            if pass1&&len(plan.zproofs)<2048{receipt=&digest}
            if !pass1&&pi<len(plan.Pages)&&plan.Pages[pi].Page==*p{
                if h,ok:=plan.zproofs[pi];ok{prior=&h}
            }
        }
		levels, values, rec, err := a.readPageProof(c, p, spec,prior,receipt)''')
one('''\t\tif pass1 {
			info.Comp.Cmds, info.Comp.Zstd, info.Comp.ZCk = nil, nil, nil''','''\t\tif pass1 {
            if receipt!=nil&&digest!=([32]byte{}){
                if plan.zproofs==nil{plan.zproofs=map[int][32]byte{}}
                plan.zproofs[pi]=digest
            }
			info.Comp.Cmds, info.Comp.Zstd, info.Comp.ZCk = nil, nil, nil''')
one('''func (c *repPQCompressor) Analyze(payload []byte, want int64) (body []byte, rec repPQCompRec, err error) {
	switch c.Codec {''','''// zstdPageProof binds the exact source section, fully decoded plaintext,
// serialized recipe and every ordered replay checkpoint. It is generated
// only after ordinary exact replay and never avoids re-reading the source
// or parsing the page on a later pass.
func repPQzstdPageProof(payload,body []byte,rec repPQCompRec)[32]byte{
    h:=sha256.New()
    h.Write([]byte("ZeroS3 Parquet zstd page proof v1"))
    var n [8]byte
    add:=func(b []byte){binary.LittleEndian.PutUint64(n[:],uint64(len(b)));h.Write(n[:]);h.Write(b)}
    add(payload);add(body);add(rec.Zstd)
    binary.LittleEndian.PutUint64(n[:],uint64(len(rec.ZCk)));h.Write(n[:])
    for i:=range rec.ZCk{add(rec.ZCk[i].Marshal())}
    var out [32]byte;h.Sum(out[:0]);return out
}
func (c *repPQCompressor) Analyze(payload []byte, want int64) (body []byte, rec repPQCompRec, err error) {
    return c.analyzeProof(payload,want,nil,nil,nil)
}
func (c *repPQCompressor) analyzeProof(payload []byte, want int64,prior,receipt *[32]byte,hit *bool) (body []byte, rec repPQCompRec, err error) {
	switch c.Codec {''')
one('''\t\tvar out bytes.Buffer
		if err := c.replayZstd(&out, rec, plain.Bytes()); err != nil || !bytes.Equal(out.Bytes(), payload) {''','''        var proof [32]byte
        if prior!=nil||receipt!=nil{proof=repPQzstdPageProof(payload,plain.Bytes(),rec)}
        if prior!=nil&&*prior==proof{
            if hit!=nil{*hit=true}
            return plain.Bytes(),rec,nil
        }
		var out bytes.Buffer
		if err := c.replayZstd(&out, rec, plain.Bytes()); err != nil || !bytes.Equal(out.Bytes(), payload) {''')
one('''\t\treturn plain.Bytes(), rec, nil
	case repPQCodecLZ4Raw:''','''        if receipt!=nil{*receipt=proof}
		return plain.Bytes(), rec, nil
	case repPQCodecLZ4Raw:''')
one('''\tNoPredict bool
	// FrameInline is the largest framing region''','''\tNoPredict bool
    noZProof bool // exact focused incumbent control, not a user option
	// FrameInline is the largest framing region''')
one('e.an.NoPredict = opt.NoPredict','e.an.NoPredict = opt.NoPredict\n e.an.noZProof=opt.noZProof')
Path(sys.argv[2]).write_text(s);subprocess.run(["gofmt","-w",sys.argv[2]],check=True)
