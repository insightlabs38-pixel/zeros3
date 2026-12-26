from pathlib import Path
s=Path('/tmp/zs-base207/zeros3.go').read_text()
needle='''	Commitment string `json:"commitment,omitempty"` // of the generation; of a snapshot the SHA-256 of its descriptor'''
assert s.count(needle)==1
s=s.replace(needle,needle+'''
    VersionHead string `json:"version_head_sha256,omitempty"` // source logical current S3 version/marker identity, not full history
''',1)
needle='''	m.Generation, m.Commitment, m.Made, m.Files, m.Bytes, m.Expected = 0, "", false, 0, 0, nil'''
assert s.count(needle)==1
s=s.replace(needle,needle+'\n m.VersionHead=""',1)
needle='''		if _, err := decodeHexSHA256(m.Commitment); err != nil || !validSnapshotUUID(m.ID) || (m.Kind != "snapshot") != (m.Generation > 0) {'''
assert s.count(needle)==1
s=s.replace(needle,'''        if m.VersionHead!=""&&(m.Kind!="snapshot"||!rootCommitment(m.VersionHead)){return nil,fmt.Errorf("capture: invalid version-head identity for %q",m.Name)}
'''+needle,1)
needle='''	views  []*nsView[*objectEntry] // by member; nil for others'''
assert s.count(needle)==1
s=s.replace(needle,needle+'''
    histories []*nsView[[]*historyVersionEntry] // same cut, only versioned capture snapshot members
''',1)
needle='''view: view, takes: make([]*scopeTake, len(ms))}'''
assert s.count(needle)==1
s=s.replace(needle,'''view: view, takes: make([]*scopeTake, len(ms)),histories:make([]*nsView[[]*historyVersionEntry],len(ms))}''',1)
a=s.index('func (s *Store) captureLook(');b=s.index('func (m *CaptureMember) listPrefix()',a)
t=s[a:b]
t=t.replace('if _, ok := s.buckets[m.Bucket]; !ok {','b:=s.buckets[m.Bucket]\n if b==nil {',1)
needle='''		c.views[i], c.free = v, append(c.free, done)'''
assert needle in t
t=t.replace(needle,needle+'''
        if c.histories!=nil&&b.versions{
          hv,release,e:=s.nsHistoryView(nsKey(m.Bucket,m.listPrefix()))
          if e!=nil{return e}
          c.histories[i],c.free=hv,append(c.free,release)
        }
''',1)
s=s[:a]+t+s[b:]
a=s.index('func (s *Store) captureSnapshot(m *CaptureMember')
b=s.index('// captureUndo',a)
t=s[a:b]
needle='''	d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion'''
assert needle in t
t=t.replace(needle,'''    if hv:=c.histories[i];hv!=nil{
      if m.VersionHead,err=captureVersionHead(m,entries,hv);err!=nil{return err}
    }
'''+needle,1)
helper='''// captureVersionHead hashes the captured current object IDs plus the
// latest visible history identity of absent names, in canonical key order.
// No physical placement, bucket lifetime, full history, or wall-clock value
// enters this source logical receipt. A marker has a distinct domain tag.
func captureVersionHead(m *CaptureMember, entries []snapshotEntryV1, hv *nsView[[]*historyVersionEntry])(string,error){
 h:=sha256.New()
 enc:=json.NewEncoder(h)
 if err:=enc.Encode([]string{"zeros3-s3-version-head-v1",m.Bucket,m.listPrefix()});err!=nil{return "",err}
 lo:=[]byte(nsKey(m.Bucket,m.listPrefix()))
 next:=func()bool{return hv.next()&&bytes.HasPrefix(hv.key,lo)}
 present:=next()
 for i:=0;i<len(entries)||present;{
   key:=""
   if present{key=string(hv.key[len(m.Bucket)+1:])}
   if i<len(entries)&&(!present||entries[i].Key<=key){
     v:=&entries[i]
     if err:=enc.Encode([]string{v.Key,"object",v.ManifestUUID,v.ManifestSHA256});err!=nil{return "",err}
     if present&&v.Key==key{present=next()}
     i++;continue
   }
   rows,err:=hv.value();if err!=nil{return "",err}
   if v:=versionNewest(rows);v!=nil{
     kind:="history-only";if versionMarker(v){kind="marker"}
     if err:=enc.Encode([]string{key,kind,v.versionID,hex.EncodeToString(v.manifestSHA256[:])});err!=nil{return "",err}
   }
   present=next()
 }
 if hv.err!=nil{return "",hv.err}
 return hex.EncodeToString(h.Sum(nil)),nil
}

'''
s=s[:a]+helper+t+s[b:]
needle='''	defer c.release()
	if err := c.settle(); err != nil {'''
assert s.count(needle)==2
s=s.replace(needle,'''    defer c.release()
    fireTestHook(hookCaptureVersionCut)
	if err := c.settle(); err != nil {''',1)
s=s.replace('var errCaptureMoved =','const hookCaptureVersionCut="capture-version-cut"\n\nvar errCaptureMoved =',1)
Path('/tmp/zs-resume/studies/1759/modified.go.txt').write_text(s)
