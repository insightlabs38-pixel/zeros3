from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def one(a,b):
 global s
 if s.count(a)!=1:raise ValueError((a[:100],s.count(a)))
 s=s.replace(a,b)
one('''	Prefix    string `json:"prefix,omitempty"`
	Snapshot  string `json:"snapshot,omitempty"` // of Prefix: every object below it is the version in this snapshot, and none is missing''','''	Prefix    string `json:"prefix,omitempty"`
	Snapshot  string `json:"snapshot,omitempty"` // of Prefix: every object below it is the version in this snapshot, and none is missing
	VersionHead string `json:"version_head_sha256,omitempty"` // of Prefix: exact versioned current/marker witness, not full history''')
one('''		if c.Tree+c.Volume != "" {
			continue
		}
		facts := 0''','''		if c.Tree+c.Volume != "" {
			if c.VersionHead!=""{return txnErr("condition %d: version head belongs to an object prefix",i)}
			continue
		}
		facts := 0''')
one('''		if c.Prefix != "" || c.Snapshot != "" {
			if !validSnapshotID(c.Snapshot) || c.Prefix == "" || c.Object != "" || c.Empty != "" || facts != 0 {
				return txnErr("condition %d: prefix goes with snapshot, and with nothing else", i)
			}
			continue
		}''','''		if c.Prefix != "" || c.Snapshot != "" || c.VersionHead!="" {
			ok:=c.Snapshot!=""&&c.VersionHead==""&&validSnapshotID(c.Snapshot)||c.Snapshot==""&&c.VersionHead!=""&&rootCommitment(c.VersionHead)
			if !ok || c.Prefix == "" || c.Object != "" || c.Empty != "" || facts != 0 {
				return txnErr("condition %d: prefix goes with either snapshot or version_head_sha256, and with nothing else", i)
			}
			continue
		}''')
one('''		if c.Prefix != "" {
			if err := p.asSnapshot(c.Prefix, p.snaps[c.Snapshot], fail); err != nil {
				return err
			}
			continue
		}''','''		if c.Prefix != "" {
			if c.VersionHead!=""{
				b,prefix,err:=transactionName(c.Prefix,true);if err!=nil{return err}
				got,err:=p.s.liveVersionHead(b,prefix);if err!=nil{return err}
				if !strings.EqualFold(got,c.VersionHead){return fail("%s has another version head witness",c.Prefix)}
			} else if err := p.asSnapshot(c.Prefix, p.snaps[c.Snapshot], fail); err != nil {
				return err
			}
			continue
		}''')
a='// captureVersionHead hashes the captured current object IDs plus the'
assert s.count(a)==1
s=s.replace(a,'''// liveVersionHead is the exact same logical identity as captureVersionHead,
// using paired native immutable cursors without materializing a descriptor.
// Held: commitMu, so the condition and eventual publication are one cut.
func (s *Store) liveVersionHead(bucket,prefix string)(string,error){
	lo:=nsKey(bucket,prefix)
	s.mu.Lock()
	b:=s.buckets[bucket]
	if b==nil||!b.versions{s.mu.Unlock();return "",fmt.Errorf("%w: bucket %s does not keep versions",errTransactionCond,bucket)}
	v,vd,e:=s.nsObjectView(lo);if e!=nil{s.mu.Unlock();return "",e}
	hv,hd,e:=s.nsHistoryView(lo);s.mu.Unlock();defer vd();if e!=nil{return "",e};defer hd()
	h:=sha256.New();enc:=json.NewEncoder(h)
	if e=enc.Encode([]string{"zeros3-s3-version-head-v1",bucket,prefix});e!=nil{return "",e}
	lob:=[]byte(lo)
	nextV:=func()bool{return v.next()&&bytes.HasPrefix(v.key,lob)}
	nextH:=func()bool{return hv.next()&&bytes.HasPrefix(hv.key,lob)}
	ov,oh:=nextV(),nextH()
	for ov||oh{
		if ov&&(!oh||bytes.Compare(v.key,hv.key)<=0){
			key:=string(v.key[len(bucket)+1:])
			x,e:=v.value();if e!=nil{return "",s.nsFailed(e)}
			if e=enc.Encode([]string{key,"object",x.manifestUUID,hex.EncodeToString(x.manifestSHA256[:])});e!=nil{return "",e}
			if oh&&bytes.Equal(v.key,hv.key){oh=nextH()}
			ov=nextV();continue
		}
		key:=string(hv.key[len(bucket)+1:])
		rows,e:=hv.value();if e!=nil{return "",s.nsFailed(e)}
		if x:=versionNewest(rows);x!=nil{
			kind:="history-only";if versionMarker(x){kind="marker"}
			if e=enc.Encode([]string{key,kind,x.versionID,hex.EncodeToString(x.manifestSHA256[:])});e!=nil{return "",e}
		}
		oh=nextH()
	}
	if e=s.nsFailed(cmp.Or(v.err,hv.err));e!=nil{return "",e}
	return hex.EncodeToString(h.Sum(nil)),nil
}

'''+a)
Path(sys.argv[2]).write_text(s)
