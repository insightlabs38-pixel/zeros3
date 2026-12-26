from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
anchor='// ---- CLI ----------------------------------------------------------------------------\n\nconst captureUsage'
assert s.count(anchor)==1
s=s.replace(anchor,'''// CaptureApplyTarget maps one exact source capture member to a destination
// role. A snapshot currently takes its original bucket/prefix; a typed root
// takes a separate local ID with an explicit current-generation guard.
type CaptureApplyTarget struct {
	Member string `json:"member"`
	Bucket string `json:"bucket,omitempty"`
	Prefix string `json:"prefix,omitempty"`
	ID string `json:"id,omitempty"`
	Generation uint64 `json:"generation,omitempty"`
	Commitment string `json:"commitment,omitempty"`
}
type CaptureApplyMappedRequest struct {
	Version int `json:"version"`
	Series string `json:"series"`
	Generation uint64 `json:"generation"`
	Commitment string `json:"commitment"`
	Previous uint64 `json:"previous_generation,omitempty"`
	PreviousCommitment string `json:"previous_commitment,omitempty"`
	Targets []CaptureApplyTarget `json:"targets"`
	DryRun bool `json:"dry_run,omitempty"`
}
type CaptureApplyMappedResult struct {
	Series string `json:"series"`
	Generation uint64 `json:"generation"`
	Commitment string `json:"commitment"`
	Previous uint64 `json:"previous_generation,omitempty"`
	Result TransactionResult `json:"result"`
}
// CaptureApplyMapped publishes an imported capture into separately named
// local application roots, atomically. The imported series is not advanced.
// Empty or previous snapshot guards and exact typed local guards are explicit.
// It is a local operation; it does not synchronize publication at two stores.
func (s *Store) CaptureApplyMapped(ctx context.Context,q CaptureApplyMappedRequest) (_ *CaptureApplyMappedResult,err error) {
	if q.Version!=captureVersion||!validSnapshotUUID(q.Series)||q.Generation==0||q.Commitment==""||!rootCommitment(q.Commitment)||q.Previous==0&&q.PreviousCommitment!=""||q.Previous!=0&&(q.PreviousCommitment==""||!rootCommitment(q.PreviousCommitment))||len(q.Targets)==0||len(q.Targets)>captureMembers{return nil,capErr("mapped apply needs exact source witness and target bindings")}
	if s.sharedOpen{return nil,errors.New("capture: mapped apply needs writable local store")}
	if e:=ctx.Err();e!=nil{return nil,e}
	// Pin the record itself as well as its members. verify exact record
	// commitment before reading its immutable members; the transaction pins
	// the selected roots again through its ordinary native path.
	pin:=func(g uint64,want string)(*captureSide,func(),error){
		r,e:=s.FileTreeOpenReader(q.Series,g);if e!=nil{return nil,nil,e}
		if !strings.EqualFold(hex.EncodeToString(r.root.commit[:]),want){r.Close();return nil,nil,errVolumeConflict}
		x,e:=s.captureSideAt(q.Series,g);if e!=nil{r.Close();return nil,nil,e}
		return x,func(){x.hold.close();r.Close()},nil
	}
	to,done,e:=pin(q.Generation,q.Commitment);if e!=nil{return nil,e};defer done()
	var was *captureSide
	if q.Previous!=0{var release func();was,release,e=pin(q.Previous,q.PreviousCommitment);if e!=nil{return nil,e};defer release()}
	if len(q.Targets)!=len(to.members)||was!=nil&&len(was.members)!=len(to.members){return nil,capErr("mapped apply must bind every source role")}
	target:=map[string]CaptureApplyTarget{}
	for _,t:=range q.Targets{if _,ok:=target[t.Member];ok{return nil,capErr("duplicate role %s",t.Member)};target[t.Member]=t}
	blocked:=map[string]bool{q.Series:true}
	for _,m:=range to.members{if m.Kind!="snapshot"{blocked[m.ID]=true}}
	if was!=nil{for _,m:=range was.members{if m.Kind!="snapshot"{blocked[m.ID]=true}}}
	req:=TransactionRequest{Version:2,DryRun:q.DryRun}
	var scopes []string
	for _,m:=range to.members {
		t,ok:=target[m.Name];if !ok{return nil,capErr("missing mapped role %s",m.Name)}
		var old CaptureMember
		if was!=nil { i:=slices.IndexFunc(was.members,func(x CaptureMember)bool{return x.Name==m.Name});if i<0{return nil,capErr("previous capture has other roles")};old=was.members[i];if old.Kind!=m.Kind||old.Bucket!=m.Bucket||old.Prefix!=m.Prefix{return nil,capErr("previous role %s changed scope",m.Name)} }
		if m.Kind=="snapshot" {
			if t.Bucket!=m.Bucket||t.Prefix!=m.Prefix||t.ID!=""||t.Generation!=0||t.Commitment!=""{return nil,capErr("snapshot role %s must bind its exact source scope",m.Name)}
			if s.keepsVersions(m.Bucket){return nil,capErr("mapped versioned restore is not supported")}
			scopes=append(scopes,m.Bucket)
			at:="s3://"+m.Bucket+"/"+m.listPrefix()
			if was==nil{req.If=append(req.If,TransactionCondition{Empty:at})}else{req.If=append(req.If,TransactionCondition{Prefix:at,Snapshot:old.ID})}
			req.Do=append(req.Do,TransactionChange{RestorePrefix:at,Snapshot:m.ID})
			continue
		}
		if (m.Kind!="volume"&&m.Kind!="tree")||t.Bucket!=""||t.Prefix!=""||!validSnapshotUUID(t.ID)||blocked[t.ID]||t.Generation==0||t.Commitment==""||!rootCommitment(t.Commitment){return nil,capErr("typed role %s needs distinct local target and exact guard",m.Name)}
		blocked[t.ID]=true
		r:=TransactionRoot{Expect:t.Generation,Commitment:t.Commitment,From:&TransactionFrom{ID:m.ID,Generation:m.Generation,Commitment:m.Commitment}}
		if m.Kind=="volume"{r.Volume=t.ID}else{r.Tree=t.ID}
		req.Roots=append(req.Roots,r)
	}
	// Recheck versioning under the native transaction commit lock. A
	// concurrent enable must not make a partial/no-op prefix a versioned apply.
	req.mustUnversioned=scopes
	res,e:=s.Transact(ctx,req);if e!=nil{return nil,e}
	return &CaptureApplyMappedResult{Series:q.Series,Generation:q.Generation,Commitment:q.Commitment,Previous:q.Previous,Result:res},nil
}

'''+anchor)
old='  verify SERIES[@N]           read and check every byte (not with -endpoint)'
assert s.count(old)==1;s=s.replace(old,'  apply-map -store DIR [-plan] FILE  apply an exact imported capture to mapped local application roots\n'+old)
old='if cmd != "create" && cmd != "list" {'
# scope unique in capture CLI?
at=s.index("func runCapture(args []string)");before,after=s[:at],s[at:];assert old in after;s=before+after.replace(old,'if cmd != "create" && cmd != "list" && cmd != "apply-map" {',1)
old='''		switch cmd {
		case "delete":
			if remote {
				var r CapturePruned'''
assert s.count(old)==1;s=s.replace(old,'''		switch cmd {
		case "apply-map":
			if remote || *dir=="" || len(from)!=0 || f.NArg()!=1 {return nil,capErr("apply-map needs -store and one JSON file")}
			file,e:=os.Open(f.Arg(0));if e!=nil{return nil,e};defer file.Close()
			data,e:=readAllLimited(file,captureMax);if e!=nil{return nil,e}
			var req CaptureApplyMappedRequest
			if e=volJSON(data,&req);e!=nil{return nil,e}
			req.DryRun=req.DryRun||*plan
			return with(true,func(s *Store)(any,error){return s.CaptureApplyMapped(context.Background(),req)})
		case "delete":
			if remote {
				var r CapturePruned''')
# The existing extra hook grants stage-specific shut-bucket behavior. Do
# not use that hook for mapped operations.
a='roots  *rootTxn                       // Roots and the conditions on roots, staged'
assert s.count(a)==1;s=s.replace(a,a+'\n\tmustUnversioned []string // explicit mapped capture scope contract')
a='''	p := &transactionPlan{s: s, snaps: req.snaps, keys: map[string]*transactionKey{}}
	if err := req.names'''
assert s.count(a)==1
s=s.replace(a,'''	for _,b:=range req.mustUnversioned{if s.keepsVersions(b){return capErr("mapped versioned restore is not supported")}}
	p := &transactionPlan{s: s, snaps: req.snaps, keys: map[string]*transactionKey{}}
	if err := req.names''')
Path(sys.argv[2]).write_text(s)
