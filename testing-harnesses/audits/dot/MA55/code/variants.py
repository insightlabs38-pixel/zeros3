#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def rep(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
m=set(sys.argv[3:])
if 'tomb' in m:
    a=s.index('func readAuthSimilarityTombstones(');b=s.index('func reuseAuthSimilarityCatalog(',a)
    z=s[a:b];i=z.index('	size := int(report.Tombstones) * 4')
    z=z[:i]+'''	size := int(report.Tombstones)*4
	ids := make([]uint32,report.Tombstones)
	h := sha256.New()
	buf:=make([]byte,min(size,16<<10))
	var invalid bool
	var prev uint32
	index:=0
	for rem:=size;rem>0;{
		n:=min(rem,len(buf))
		if _,err:=io.ReadFull(f,buf[:n]);err!=nil {
			if err==io.EOF||err==io.ErrUnexpectedEOF {
				if closeErr:=f.Close();closeErr!=nil{return errors.Join(closeErr)}
				return errors.New("similarity tombstone digest or length mismatch")
			}
			return errors.Join(err,f.Close())
		}
		h.Write(buf[:n])
		for j:=0;j<n;j+=4 {
			id:=binary.LittleEndian.Uint32(buf[j:])
			invalid=invalid||id<=prev||id>report.Objects
			ids[index],prev=id,id
			index++
		}
		rem-=n
	}
	var extra [1]byte
	n,err:=io.ReadFull(f,extra[:])
	if err==io.EOF{err=nil}
	if err=errors.Join(err,f.Close());err!=nil{return err}
	if n!=0||hex.EncodeToString(h.Sum(nil))!=report.TombstonesSHA {
		return errors.New("similarity tombstone digest or length mismatch")
	}
	if invalid{return errors.New("invalid or unordered similarity tombstone ID")}
	// Publish the typed list only after length, digest and order all pass.
	if len(report.retired)==0 {report.retired=ids} else {report.retired=append(report.retired,ids...)}
	return nil
}

'''
    s=s[:a]+z+s[b:]
if 'ret' in m or 'reuse' in m:
    a=s.index('func reuseAuthSimilarityCatalog('); b=s.index('var errAuthSimilarityStale',a)
    z=s[a:b]
    if 'ret' in m:
        z=z.replace('	var row [44]byte\n','	var row [44]byte\n	rootID:=0\n',1)
        z=z.replace('		_, wasRetired := slices.BinarySearch(prior.retired, i+1)', '''		for rootID<len(prior.retired)&&prior.retired[rootID]<i+1{rootID++}
		wasRetired:=rootID<len(prior.retired)&&prior.retired[rootID]==i+1''')
    if 'reuse' in m:
        k=z.index('	var row [44]byte')
        lo=z.index('	for i := uint32(0); i < prior.Objects;',k)
        hi=z.index('		var sum [32]byte',lo)
        end=z.index('		if _, err := out.Write(row[:]); err != nil {',hi)
        tail=z.index('	for _, run := range prior.Runs',end)
        init=z[k:lo].replace('	var row [44]byte\n','')
        body=z[hi:end]
        z=z[:k]+init+'''	for i:=uint32(0);i<prior.Objects;{
		rows:=min(prior.Objects-i,uint32((32<<10)/44))
		width:=int(rows)*44
		data,err:=reader.Peek(width)
		if err!=nil {
			if err==io.EOF&&len(data)%44!=0 {err=io.ErrUnexpectedEOF}
			return err
		}
		for j:=0;j<width;j+=44 {
			row:=data[j:j+44]
'''+body+'''			i++
		}
		if _,err:=out.Write(data);err!=nil{return err}
		if _,err:=reader.Discard(width);err!=nil{return err}
	}
'''+z[tail:]
    s=s[:a]+z+s[b:]
if 'verify' in m:
    a=s.index('func verifyAuthSimilarityCatalog(');b=s.index('func openVerifiedAuthSimilarityRun(',a)
    z=s[a:b];i=z.index('	var row [44]byte');j=z.index('	if hex.EncodeToString(h.Sum',i)
    z=z[:i]+'''	for i:=uint32(0);i<report.Objects;{
		rows:=min(report.Objects-i,uint32((32<<10)/44))
		width:=int(rows)*44
		data,err:=reader.Peek(width)
		for j:=0;j+44<=len(data);j+=44 {
			row:=data[j:j+44]
			if binary.LittleEndian.Uint32(row[:])!=i+1||int64(binary.LittleEndian.Uint64(row[36:]))<0{
				return errors.New("invalid similarity catalog row")
			}
			i++
		}
		if err!=nil {
			if err==io.EOF&&len(data)%44!=0 {err=io.ErrUnexpectedEOF}
			return err
		}
		if _,err:=reader.Discard(width);err!=nil{return err}
	}
'''+z[j:]
    s=s[:a]+z+s[b:]
if 'lookup' in m:
    assert 'merge' in m
    rep('''func (r *authSimilarityRun) lookupNewest(feature uint64, limit int) ([]uint32, error) {
	bucket :=''','''func (r *authSimilarityRun) lookupNewest(feature uint64,limit int)([]uint32,error){
	return r.lookupNewestInto(feature,limit,nil)
}
func (r *authSimilarityRun) lookupNewestInto(feature uint64,limit int,dst []uint32)([]uint32,error){
	bucket :=''')
    rep('return slices.Clone(ids[max(0, len(ids)-limit):]), nil','return append(dst[:0], ids[max(0,len(ids)-limit):]...),nil')
if 'merge' in m:
    a=s.index('func (q *authSimilarityQuery) postingWindow(')
    b=s.index('// authSoftLimit',a)
    z='''// mergeAuthPostingSuffix takes the newest distinct IDs from two sorted
// unique inputs. dst is private and does not alias either input.
func mergeAuthPostingSuffix(dst,a,b []uint32)[]uint32 {
	i,j,w:=len(a)-1,len(b)-1,len(dst)
	for w>0&&(i>=0||j>=0){
		var id uint32
		if j<0||i>=0&&a[i]>b[j]{id=a[i]}else{id=b[j]}
		if i>=0&&a[i]==id{i--}
		if j>=0&&b[j]==id{j--}
		w--
		dst[w]=id
	}
	return dst[w:]
}

func (q *authSimilarityQuery) postingWindow(feature uint64,limit int)([]uint32,error){
	if limit<=0{return nil,nil}
	scanLimit:=min(limit+len(q.report.retired),authSimilarityRunScanLimit)
	var a,b [authSimilarityRunScanLimit]uint32
	var best []uint32
	dst:=a[:scanLimit]
	spare:=b[:scanLimit]
	RUNSCRATCH
	for i:=len(q.runs)-1;i>=0;i--{
		run:=q.runs[i]
		if len(best)==scanLimit&&run.highestID<=best[0]{continue}
		ids,err:=LOOKUP
		if err!=nil{return nil,err}
		if len(ids)==0{continue}
		best=mergeAuthPostingSuffix(dst,best,ids)
		dst,spare=spare,dst
	}
	if best==nil{return nil,nil}
	best=slices.DeleteFunc(best,func(id uint32)bool{
		_,retired:=slices.BinarySearch(q.report.retired,id)
		return retired
	})
	return slices.Clone(best[max(0,len(best)-limit):]),nil
}

'''
    if 'lookup' in m:
        z=z.replace('RUNSCRATCH','var runScratch [authSimilarityRunScanLimit]uint32').replace('LOOKUP','run.lookupNewestInto(feature,scanLimit,runScratch[:0])')
    else:
        z=z.replace('RUNSCRATCH','').replace('LOOKUP','run.lookupNewest(feature,scanLimit)')
    s=s[:a]+z+s[b:]
if 'readscratch' in m:
    assert 'merge' in m and 'lookup' in m
    rep('if limit<=0{return nil,nil}', 'if limit<=0||len(q.runs)==0{return nil,nil}')
    rep('''	return r.lookupNewestInto(feature,limit,nil)
}
func (r *authSimilarityRun) lookupNewestInto(feature uint64,limit int,dst []uint32)([]uint32,error){
''','''	var scratch authSimilarityLookupScratch
	return r.lookupNewestInto(feature,limit,nil,&scratch)
}

// postingWindow owns one private ReaderAt scratch for its sequential run
// lookups. No slice returned to a caller aliases these packed bytes.
type authSimilarityLookupScratch struct {
	bounds [8]byte
	entry [authSimilarityMaxEntry]byte
	raw [authSimilarityRunScanLimit * authSimilarityMaxEntry]byte
}
func (r *authSimilarityRun) lookupNewestInto(feature uint64,limit int,dst []uint32,scratch *authSimilarityLookupScratch)([]uint32,error){
''')
    a=s.index('func (r *authSimilarityRun) lookupNewestInto(')
    b=s.index('func inspectAuthSimilarityRun(',a)
    z=s[a:b]
    for old,new in [('var bounds [8]byte','bounds:=&scratch.bounds'),('var entry [authSimilarityMaxEntry]byte','entry:=&scratch.entry'),('var raw [authSimilarityRunScanLimit * authSimilarityMaxEntry]byte','raw:=&scratch.raw')]:
        assert z.count(old)==1
        z=z.replace(old,new)
    s=s[:a]+z+s[b:]
    rep('var runScratch [authSimilarityRunScanLimit]uint32','var runScratch [authSimilarityRunScanLimit]uint32\n	var readScratch authSimilarityLookupScratch')
    rep('run.lookupNewestInto(feature,scanLimit,runScratch[:0])','run.lookupNewestInto(feature,scanLimit,runScratch[:0],&readScratch)')
Path(sys.argv[2]).write_text(s)
