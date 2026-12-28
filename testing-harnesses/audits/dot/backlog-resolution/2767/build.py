from pathlib import Path
import sys,subprocess
s=Path(sys.argv[1]).read_text();base=s
def rep(a,b):
 global s
 assert s.count(a)==1,(a[:100],s.count(a));s=s.replace(a,b)
rep('type packBuilder struct {\n','type packBuilder struct {\n\tstageProof hash.Hash // non-rooted canonical bytes only; no staging file\n')
a='''\tb.w.Write(rec[:rh])
\tif b.tag {''';rep(a,'''\tif b.stageProof != nil {
\t\tb.stageProof.Write(rec[:rh])
\t\tb.stageProof.Write(payload)
\t\tb.entries=append(b.entries,e)
\t\tb.off=e.off+uint64(e.stored)
\t\tb.logical+=int64(logical)
\t\treturn
\t}
'''+a)
a='''\tb.w.Write(index)
\tif err := b.w.Flush(); err != nil {''';rep(a,'''\tif b.stageProof != nil {
\t\tb.stageProof.Write(index)
\t\tb.stageProof.Sum(b.sum[:0])
\t\tb.done=true
\t\treturn "",b.entries,nil
\t}
'''+a)
a='''\tb.done = true
\tb.w.close()
\tb.f.Close()
\tos.Remove(b.path)''';rep(a,'''\tb.done = true
\tif b.stageProof != nil {return}
\tb.w.close()
\tb.f.Close()
\tos.Remove(b.path)''')
a='''func (s *Store) stagePackWithin(t tier, batch []compactCandidate, read func([32]byte) ([]byte, error), skip func(compactCandidate, error) error, comp *packCompressor, stageBytes int64, checkpoint func() error, bodyHash *[32]byte) (string, []packEntry, error) {
''';rep(a,a+'''\treturn s.stagePackWithinMode(t,batch,read,skip,comp,stageBytes,checkpoint,bodyHash,false)
}

// The no-file mode is used only to compare a fully verified existing offline warm recode pack.
func (s *Store) stagePackWithinMode(t tier, batch []compactCandidate, read func([32]byte) ([]byte, error), skip func(compactCandidate, error) error, comp *packCompressor, stageBytes int64, checkpoint func() error, bodyHash *[32]byte, proof bool) (string, []packEntry, error) {
''')
a='''\tb, err := s.newPackBuilderAs(t, comp, len(batch), comp == nil && s.packRooted())
\tif err != nil {
\t\treturn "", nil, err
\t}
\tb.limitBytes = stageBytes''';rep(a,'''\tvar b *packBuilder
\tif proof {
\t\tif comp==nil || t!=tierWarm || bodyHash==nil {return "",nil,errors.New("invalid no-file warm stage proof")}
\t\tb=&packBuilder{stageProof:sha256.New(),comp:comp,entries:make([]packEntry,0,len(batch)),off:packHeaderSize,v2:s.packFormatV2()}
\t\tvar hdr [packHeaderSize]byte
\t\tputPackHeaderV(hdr[:],b.v2)
\t\tb.stageProof.Write(hdr[:])
\t} else {
\t\tvar err error
\t\tb,err=s.newPackBuilderAs(t,comp,len(batch),comp==nil&&s.packRooted())
\t\tif err!=nil{return "",nil,err}
\t}
\tb.limitBytes=stageBytes''')
a='return s.stagePackWithin(t, batch, read, skip, comp, stageBytes, checkpoint, bodyHash)';assert s.count(a)==2;s=s.replace(a,'return s.stagePackWithinMode(t, batch, read, skip, comp, stageBytes, checkpoint, bodyHash, proof)')
rep('if err == nil && comp != nil && t != tierCold && arrivedCoded(entries) {','if err == nil && !proof && comp != nil && t != tierCold && arrivedCoded(entries) {')
a='''\tvar packByFirst map[[32]byte][]packUsage
\tif enc.keepUnchanged && dest == nil {''';rep(a,'''\tvar packByFirst map[[32]byte][]packUsage
\t// Exact isolated offline warm-only recode; no carry of a warm preset or cold record,
\t// no stage-budget accounting, online callbacks, or join proof.
\tcontextKeep := enc.contextProof && enc.keepUnchanged && enc.recode && dest==nil && enc.maxStageBytes==0 && enc.note==nil && enc.checkpoint==nil && enc.BlockLog==0 && len(enc.Prefix)==0 && !slices.ContainsFunc(doomed,func(u packUsage)bool{return u.tier!=tierWarm})
\tif enc.keepUnchanged && dest == nil {''')
a='''\t\tif packByFirst != nil && u.DeadRecords == 0 && u.LiveRecords > 0 &&
\t\t\tlen(entries) == u.LiveRecords {
\t\t\tfirst := entries[0].sha
\t\t\tpackByFirst[first] = append(packByFirst[first], u)
\t\t}''';rep(a,'''\t\tif packByFirst != nil && u.DeadRecords == 0 && u.LiveRecords > 0 {
\t\t\tif len(entries)==u.LiveRecords {
\t\t\t\tfirst:=entries[0].sha;packByFirst[first]=append(packByFirst[first],u)
\t\t\t} else if contextKeep {
\t\t\t\tfirst:=-1;count:=0
\t\t\t\tfor i,e:=range entries {if !isPackDict(e.codec){if first<0{first=i};count++}}
\t\t\t\tif first>=0&&count==u.LiveRecords{key:=entries[first].sha;packByFirst[key]=append(packByFirst[key],u)}
\t\t\t}
\t\t}''')
rep('keep := func(t tier, batch []compactCandidate) bool {','keep := func(t tier, batch []compactCandidate, ordinaryStage bool) bool {')
a='''\t\t\t_, entries, err := loadPackFile(paths[u.idx])
\t\t\tif err != nil || len(entries) != len(batch) {
\t\t\t\tcontinue
\t\t\t}
\t\t\tmatch := true''';rep(a,'''\t\t\t_, entries, err := loadPackFile(paths[u.idx])
\t\t\tif err != nil {continue}
\t\t\tif len(entries)!=len(batch) {
\t\t\t\tif !contextKeep || !ordinaryStage {continue}
\t\t\t\tj:=0;match:=true
\t\t\t\tfor _,e:=range entries{if isPackDict(e.codec){continue};if j>=len(batch)||e.sha!=batch[j].sum||int64(e.logical)!=batch[j].size{match=false;break};j++}
\t\t\t\tif !match||j!=len(batch){continue}
\t\t\t\t// Full fresh physical native verification. Canonical no-file staging is
\t\t\t\t// only an equality proof against this exact existing pack.
\t\t\t\tinfo,verified,e:=verifyPackFile(paths[u.idx]);if e!=nil||info.id!=u.ID||!slices.Equal(entries,verified){continue}
\t\t\t\tfor _,e:=range verified{res.PreflightReadBytes+=int64(e.logical)}
\t\t\t\ttrial:=newBlockCompressor(enc.Compress,enc.BlockLog);trial.prefix,trial.fanout=enc.Prefix,enc.fanout
\t\t\t\tvar h [32]byte
\t\t\t\tvar proofReads atomic.Int64
\t\t\t\tproofRead:=func(sum [32]byte)([]byte,error){v,e:=read(sum);if e==nil{proofReads.Add(int64(len(v)))};return v,e}
\t\t\t\t_,planned,e:=s.stagePackWithinMode(t,batch,proofRead,func(_ compactCandidate,e error)error{return e},trial,-1,nil,&h,true)
\t\t\t\tres.PreflightReadBytes+=proofReads.Load()
\t\t\t\tif e==nil&&hex.EncodeToString(h[:])==u.ID&&slices.Equal(verified,planned){delete(skip,u.idx);if enc.isolate{s.retire.cancel(u.tier,u.ID)};res.PacksKeptUnchanged++;res.PacksRewritten--;return true}
\t\t\t\tcontinue
\t\t\t}
\t\t\tmatch := true''')
rep('if keep(pl.t, batch) {','if keep(pl.t, batch, pl.from==nil) {')
# Offline explicitly requested keep path, not the common isolate flag.
rep('type packEncoding struct {\n','type packEncoding struct {\n\tcontextProof bool // only explicit offline repack enables the warm context comparison\n')
start=s.index('func (s *Store) repack(rr *reachabilityResult, opt repackOptions)');end=s.index('\nfunc ',start+10)
part=s[start:end];a='\tenc := opt.encoding()';assert part.count(a)==1;part=part.replace(a,a+'\n\tenc.contextProof = enc.keepUnchanged');s=s[:start]+part+s[end:]
# Use diff command to avoid quadratic Python difflib over entire monolith.
p=Path('/workspace/scratch/59970b1bf780/zs-2767-candidate.go');p.write_text(s);subprocess.run(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt','-w',str(p)],check=True)
r=subprocess.run(['diff','-u','--label','a/zeros3.go','--label','b/zeros3.go',sys.argv[1],str(p)],capture_output=True,check=False);assert r.returncode==1;Path('studies/2767/native.patch').write_bytes(r.stdout)
