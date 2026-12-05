#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def rep(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
m=set(sys.argv[3:])
if 'roots' in m:
    rep('''// authDigestTable maps 32-byte content digests''','''// compactAdjacent removes only repeated expected bytes for the same UUID in
// sorted complete roots. Under the stage's exclusive lock, one verification
// of that immutable manifest suffices. Different expected hashes stay in order.
func (r *authRoots) compactAdjacent() {
	if len(r.refs)<2{return}
	write:=1
	for _,cur:=range r.refs[1:]{
		prev:=r.refs[write-1]
		if prev.sha==cur.sha && prev.n==cur.n &&
			bytes.Equal(r.arena[prev.off:prev.off+uint32(prev.n)],r.arena[cur.off:cur.off+uint32(cur.n)]) {
			continue
		}
		r.refs[write]=cur
		write++
	}
	r.refs=r.refs[:write]
}

// authDigestTable maps 32-byte content digests''')
    rep('''	roots.sort()
	return roots, nil''','''	roots.sort()
	roots.compactAdjacent()
	return roots, nil''')
if 'visit' in m:
    rep('''func openAuthSimilarityRun(src io.ReaderAt, size int64) (*authSimilarityRun, error) {
	var header''','''func openAuthSimilarityRun(src io.ReaderAt, size int64) (*authSimilarityRun, error) {
	return openAuthSimilarityRunVisit(src,size,nil)
}

// visit consumes private staging rows only. An error (including a bad final
// digest) means callers must discard them without publishing anything.
func openAuthSimilarityRunVisit(src io.ReaderAt,size int64,visit func(uint64,uint32)) (*authSimilarityRun,error) {
	var header''')
    rep('''r.highestID = max(r.highestID, id)''','''r.highestID = max(r.highestID, id)
			if visit!=nil {visit(feature|uint64(bucket)<<(64-r.prefix),id)}''')
    a=s.index('func appendAuthSimilarityRunEntries(')
    b=s.index('// refreshAuthSimilarityStage requires',a)
    z=s[a:b]
    z0=z.index('	run, err := openAuthSimilarityRun')
    z=z[:z0]+'''	// Reuse the verified parser's ordered rows instead of opening a
	// second section over the same bytes. Never expand beyond the already
	// budgeted descriptor; publication still requires the full validation.
	first:=len(dst)
	run,err:=openAuthSimilarityRunVisit(f,st.Size(),func(feature uint64,id uint32){
		if uint64(len(dst)-first)<uint64(desc.Postings){
			dst=append(dst,authSimilarityEntry{feature,id})
		}
	})
	if err!=nil{return nil,err}
	if run.generation!=generation || run.count!=desc.Postings || hex.EncodeToString(run.digest[:])!=desc.SHA256{
		return nil,errors.New("similarity compaction input differs from its descriptor")
	}
	return dst,nil
}

'''
    s=s[:a]+z+s[b:]
if 'memo' in m:
    rep('''type authRoots struct {
	arena []byte
	refs  []authRootRef
}''','''type authRoots struct {
	arena []byte
	refs []authRootRef
	checked []authCheckedRoot
}
type authCheckedRoot struct{
	sum [32]byte
	size int64
}''')
    a=s.index('func (s *Store) writeAuthSimilarityStage(')
    b=s.index('func writeAuthSimilarityStageRun(',a)
    z=s[a:b]
    i=z.index('		man, err := s.readVerifiedManifest')
    j=z.index('		raw := s.newAuthObjAt(man)',i)
    z=z[:i]+'''		var man manifestV1
		var sum [32]byte
		var size int64
		var err error
		priced:=roots.checked!=nil
		if priced {
			sum,size=roots.checked[i].sum,roots.checked[i].size
		} else {
			man,err=s.readVerifiedManifest(root,sha)
			if err!=nil{return report,err}
			sum,err=decodeHexSHA256(man.ObjectSHA256)
			size=man.TotalLength
		}
		if err!=nil||size<0 {
			return report,fmt.Errorf("invalid similarity object identity for manifest %s",root)
		}
		if old,ok:=contents.get(sum);ok{
			if old!=size{return report,fmt.Errorf("inconsistent similarity object length for %x",sum)}
			continue
		}
		if priced {
			// Existing catalog members needed no body or full manifest a
			// second time. New objects still resolve from verified manifests.
			man,err=s.readVerifiedManifest(root,sha)
			if err!=nil{return report,err}
		}
'''+z[j:]
    s=s[:a]+z+s[b:]
    rep('''		live = newAuthDigestTable(roots.len())
		for i := range roots.len()''','''		live = newAuthDigestTable(roots.len())
		roots.checked=make([]authCheckedRoot,roots.len())
		for i := range roots.len()''')
    rep('''			live.put(sum, 0)
		}
	}
	result, err := s.writeAuthSimilarityStage''','''			live.put(sum, 0)
			roots.checked[i]=authCheckedRoot{sum,man.TotalLength}
		}
	}
	result, err := s.writeAuthSimilarityStage''')
if 'bin' in m:
    rep('''				p.ManifestSHA256 = hex.EncodeToString(sum[:])
			} else if err := json.Unmarshal(r.payload, &p); err != nil {
				return err
			}
			uuid, digest = p.ManifestUUID, p.ManifestSHA256
		case recordTypeCompleteMultipartUploadV2:''','''				roots.add(p.ManifestUUID,sum)
				return nil
			} else if err := json.Unmarshal(r.payload, &p); err != nil {
				return err
			}
			uuid, digest = p.ManifestUUID, p.ManifestSHA256
		case recordTypeCompleteMultipartUploadV2:''')
if 'merge' in m:
    a=s.index('func writeAuthSimilarityRun(')
    b=s.index('type authSimilarityStageReport',a)
    z=s[a:b]
    lo=z.index('	slices.SortFunc(entries')
    hi=z.index('	crc :=',lo)
    order=z[lo:hi]
    z=z[:lo]+'''	return writeAuthSimilarityRunOrder(w,generation,entries,false)
}

func writeAuthSimilarityRunOrder(w io.Writer,generation uint64,entries []authSimilarityEntry,ordered bool) error {
	if !ordered {
'''+order+'''	}
'''+z[hi:]
    s=s[:a]+z+s[b:]
    rep('''func writeAuthSimilarityStageRun(stage string, generation uint64, entries []authSimilarityEntry) (authSimilarityStageRun, error) {
	f, err := os.CreateTemp''','''func writeAuthSimilarityStageRun(stage string, generation uint64, entries []authSimilarityEntry) (authSimilarityStageRun,error) {
	return writeAuthSimilarityStageRunOrder(stage,generation,entries,false)
}
func writeAuthSimilarityStageRunOrder(stage string,generation uint64,entries []authSimilarityEntry,ordered bool) (authSimilarityStageRun,error) {
	f, err := os.CreateTemp''')
    rep('''	if err := writeAuthSimilarityRun(f, generation, entries); err != nil {''','''	if err := writeAuthSimilarityRunOrder(f,generation,entries,ordered);err!=nil{''')
    rep('''	entries := make([]authSimilarityEntry, 0, count)
	for _, desc := range tail {''','''	entries := make([]authSimilarityEntry, 0, count)
	var ends [minimumRuns]int
	for i, desc := range tail {''')
    rep('''	}
	merged, err := writeAuthSimilarityStageRun(stage, report.Generation, entries)
	if err != nil''','''		ends[i]=len(entries)
	}
	ordered:=authSimilarityMergeRuns(entries,ends[:])
	merged,err:=writeAuthSimilarityStageRunOrder(stage,report.Generation,ordered,true)
	if err != nil''')
    rep('''func appendAuthSimilarityRunEntries(path string''','''// authSimilarityMergeRuns merges immutable sorted runs into a private array.
func authSimilarityMergeRuns(entries []authSimilarityEntry,ends []int) []authSimilarityEntry {
	type span struct{at,end int}
	var h [8]span // compactAuthSimilarityTail admits exactly eight runs
	n,start:=0,0
	for _,end:=range ends {
		if start<end {h[n]=span{start,end};n++}
		start=end
	}
	less:=func(a,b int)bool{
		x,y:=entries[h[a].at],entries[h[b].at]
		return x.feature<y.feature || x.feature==y.feature&&x.id<y.id
	}
	down:=func(i int){
		for j:=2*i+1;j<n;j=2*i+1{
			k:=j+1
			if k<n&&less(k,j){j=k}
			if !less(j,i){return}
			h[i],h[j]=h[j],h[i]
			i=j
		}
	}
	for j:=n/2-1;j>=0;j--{down(j)}
	out:=make([]authSimilarityEntry,0,len(entries))
	for n>0{
		out=append(out,entries[h[0].at])
		h[0].at++
		if h[0].at==h[0].end {n--;h[0]=h[n]}
		down(0)
	}
	return out
}

func appendAuthSimilarityRunEntries(path string''')
if 'stream' in m or 'streamlarge' in m:
    assert 'merge' not in m
    a=s.index('func writeAuthSimilarityRun(')
    b=s.index('type authSimilarityStageReport',a)
    z=s[a:b]
    lo=z.index('	slices.SortFunc(entries')
    hi=z.index('	crc :=',lo)
    order=z[lo:hi]
    z=z[:lo]+'''	return writeAuthSimilarityRunFrom(w,generation,entries,nil)
}

func writeAuthSimilarityRunFrom(w io.Writer,generation uint64,entries []authSimilarityEntry,ends []int) error {
	if ends==nil {
'''+order+'''	}
'''+z[hi:]
    lo=z.index('''	i := 0
	for bucket := 0''')
    hi=z.index('	if _, err := body.Write(head);',lo)
    original=z[lo:hi]
    z=z[:lo]+'''	if ends==nil {
'''+original+'''	}else{
		// Sum exact bucket counts from the original sorted segments;
		// prefix sums are the offsets of the same globally ordered stream.
		for _,e:=range entries{
			bucket:=int(e.feature>>(64-layout.prefix))
			at:=layout.header+(bucket+1)*4
			binary.LittleEndian.PutUint32(head[at:],binary.LittleEndian.Uint32(head[at:])+1)
		}
		var prefix uint32
		for bucket:=1;bucket<=buckets;bucket++{
			at:=layout.header+bucket*4
			prefix+=binary.LittleEndian.Uint32(head[at:])
			binary.LittleEndian.PutUint32(head[at:],prefix)
		}
	}
'''+z[hi:]
    lo=z.index('	for i, e := range entries {')
    hi=z.index('		binary.LittleEndian.PutUint64(raw',lo)
    z=z[:lo]+'''	var merger authSimilarityTailStream
	if ends!=nil {merger=authSimilarityNewTailStream(entries,ends)}
	var prev authSimilarityEntry
	for i:=range entries{
		e:=entries[i]
		if ends!=nil{e=merger.next()}
		if e.id==0||i!=0&&prev==e{
			return fmt.Errorf("%w: duplicate or zero catalog ID",errAuthSimilarityRun)
		}
		prev=e
'''+z[hi:]
    s=s[:a]+z+s[b:]
    rep('''func writeAuthSimilarityStageRun(stage string, generation uint64, entries []authSimilarityEntry) (authSimilarityStageRun, error) {
	f, err := os.CreateTemp''','''func writeAuthSimilarityStageRun(stage string, generation uint64, entries []authSimilarityEntry) (authSimilarityStageRun,error) {
	return writeAuthSimilarityStageRunFrom(stage,generation,entries,nil)
}

func writeAuthSimilarityStageRunFrom(stage string,generation uint64,entries []authSimilarityEntry,ends []int) (authSimilarityStageRun,error) {
	f, err := os.CreateTemp''')
    rep('''	if err := writeAuthSimilarityRun(f, generation, entries); err != nil {''','''	if err := writeAuthSimilarityRunFrom(f,generation,entries,ends);err!=nil{''')
    rep('''	entries := make([]authSimilarityEntry, 0, count)
	for _, desc := range tail {''','''	entries := make([]authSimilarityEntry, 0, count)
	var ends [minimumRuns]int
	for i, desc := range tail {''')
    rep('''	}
	merged, err := writeAuthSimilarityStageRun(stage, report.Generation, entries)
	if err != nil''','''		ends[i]=len(entries)
	}
	merged,err:=writeAuthSimilarityStageRunFrom(stage,report.Generation,entries,ends[:])
	if err != nil''')
    rep('''func appendAuthSimilarityRunEntries(path string''','''type authSimilarityTailSpan struct{ at,end int }
type authSimilarityTailStream struct{
	entries []authSimilarityEntry
	h [8]authSimilarityTailSpan // the immutable tail currently contains eight runs
	n int
}
func authSimilarityNewTailStream(entries []authSimilarityEntry,ends []int)authSimilarityTailStream{
	x:=authSimilarityTailStream{entries:entries}
	start:=0
	for _,end:=range ends {
		if start<end{x.h[x.n]=authSimilarityTailSpan{start,end};x.n++}
		start=end
	}
	for i:=x.n/2-1;i>=0;i--{x.down(i)}
	return x
}
func (x *authSimilarityTailStream) less(a,b int)bool{
	p,q:=x.entries[x.h[a].at],x.entries[x.h[b].at]
	return p.feature<q.feature || p.feature==q.feature&&p.id<q.id
}
func (x *authSimilarityTailStream) down(i int){
	for j:=2*i+1;j<x.n;j=2*i+1{
		k:=j+1
		if k<x.n&&x.less(k,j){j=k}
		if !x.less(j,i){return}
		x.h[i],x.h[j]=x.h[j],x.h[i]
		i=j
	}
}
func (x *authSimilarityTailStream) next()authSimilarityEntry{
	e:=x.entries[x.h[0].at]
	x.h[0].at++
	if x.h[0].at==x.h[0].end {x.n--;x.h[0]=x.h[x.n]}
	x.down(0)
	return e
}

func appendAuthSimilarityRunEntries(path string''')
if 'streamlarge' in m:
    rep('''	merged,err:=writeAuthSimilarityStageRunFrom(stage,report.Generation,entries,ends[:])
	if err != nil''','''	// Use the heap at the demonstrated large-run scale. Smaller
	// compactions keep the existing in-place sort path.
	var order []int
	if count >= 128<<10 {order=ends[:]}
	merged,err:=writeAuthSimilarityStageRunFrom(stage,report.Generation,entries,order)
	if err != nil''')
if 'streamlarge' in m:
    # Dispatch once outside the encode loop. The ordinary in-place sort
    # path retains the original per-entry operations.
    a=s.index('	var merger authSimilarityTailStream')
    b=s.index('	var trailer [4]byte',a)
    old=s[a:b]
    current=old.replace('	var merger authSimilarityTailStream\n	if ends!=nil {merger=authSimilarityNewTailStream(entries,ends)}', '	merger:=authSimilarityNewTailStream(entries,ends)').replace('		e:=entries[i]\n		if ends!=nil{e=merger.next()}', '		e:=merger.next()')
    assert old!=current
    ordinary='''	for i,e:=range entries {
		if e.id==0||i!=0&&entries[i-1]==e{
			return fmt.Errorf("%w: duplicate or zero catalog ID",errAuthSimilarityRun)
		}
		binary.LittleEndian.PutUint64(raw[:8],e.feature&layout.mask)
		binary.LittleEndian.PutUint32(raw[layout.entry-4:],e.id)
		if _,err:=body.Write(raw[:layout.entry]);err!=nil{return err}
	}
'''
    s=s[:a]+'''	if ends==nil {
'''+ordinary+'''	}else{
'''+current+'''	}
'''+s[b:]
Path(sys.argv[2]).write_text(s)
