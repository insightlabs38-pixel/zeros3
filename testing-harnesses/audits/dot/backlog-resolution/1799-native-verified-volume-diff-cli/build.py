from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def one(a,b):
 global s
 if s.count(a)!=1:raise ValueError((a[:100],s.count(a)))
 s=s.replace(a,b)
a='// volRowsDiffer calls emit for the parts of'
one(a,'''// VolumeVerifiedRanges is the exact count and bytes of coalesced intervals,
// with a bounded prefix of those intervals for inspection.
type VolumeVerifiedRanges struct {
	Ranges []VolumeRange `json:"ranges,omitempty"`
	Count int64 `json:"count"`
	Bytes int64 `json:"bytes"`
	More bool `json:"more,omitempty"`
}
type VolumeVerifiedDiff struct {
	Volume string `json:"volume"`
	From uint64 `json:"from"`
	To uint64 `json:"to"`
	FromCommitment string `json:"from_commitment"`
	ToCommitment string `json:"to_commitment"`
	FromBytes int64 `json:"from_bytes"`
	ToBytes int64 `json:"to_bytes"`
	Data VolumeVerifiedRanges `json:"data_blocks"`
	Allocation VolumeVerifiedRanges `json:"allocation"`
	DifferentBytes int64 `json:"different_bytes"`
	MappingCandidateBytes int64 `json:"mapping_candidate_bytes"`
	ReadDataBytes int64 `json:"read_data_bytes"`
	NoteChanged bool `json:"note_changed,omitempty"`
}
type verifiedRangeCount struct{out VolumeVerifiedRanges;limit int;last VolumeRange}
func(c *verifiedRangeCount)flush(){if c.last.Len>0{c.out.Count++;c.out.Bytes+=c.last.Len;if len(c.out.Ranges)<c.limit{c.out.Ranges=append(c.out.Ranges,c.last)}else{c.out.More=true};c.last=VolumeRange{}}}
func(c *verifiedRangeCount)add(lo,hi int64){if hi<=lo{return};if c.last.Len>0&&lo<=c.last.Off+c.last.Len{c.last.Len=max(c.last.Len,hi-c.last.Off);return};c.flush();c.last=VolumeRange{lo,hi-lo}}
// VolumeVerifiedChanges compares the data in conservative native map-change
// intervals, not all unchanged data. Neither this nor the mapping diff is a
// whole-volume scrub. Allocation includes presence of address space after a
// resize; data ranges are clipped blocks containing actual differing bytes,
// and DifferentBytes counts exact differing bytes including resize tail.
func(s *Store) VolumeVerifiedChanges(ctx context.Context,vol string,from,gen uint64,limit int)(res VolumeVerifiedDiff,err error){
	if from==0||limit<0{return res,fmt.Errorf("%w: verified changes need a source generation and nonnegative limit",errVolumeArgument)}
	if err=ctx.Err();err!=nil{return res,err}
	a,e:=s.VolumeOpenReader(vol,from);if e!=nil{return res,e};defer a.Close()
	b,e:=s.VolumeOpenReader(vol,gen);if e!=nil{return res,e};defer b.Close()
	defer s.beginRead()()
	if a.root.geo!=b.root.geo{return res,errVolumeConflict}
	res=VolumeVerifiedDiff{Volume:vol,From:a.root.Gen,To:b.root.Gen,FromCommitment:hex.EncodeToString(a.root.commit[:]),ToCommitment:hex.EncodeToString(b.root.commit[:]),FromBytes:a.root.Size,ToBytes:b.root.Size,NoteChanged:!bytes.Equal(a.root.Note,b.root.Note)}
	block:=a.root.geo.block();end:=max(a.root.Size,b.root.Size);common:=min(a.root.Size,b.root.Size)
	bufA,bufB:=make([]byte,block),make([]byte,block)
	data,alloc:=verifiedRangeCount{limit:limit},verifiedRangeCount{limit:limit}
	kind:=func(r *VolumeReader,off int64)(uint8,error){if off>=r.root.Size{return 255,nil};x,e:=r.view.lookup(uint64(off)>>r.root.geo.blockLog);return x.kind,e}
	read:=func(r *VolumeReader,v []byte,k uint8,off int64)error{clear(v);if k!=volData{return nil};n,e:=r.ReadAt(v,off);if e!=nil&&e!=io.EOF{return e};if n!=len(v){return io.ErrUnexpectedEOF};res.ReadDataBytes+=int64(n);return nil}
	var cursor int64
	last:=int64(-1)
	for {
		page,next,e:=s.VolumeChanges(vol,a.root.Gen,b.root.Gen,cursor,1024);if e!=nil{return res,e}
		for _,r:=range page{
			res.MappingCandidateBytes+=r.Len
			for off:=r.Off/block*block;off<r.Off+r.Len;off+=block{
				if e=ctx.Err();e!=nil{return res,e}
				if off<=last{continue};last=off
				n:=min(block,end-off);if n<=0{continue}
				cn:=max(0,min(n,common-off))
				if cn>0{
					ka,e:=kind(a,off);if e!=nil{return res,e};kb,e:=kind(b,off);if e!=nil{return res,e}
					if ka!=kb{alloc.add(off,off+cn)}
					if e=read(a,bufA[:cn],ka,off);e!=nil{return res,e};if e=read(b,bufB[:cn],kb,off);e!=nil{return res,e}
					if !bytes.Equal(bufA[:cn],bufB[:cn]){data.add(off,off+cn);for i:=int64(0);i<cn;i++{if bufA[i]!=bufB[i]{res.DifferentBytes++}}}
				}
				if n>cn{data.add(off+cn,off+n);alloc.add(off+cn,off+n);res.DifferentBytes+=n-cn}
			}
		}
		if next==0{break};if next<=cursor{return res,fmt.Errorf("volume: verified changes cursor did not advance")};cursor=next
	}
	data.flush();alloc.flush();res.Data,res.Allocation=data.out,alloc.out;return res,nil
}

'''+a)
one('  digest [-gen N] VOLUME                               SHA-256 of the bytes (reads the whole volume)','  digest [-gen N] VOLUME                               SHA-256 of the bytes (reads the whole volume)\n  changes-verified -from GEN [-gen N] [-limit N] VOLUME  local exact data/extent diff of candidate ranges')
one('gen := f.Uint64("gen", 0, "generation (0: the head)")\n\tbase := f.Uint64("base", 0, "base generation of an incremental bundle")','gen := f.Uint64("gen", 0, "generation (0: the head)")\n\tfrom := f.Uint64("from",0,"source generation for changes-verified")\n\tverifiedLimit := f.Int("limit",100,"maximum listed verified intervals per category")\n\tbase := f.Uint64("base", 0, "base generation of an incremental bundle")')
one('case "show", "generations", "read", "extents", "digest", "export", "bundle-export":','case "show", "generations", "read", "extents", "digest", "export", "bundle-export","changes-verified":')
one('va := volArgs{gen: *gen, base: *base, expect: *expect, size: int64(size), off: int64(off), length: int64(length),','va := volArgs{gen: *gen, base: *base, expect: *expect, from:*from,verifiedLimit:*verifiedLimit,size: int64(size), off: int64(off), length: int64(length),')
one('''	if *endpoint != "" {
		applyCredentialEnvFallback(f, accessKey, secretKey, region)
		volFail(volClient''','''	if *endpoint != "" {
		if cmd=="changes-verified"{volFail(errors.New("changes-verified is local only"));return}
		applyCredentialEnvFallback(f, accessKey, secretKey, region)
		volFail(volClient''')
one('type volArgs struct {','type volArgs struct {\n\tfrom uint64\n\tverifiedLimit int')
one('''	case "compact":
		if a.minLive < 1''','''	case "changes-verified":
		res,e:=s.VolumeVerifiedChanges(context.Background(),arg,a.from,a.gen,a.verifiedLimit);if e==nil{volPrint(res)};return e
	case "compact":
		if a.minLive < 1''')
Path(sys.argv[2]).write_text(s)
