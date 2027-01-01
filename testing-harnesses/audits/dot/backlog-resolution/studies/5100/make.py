from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,a[:120]
 s=s.replace(a,b,1)
sub('d.Compose, d.RootTransfer = composeVersion, []string{volumeKind.name(), fileTreeKind.name(), "snapshot", "catalog", "history"}','d.Compose, d.RootTransfer = composeVersion, []string{volumeKind.name(), fileTreeKind.name(), recordKind.name(), "snapshot", "catalog", "history"}')
sub('// RootImport publishes r if the store holds all of it, and otherwise says what it lacks.', '''// parseTransferRoot extends only the root-transfer protocol, not older volume/tree-only consumers.
func parseTransferRoot(raw []byte)(*bundleRoot,error){
	r,err:=parseTypedRoot(raw)
	if err==nil{return r,nil}
	rec,e:=parseRecordsRoot(raw)
	if e!=nil{return nil,err}
	return &bundleRoot{kind:recordKind,id:rec.ID,gen:rec.Gen,commit:rec.commit,rec:rec},nil
}

// rootImportRecords uses the native record writer lock, exact destination base
// and ordinary record admission, over the existing chunk negotiation. It is
// available only to the store's administrator; owner-scoped record exports
// retain their separately checked admission protocol.
func(s *Store) rootImportRecords(r *bundleRoot,base uint64,baseCommit [32]byte,as,from string,o *owner)(res RootOffer,err error){
	if o!=nil{return res,errNoSuchRecords}
	if isOwnerID(r.id){return res,fmt.Errorf("%w: reserved collection ID",errRecords)}
	at,err:=parseRootCursor(from);if err!=nil{return res,err}
	id,gen,commit:=r.id,r.gen,r.commit
	if as!=""{
		if base!=0||!validSnapshotUUID(as)||isOwnerID(as)||as==id{return res,fmt.Errorf("%w: a new record collection needs a distinct ID and no base",errRecords)}
		id,gen=as,1
	}
	defer s.recLock(id)()
	defer s.beginOp()()
	defer s.maintTouch()
	have,e:=s.RecordsRootAt(id,gen)
	if e==nil{
		if as!=""&&have.OriginID==r.id&&have.OriginGen==r.gen&&have.Origin==r.commit{commit=have.commit}
		if have.commit!=commit{return res,errRecordsConflict}
		return RootOffer{Status:"present",Kind:"records",ID:id,Generation:gen,Commitment:hex.EncodeToString(commit[:])},nil
	}else if !errors.Is(e,errNoSuchRecords){return res,e}
	head,e:=s.RecordsRootAt(id,0)
	var br *bundleRoot
	if errors.Is(e,errNoSuchRecords){
		if base!=0{return res,fmt.Errorf("%w: record transfer lacks its base",errNoSuchRecords)}
	}else if e!=nil{return res,e
	}else{
		if base==0||head.Gen!=base||head.commit!=baseCommit||r.rec.ParentGen!=base||r.rec.Parent!=baseCommit||r.gen<=base{
			return res,fmt.Errorf("%w: record transfer must follow the exact destination head",errRecordsConflict)
		}
		br=&bundleRoot{kind:recordKind,id:head.ID,gen:head.Gen,commit:head.commit,rec:head}
	}
	res=RootOffer{Status:"missing",Kind:"records",ID:id,Generation:gen,Commitment:hex.EncodeToString(commit[:])}
	miss,next,err:=s.rootMissing(r,br,at,nil)
	if err==nil&&len(miss)==0&&(at!=nil||next!=nil){miss,next,err=s.rootMissing(r,br,nil,nil)}
	if err!=nil{return res,err}
	if len(miss)>0{
		res.Next=next.String()
		for _,c:=range miss{res.Missing=append(res.Missing,syncChunkDescriptor{hex.EncodeToString(c.sum[:]),c.n})}
		return res,nil
	}
	n:=*r.rec
	if as!=""{
		n.ID,n.Gen,n.ParentGen,n.Parent,n.Created=id,1,0,[32]byte{},time.Now().UTC()
		n.OriginID,n.OriginGen,n.Origin=r.id,r.gen,r.commit
	}
	n.seal()
	if as==""&&n.commit!=r.commit{return res,errRecordsRoot}
	if err:=s.recAdmit(&n);err!=nil{return res,err}
	if err:=s.recPublish(&n);err!=nil{return res,err}
	res.Status,res.Commitment="imported",hex.EncodeToString(n.commit[:])
	return res,nil
}

// RootImport publishes r if the store holds all of it, and otherwise says what it lacks.''')
sub('r, err := parseTypedRoot(raw)\n\tif err != nil {\n\t\treturn res, err\n\t}\n\tat, err := parseRootCursor(from)','r, err := parseTransferRoot(raw)\n\tif err != nil {\n\t\treturn res, err\n\t}\n\tif r.rec!=nil{return s.rootImportRecords(r,base,baseCommit,as,from,o)}\n\tat, err := parseRootCursor(from)')
sub('return s.holdUnder(volKey(r.id, r.gen), token, func() (func() error, error) {\n\t\tif r.vol != nil {','''if r.rec!=nil{
		return s.holdUnder("records:"+volKey(r.id,r.gen),token,func()(func()error,error){
			rd,err:=s.RecordsOpen(r.id,r.gen);if err!=nil{return nil,err};return rd.Close,nil
		})
	}
	return s.holdUnder(volKey(r.id, r.gen), token, func() (func() error, error) {
		if r.vol != nil {''')
sub('parseVolQuery(rawQuery, "volume", "tree", "generation", "hold", "base", "base_commitment", "as", "from")','parseVolQuery(rawQuery, "volume", "tree", "records", "generation", "hold", "base", "base_commitment", "as", "from")')
sub('''k, id := volumeKind, q.q.Get("volume")
		if id == "" {
			k, id = fileTreeKind, q.q.Get("tree")
		}
		var root *bundleRoot''','''k, id := volumeKind, q.q.Get("volume")
		if rid:=q.q.Get("records");rid!=""{
			if o!=nil{err=errNoSuchRecords;break}
			if id!=""||q.q.Get("tree")!=""{err=fmt.Errorf("%w: name one root",errVolumeArgument);break}
			k,id=recordKind,rid
		}else if id == "" {
			k, id = fileTreeKind, q.q.Get("tree")
		}
		var root *bundleRoot''')
sub('r, err := parseTypedRoot(raw)\n\tif err == nil && (r.kind != cfg.Kind || r.id != cfg.ID)','r, err := parseTransferRoot(raw)\n\tif err == nil && (r.kind != cfg.Kind || r.id != cfg.ID)')
sub('if h, herr = parseTypedRoot(head); herr == nil && h.gen < r.gen {','if h, herr = parseTransferRoot(head); herr == nil && h.gen < r.gen {')
sub('r, err = parseTypedRoot(raw)\n\t\t}\n\t\tif err != nil {\n\t\t\treturn err\n\t\t}\n\t\tif r.gen != gen || r.commit != parent','r, err = parseTransferRoot(raw)\n\t\t}\n\t\tif err != nil {\n\t\t\treturn err\n\t\t}\n\t\tif r.kind!=cfg.Kind||r.gen != gen || r.commit != parent')
sub('func runTransfer(args []string) {','''// transferRecordChain first proves a retained exact lineage from the receiver's
// head to the target. The native root protocol then transfers each necessary
// generation in order; a retry continues from the last published member.
func transferRecordChain(cfg rootTransferConfig)(res RootTransferResult,err error){
	if cfg.AsNew{return transferRoot(cfg)}
	sd,e:=discoverRootPeer(cfg.Source);if e!=nil{return res,e}
	dd,e:=discoverRootPeer(cfg.Dest);if e!=nil{return res,e}
	if !slices.Contains(sd.RootTransfer,"records")||!slices.Contains(dd.RootTransfer,"records"){return res,fmt.Errorf("%w: both stores must offer record transfer",errRecords)}
	q:=url.Values{"records":{cfg.ID},"generation":{fmt.Sprint(cfg.Generation)}}
	raw,e:=rootCall(cfg.Source,http.MethodGet,q,nil,nil);if e!=nil{return res,e}
	target,e:=parseTransferRoot(raw);if e!=nil||target.kind!=recordKind||target.id!=cfg.ID{return res,fmt.Errorf("%w: source record root",errRecords)}
	cfg.Generation=target.gen
	raw,e=rootCall(cfg.Dest,http.MethodGet,url.Values{"records":{cfg.ID}},nil,nil)
	var no *peerRefusal
	if errors.As(e,&no)&&no.status==http.StatusNotFound{return transferRoot(cfg)}
	if e!=nil{return res,e}
	head,e:=parseTransferRoot(raw);if e!=nil||head.kind!=recordKind||head.id!=cfg.ID{return res,fmt.Errorf("%w: destination record root",errRecords)}
	if head.gen>=target.gen{return transferRoot(cfg)}
	chain:=[]uint64{}
	cur:=target
	for cur.gen>head.gen{
		chain=append(chain,cur.gen)
		g,p:=cur.parent()
		if g==head.gen&&p==head.commit{break}
		if g<=head.gen||g>=cur.gen{return res,fmt.Errorf("%w: no exact retained record lineage",errRecordsConflict)}
		raw,e=rootCall(cfg.Source,http.MethodGet,url.Values{"records":{cfg.ID},"generation":{fmt.Sprint(g)}},nil,nil)
		if e!=nil{return res,e}
		cur,e=parseTransferRoot(raw)
		if e!=nil||cur.kind!=recordKind||cur.id!=cfg.ID||cur.gen!=g||cur.commit!=p{return res,fmt.Errorf("%w: record parent changed",errRecordsConflict)}
	}
	res.Base=head.gen
	for _,g:=range slices.Backward(chain){
		cfg.Generation=g
		x,e:=transferRoot(cfg)
		if e!=nil{return res,e}
		res.RootOffer=x.RootOffer
		res.Chunks+=x.Chunks;res.Bytes+=x.Bytes;res.Wire+=x.Wire;res.Rounds+=x.Rounds
	}
	return res,nil
}

func runTransfer(args []string) {''')
sub('snap := f.String("snapshot", "", "snapshot ID")\n\tgen := f.Uint64("gen", 0, "generation (0: the head)")','snap := f.String("snapshot", "", "snapshot ID")\n\trecords := f.String("records", "", "record collection UUID")\n\tgen := f.Uint64("gen", 0, "generation (0: the head)")')
sub('{-volume UUID | -tree UUID | -snapshot ID}', '{-volume UUID | -tree UUID | -records UUID | -snapshot ID}')
sub('archiveSources(*volume != "", *tree != "", *snap != "") != 1','archiveSources(*volume != "", *tree != "", *snap != "", *records != "") != 1')
sub('''if *tree != "" {
			cfg.Kind, cfg.ID = fileTreeKind, *tree
		} else if *snap != "" {
			cfg.Snapshot, cfg.ID = true, *snap
		}
		var res RootTransferResult
		if res, err = transferRoot(cfg); err == nil {''','''if *tree != "" {
			cfg.Kind, cfg.ID = fileTreeKind, *tree
		} else if *records != "" {
			cfg.Kind,cfg.ID=recordKind,*records
		} else if *snap != "" {
			cfg.Snapshot, cfg.ID = true, *snap
		}
		var res RootTransferResult
		send:=transferRoot;if cfg.Kind==recordKind{send=transferRecordChain}
		if res, err = send(cfg); err == nil {''')
sub('''if err := captureRecordsMember(c.Members); err != nil { // a collection moves by its own export (DF239)
		return out, err
	}
	since := map[string]string{}''','''since := map[string]string{}''')
sub('cfg.Kind = map[string]*rootKind{"volume": volumeKind, "tree": fileTreeKind}[kind]','cfg.Kind = map[string]*rootKind{"volume": volumeKind, "tree": fileTreeKind, "records":recordKind}[kind]')
sub('cfg.Kind = map[string]*rootKind{"volume": volumeKind, "tree": fileTreeKind, "records":recordKind}[kind]\n\t\t}\n\t\tr, err := transferRoot(cfg)','cfg.Kind = map[string]*rootKind{"volume": volumeKind, "tree": fileTreeKind, "records":recordKind}[kind]\n\t\t}\n\t\tsend:=transferRoot;if cfg.Kind==recordKind{send=transferRecordChain}\n\t\tr, err := send(cfg)')
# Records errors carry the native status (in particular absence is 404, not
# InternalError). writeRecordsError delegates all older volume errors unchanged.
a=s.index('func (srv *Server) handleRoot(');b=s.index('// ---- clients',a);x=s[a:b];assert x.count('writeVolumeError(w, err)')==1;x=x.replace('writeVolumeError(w, err)','writeRecordsError(w, err)');s=s[:a]+x+s[b:]
p.write_text(s)
