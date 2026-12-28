from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
where='func runJournal(args []string) {'
code=r'''// OrdinaryRedoPlan is an offline, nonmutating preview of an append-only
// authenticated publication-unit suffix. It is not the acknowledged shared
// namespace, a general journal repair plan, or a projection of typed roots.
type OrdinaryRedoPlan struct {
	Store string `json:"store"`
	SourceCut string `json:"source_cut"`
	Meaning string `json:"meaning"`
	BaseOffset int64 `json:"base_offset"`
	BaseSeq uint64 `json:"base_seq"`
	EndOffset int64 `json:"end_offset"`
	EndSeq uint64 `json:"end_seq"`
	Units int `json:"units"`
	Frames int `json:"frames"`
	SuffixSHA256 string `json:"suffix_sha256,omitempty"`
	Roots []OrdinaryRedoRoot `json:"roots"`
}
type OrdinaryRedoRoot struct {
	Seq uint64 `json:"seq"`
	Bucket string `json:"bucket"`
	Key string `json:"key"`
	Kind string `json:"kind"`
	ManifestUUID string `json:"manifest_uuid,omitempty"`
	ManifestSHA256 string `json:"manifest_sha256,omitempty"`
	ObjectSHA256 string `json:"object_sha256,omitempty"`
	Size int64 `json:"size,omitempty"`
}

// ordinaryRedoReader shares the native proved prefix and authenticated unit
// bytes without building a second copy of the full logical journal.
type ordinaryRedoReader struct {
	base io.ReaderAt
	end int64
	units []txnUnit
}
func (r ordinaryRedoReader) ReadAt(p []byte, off int64) (n int, err error) {
	if off < 0 { return 0, errors.New("negative journal offset") }
	if len(p)==0 { return 0,nil }
	if off < r.end {
		take:=int(min(int64(len(p)),r.end-off))
		k,e:=r.base.ReadAt(p[:take],off)
		n,off=k,off+int64(k)
		if k!=take { if e==nil {e=io.ErrUnexpectedEOF};return n,e }
		if e!=nil && e!=io.EOF {return n,e}
		p=p[take:]
	}
	for len(p)>0 {
		i:=sort.Search(len(r.units),func(i int)bool{return r.units[i].end()>off})
		if i>=len(r.units)||off<r.units[i].off {return n,io.EOF}
		k:=copy(p,r.units[i].frames[off-r.units[i].off:])
		if k==0{return n,io.ErrUnexpectedEOF}
		n,off=n+k,off+int64(k);p=p[k:]
	}
	return n,nil
}

func inspectOrdinaryRedo(dir string) (plan OrdinaryRedoPlan, err error) {
	// Take the existing writer directory lease without creating files, just
	// as an offline reader; OpenStoreSharedPrefix never redoes the source.
	f,e:=os.Open(filepath.Join(dir,writerLockDir))
	if e!=nil{return plan,e}
	for {e=syscall.Flock(int(f.Fd()),syscall.LOCK_EX|syscall.LOCK_NB);if e!=syscall.EINTR{break}}
	if e!=nil{f.Close();return plan,fmt.Errorf("ordinary redo plan requires the offline writer lease: %w",e)}
	lease:=&storeLock{f:f};defer lease.release()
	s,e:=OpenStoreSharedPrefix(dir)
	if e!=nil{return plan,e};defer s.Close()
	if s.journal==nil||s.journal.group!=nil||s.txnPending<0||s.vols.txns.pending!=0||
		s.journal.tail!=nil&&!s.journal.tailProven {
		return plan,fmt.Errorf("%w: ordinary append-only redo plan cannot prove this source state",errStoreDegraded)
	}
	format:=s.formatSnapshot()
	base,seq:=s.journalEnd()
	plan=OrdinaryRedoPlan{Store:format.StoreID,SourceCut:"exclusive-writer-lease",Meaning:"hypothetical owner replay, acknowledgement not asserted",BaseOffset:base,BaseSeq:seq,EndOffset:base,EndSeq:seq,Roots:[]OrdinaryRedoRoot{}}
	fi,e:=s.journal.log.Stat()
	if e!=nil{return plan,e}
	if fi.Size()!=base {return plan,errors.New("ordinary redo plan requires the journal to end exactly at the proved prefix")}
	if !s.txnFenced{return plan,nil}
	units,e:=txnUnitsOf(dir,format,false,&s.segScans)
	if e!=nil{return plan,e}
	sealed:=s.journal.log.sealedEnd()
	var pending []txnUnit
	for _,u:=range units {
		if u.end()<=sealed{continue}
		if u.off<sealed{return plan,errors.New("publication unit crosses sealed end")}
		if u.end()<=base {
			got:=make([]byte,len(u.frames))
			if _,e:=s.journal.log.ReadAt(got,u.off);e!=nil||!bytes.Equal(got,u.frames){return plan,errors.New("publication unit contradicts the proved journal prefix")}
			continue
		}
		pending=append(pending,u)
	}
	if len(pending)==0{return plan,nil}
	rd:=ordinaryRedoReader{base:s.journal.log,end:base,units:pending}
	at,prev:=base,seq
	count:=0
	h:=sha256.New()
	for _,u:=range pending {
		if u.off!=at||u.first!=prev+1||u.n==0||int64(len(u.tail))>u.off{
			return plan,errors.New("ordinary redo plan requires an exact contiguous append-only unit chain")
		}
		if len(u.tail)>0{
			got:=make([]byte,len(u.tail))
			if _,e:=rd.ReadAt(got,u.off-int64(len(u.tail)));e!=nil||!bytes.Equal(got,u.tail){return plan,errors.New("publication unit predecessor does not match")}
		}
		at,prev=u.end(),u.first+uint64(u.n)-1
		count+=int(u.n)
		// Bound the public receipt; larger pending chains need native owner
		// recovery rather than an unbounded JSON list of operations.
		if count>65536{return plan,errors.New("ordinary redo plan has too many frames for a bounded preview")}
		h.Write(u.frames)
	}
	var parts transactionParts
	end,last,n,ae,e:=replayJournalRange(rd,base,at,seq,false,parts.each(func(rec journalRecord)error{
		b,k,ok,e:=journalRootKey(rec)
		if e!=nil{return e}
		if !ok{return errors.New("ordinary redo plan includes a non-root frame")}
		r:=OrdinaryRedoRoot{Seq:rec.seq,Bucket:b,Key:k}
		switch rec.recType{
		case recordTypeDeleteObjectRoot,recordTypeDeleteObjectRootV2:
			r.Kind="delete-root-frame"
		case recordTypePutObjectRoot,recordTypePutObjectRootV2:
			r.Kind="put-root-frame"
			var id string
			var want [32]byte
			var size int64
			if rec.recType==recordTypePutObjectRootV2&&journalIsBinPut(rec.payload){
				var p journalPutPayloadV2
				want,e=decodeJournalBinPut(rec.payload,&p)
				id,size=p.ManifestUUID,p.Size
			}else{
				var p journalPutPayload
				if e=json.Unmarshal(rec.payload,&p);e==nil{want,e=decodeHexSHA256(p.ManifestSHA256)}
				id,size=p.ManifestUUID,p.Size
			}
			if e!=nil{return e}
			man,e:=s.readVerifiedManifest(id,want)
			if e!=nil{return e}
			if man.TotalLength!=size{return errors.New("projected manifest and record lengths differ")}
			hash:=sha256.New()
			var total int64
			for _,ref:=range man.Chunks{
				sum,e:=decodeHexSHA256(ref.SHA256)
				if e!=nil{return e}
				data,e:=s.casRead(sum)
				if e!=nil{return e}
				if int64(len(data))!=ref.Length||ref.Length>size-total{return errors.New("projected chunk length differs")}
				total+=ref.Length;hash.Write(data)
			}
			if total!=size||hex.EncodeToString(hash.Sum(nil))!=man.ObjectSHA256{return errors.New("projected body digest differs")}
			r.ManifestUUID,r.ManifestSHA256,r.ObjectSHA256,r.Size=id,hex.EncodeToString(want[:]),man.ObjectSHA256,size
		default:return errors.New("ordinary redo plan includes an unsupported non-ordinary root frame")
		}
		plan.Roots=append(plan.Roots,r);return nil
	}))
	if e!=nil||ae!=nil||end!=at||last!=prev||n!=count{
		return OrdinaryRedoPlan{},errors.Join(errors.New("ordinary redo plan suffix is incomplete or not proven"),e,ae)
	}
	plan.EndOffset,plan.EndSeq,plan.Units,plan.Frames=at,prev,len(pending),n
	plan.SuffixSHA256=hex.EncodeToString(h.Sum(nil))
	return plan,nil
}

'''
assert s.count(where)==1;s=s.replace(where,code+where)
a='''	switch args[0] {
	case "cursor":
		runJournalCursor(args[1:])'''
b='''	switch args[0] {
	case "redo-plan":
		fs:=flag.NewFlagSet("journal redo-plan",flag.ExitOnError)
		root:=fs.String("store","./zeros3-data","path to an offline existing store")
		fs.Parse(args[1:])
		report,err:=inspectOrdinaryRedo(*root)
		if err!=nil{log.Fatalf("zeros3: journal redo-plan: %v",err)}
		data,_:=json.MarshalIndent(report,"","  ")
		fmt.Println(string(data))
	case "cursor":
		runJournalCursor(args[1:])'''
assert s.count(a)==1;s=s.replace(a,b)
s=s.replace('zeros3: journal: want inspect, cursor, seal, unseal or salvage','zeros3: journal: want inspect, cursor, redo-plan, seal, unseal or salvage',1)
p.write_text(s)
