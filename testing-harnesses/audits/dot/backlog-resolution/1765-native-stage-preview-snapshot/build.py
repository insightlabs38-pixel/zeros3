from pathlib import Path
s=Path('/tmp/zs-base207/zeros3.go').read_text()
needle='''	Prepared string `json:"prepared,omitempty"` // commit: only if this is what check reported'''
assert s.count(needle)==1
s=s.replace(needle,needle+'''
    PreviewScope string `json:"preview_scope,omitempty"`
    PreviewSnapshot string `json:"preview_snapshot,omitempty"`
''',1)
needle='''	Dropped *StageDropped `json:"dropped,omitempty"`'''
assert s.count(needle)==1
s=s.replace(needle,needle+'''
    Preview *StagePreview `json:"preview,omitempty"`
''',1)
a='// StageRow is one staged change.'
helper='''// StagePreview names a durable ordinary snapshot of a named base plus
// its staged changes. It does not promise the later live partial merge.
type StagePreview struct {
 Scope string `json:"scope"`
 Base string `json:"base"`
 Snapshot string `json:"snapshot"`
 Commitment string `json:"commitment"`
 ObjectIntent string `json:"object_intent_sha256"`
 Objects int `json:"objects"`
 Bytes int64 `json:"bytes"`
 Whole bool `json:"whole,omitempty"`
 Stale bool `json:"stale,omitempty"`
}
'''
s=s.replace(a,helper+a,1)
# Add op to dispatch
needle='''	case "check":
		return s.stageCheck(ctx, r)'''
assert s.count(needle)==1
s=s.replace(needle,'''    case "preview":
      return s.stagePreview(r,q)
'''+needle,1)
a=s.index('// stageEdit changes rows:')
helper='''// stagePreview captures one named-base projection. The stage record is
// locked by StageDo; the immutable stage namespace view fixes its rows even
// if S3 writes continue. The returned snapshot is an ordinary independent
// root, not a stage-owned temporary snapshot or a commit reservation.
func (s *Store) stagePreview(r *StageRecord,q StageRequest)(*StageReport,error){
 bucket,prefix,e:=parseS3DirURI(q.PreviewScope)
 if e!=nil||!validSnapshotRetryID(q.PreviewSnapshot){return nil,stageErr("preview needs an exact stage scope and snapshot UUID")}
 scope:=scopeName(bucket,prefix)
 i:=slices.IndexFunc(r.Scopes,func(x StageScope)bool{return x.Scope==scope})
 if i<0{return nil,stageErr("%s is not a scope of the stage",scope)}
 defer s.beginOp()()
 sc:=r.Scopes[i]
 base,e:=s.SnapshotOpenView(sc.Base);if e!=nil{return nil,e};defer base.Close()
 if base.d.SourceBucket!=bucket||base.d.SourcePrefix!=prefix{return nil,stageErr("base does not name the requested scope")}
 b, list:=sc.split()
 stageBucket:=stagePrefix+r.ID
 lo:=nsKey(stageBucket,"")
 s.mu.Lock()
 v,done,e:=s.nsObjectView(lo)
 s.mu.Unlock()
 if e!=nil{return nil,e};defer done()
 type edit struct{row *snapshotEntryV1;gone bool}
 changes:=map[string]edit{}
 h:=sha256.New()
 for v.next()&&bytes.HasPrefix(v.key,[]byte(lo)){
   raw:=string(v.key[len(stageBucket)+1:])
   if raw==stageRecordKey||raw==stageGoneKey{continue}
   bk,key,gone,ok:=stageName(raw)
   if !ok||r.scopeOf(bk,key)<0{return nil,stageErr("%q is outside the stage's scopes",raw)}
   var n [8]byte
   binary.LittleEndian.PutUint64(n[:],uint64(len(raw)));h.Write(n[:]);io.WriteString(h,raw)
   obj,e:=v.value();if e!=nil{return nil,s.nsFailed(e)}
   if !gone{h.Write(obj.manifestSHA256[:])}
   if bk!=b||!strings.HasPrefix(key,list){continue}
   x:=changes[key]
   if gone{x.gone=true}else{row:=snapshotEntryOf(key,obj);x.row=&row}
   changes[key]=x
 }
 if e=s.nsFailed(v.err);e!=nil{return nil,e}
 for _,sc:=range r.Scopes{fmt.Fprintf(h,"%s\\x00%s\\x00%v\\n",sc.Scope,sc.Base,sc.Whole)}
 keys:=slices.Sorted(maps.Keys(changes))
 entries:=make([]snapshotEntryV1,0,len(base.d.Entries))
 for i,j:=0,0;i<len(base.d.Entries)||j<len(keys);{
   if i<len(base.d.Entries)&&(j==len(keys)||base.d.Entries[i].Key<keys[j]){
      entries=append(entries,base.d.Entries[i]);i++;continue
   }
   key:=keys[j];x:=changes[key];j++
   if i<len(base.d.Entries)&&base.d.Entries[i].Key==key{i++}
   if x.row!=nil{entries=append(entries,*x.row)}
 }
 // A caller-supplied stable ID is idempotent only for the identical scope
 // and immutable projection. Preserve the original timestamp on retry.
 d:=snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:q.PreviewSnapshot,CreatedAt:time.Now().UTC(),SourceBucket:bucket,SourcePrefix:prefix,Entries:entries}
 if old,_,e:=s.readSnapshotFrame(d.SnapshotID);e==nil{
   if old.SourceBucket!=bucket||old.SourcePrefix!=prefix||!slices.Equal(old.Entries,entries){return nil,stageErr("snapshot %s is another projection",d.SnapshotID)}
   d.CreatedAt=old.CreatedAt
 }else if !errors.Is(e,errNoSuchSnapshot){return nil,e}
 frame,e:=encodeSnapshotDescriptor(d);if e!=nil{return nil,e}
 if e=s.ownDerived("bucket",bucket,"snapshot",d.SnapshotID);e!=nil{return nil,e}
 offer,e:=s.snapshotImport(d,frame,base);if e!=nil{return nil,e}
 if offer.Status!="present"&&offer.Status!="imported"{return nil,stageErr("preview snapshot has unavailable manifests")}
 sum:=sha256.Sum256(frame)
 summary:=summarizeSnapshot(d)
 p:=&StagePreview{Scope:scope,Base:sc.Base,Snapshot:d.SnapshotID,Commitment:hex.EncodeToString(sum[:]),ObjectIntent:hex.EncodeToString(h.Sum(nil)),Objects:len(entries),Bytes:summary.LogicalBytes,Whole:sc.Whole,Stale:sc.Stale}
 res,e:=s.stageShow(r);if e!=nil{return nil,e}
 res.Preview=p;res.Present=offer.Status=="present"
 return res,nil
}

'''
s=s[:a]+helper+s[a:]
needle='''  check ID                        read and verify all of it: would it commit now? Prints "prepared"'''
assert s.count(needle)==1
s=s.replace(needle,'''  preview [-snapshot ID] ID s3://BUCKET[/PREFIX]   durable named-base overlay snapshot, not a later live-merge guarantee
'''+needle,1)
needle='''	case "check", "commit", "rebase", "extend", "discard":'''
assert s.count(needle)==1
s=s.replace(needle,'''    case "preview":
      want(len(a)==2)
      q.PreviewScope,q.PreviewSnapshot=a[1],cmp.Or(*snap,newUUIDv7())
      call()
'''+needle,1)
Path('/tmp/zs-resume/studies/1765/modified.go.txt').write_text(s)
