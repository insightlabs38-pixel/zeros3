from pathlib import Path
s=Path('/tmp/zs-resume/studies/1736/final/zeros3.go').read_text()
needle='''	Changes       int    `json:"changes"`'''
assert s.count(needle)==1
s=s.replace(needle,needle+'''
    Typed []StagePortableTyped `json:"typed,omitempty"`
''',1)
a=s.index('type stagePortableObject struct')
helper='''// StagePortableTyped binds a typed participant by its order and kind;
 // the local IDs and generations are audit context, not portable identity.
type StagePortableTyped struct {
 Index int `json:"index"`
 Kind string `json:"kind"`
 Target string `json:"target"`
 Staged string `json:"staged"`
 BaseGeneration uint64 `json:"base_generation"`
 StagedGeneration uint64 `json:"staged_generation"`
 BaseCommitment string `json:"base_commitment"`
 StagedCommitment string `json:"staged_commitment"`
 Before stagePortableRoot `json:"before"`
 After stagePortableRoot `json:"after"`
}
type stagePortableRoot struct{
 Data string `json:"data_sha256"`
 Allocation string `json:"allocation_sha256,omitempty"`
 Note string `json:"note_sha256,omitempty"`
}
type stagePortableCut struct{base,staged *bundleRoot}
func (s *Store) portableStageRoot(ctx context.Context,z *bundleRoot)(out stagePortableRoot,err error){
 if e:=ctx.Err();e!=nil{return out,e}
 if z.kind==fileTreeKind{
  r,e:=s.FileTreeOpenReader(z.id,z.gen);if e!=nil{return out,e};defer r.Close()
  if r.root.commit!=z.commit{return out,errStageMoved}
  sum,e:=r.Digest();if e!=nil{return out,e}
  out.Data=hex.EncodeToString(sum[:]);return out,ctx.Err()
 }
 r,e:=s.VolumeOpenReader(z.id,z.gen);if e!=nil{return out,e};defer r.Close()
 if r.root.commit!=z.commit{return out,errStageMoved}
 header:=binary.BigEndian.AppendUint64([]byte("zeros3-portable-volume-v1"),uint64(r.root.Size))
 header=append(header,r.root.geo.blockLog,r.root.geo.fanLog)
 h,a:=sha256.New(),sha256.New();h.Write(header);a.Write(header)
 bs:=r.root.geo.block();window:=max(bs,int64(1<<20))
 buf,zero:=make([]byte,window),make([]byte,bs)
 e=r.Extents(func(x VolumeExtent)error{
   if e:=ctx.Err();e!=nil{return e}
   end:=min(x.Off+x.Len,r.root.Size);if end<=x.Off{return nil}
   row:=binary.BigEndian.AppendUint64(nil,uint64(x.Off));row=binary.BigEndian.AppendUint64(row,uint64(end-x.Off))
   if x.Zero{a.Write(append(row,1));return nil}
   a.Write(append(row,0))
   for off:=x.Off;off<end;{
    if e:=ctx.Err();e!=nil{return e}
    n:=min(window,end-off)
    got,e:=r.ReadAt(buf[:n],off);if e!=nil{return e};if got!=int(n){return io.ErrUnexpectedEOF}
    for p:=int64(0);p<n;p+=bs{
      m:=min(bs,n-p);b:=buf[p:p+m];if bytes.Equal(b,zero[:m]){continue}
      sum:=sha256.Sum256(b);h.Write(binary.BigEndian.AppendUint64(nil,uint64(off+p)));h.Write(sum[:])
    }
    off+=n
   }
   return nil
 })
 if e!=nil{return out,e}
 note:=sha256.Sum256(r.root.Note)
 return stagePortableRoot{hex.EncodeToString(h.Sum(nil)),hex.EncodeToString(a.Sum(nil)),hex.EncodeToString(note[:])},nil
}

'''
s=s[:a]+helper+s[a:]
s=s.replace('Typed roots are\n// deliberately not silently omitted from an object-only receipt.','Typed roots use ordered roles and fully read logical data in separate receipts.\n// A matching portable receipt is never a local commit authorization.',1)
s=s.replace('if r.State != stageOpen || !time.Now().Before(r.Expires) || len(r.Roots) > 0 {\n\t\treturn nil, stageErr("portable intent requires an open object-only stage")','if r.State != stageOpen || !time.Now().Before(r.Expires) {\n\t\treturn nil, stageErr("portable intent requires an open stage")',1)
a=s.index('func (s *Store) PortableStageIntent');b=s.index('// StageDo carries out',a)
t=s[a:b]
needle='''	s.mu.Lock()
	if s.buckets[bucket] == nil {
		s.mu.Unlock()
		return nil, errNoSuchBucket
	}
	v, release, e := s.nsObjectView(lo)
	s.mu.Unlock()'''
assert needle in t
t=t.replace(needle,'''    var cuts []stagePortableCut
    var pins []func()
    defer func(){for _,drop:=range pins{drop()}}()
    v,release,e:=func()(*nsView[*objectEntry],func(),error){
      // Same root-publication then namespace lock order as captureLook.
      // Pin exact generations before releasing publication lock.
      s.vols.mu.Lock();defer s.vols.mu.Unlock()
      for _,y:=range r.Roots{
        if y.Kind!="volume"&&y.Kind!="tree"||!validSnapshotUUID(y.Target)||!validSnapshotUUID(y.Staged)||y.Generation==0{return nil,nil,stageErr("invalid typed stage member")}
        k:=ownRootKind(y.Kind)
        before,e:=s.typedRoot(k,y.Target,y.Generation);if e!=nil{return nil,nil,e}
        if hex.EncodeToString(before.commit[:])!=y.Commitment{return nil,nil,errStageMoved}
        after,e:=s.typedRoot(k,y.Staged,0);if e!=nil{return nil,nil,e}
        pins=append(pins,s.pinRoot(volKey(before.id,before.gen)),s.pinRoot(volKey(after.id,after.gen)))
        cuts=append(cuts,stagePortableCut{before,after})
      }
      s.mu.Lock();defer s.mu.Unlock()
      if s.buckets[bucket]==nil{return nil,nil,errNoSuchBucket}
      return s.nsObjectView(lo)
    }()''',1)
t=t.replace('if len(edits) == 0 {','if len(edits) == 0&&len(cuts)==0 {',1)
t=t.replace('defer release()','defer release()\n if len(cuts)>0{fireTestHook(hookPortableStageTypedCut)}',1)

needle='''	result.Portable = hex.EncodeToString(h.Sum(nil))
	return result, nil'''
assert needle in t
t=t.replace(needle,'''    if len(cuts)>0{
      // Keep the exact object-only v1 digest unchanged for old callers. For
      // typed stages, append a distinct canonical typed domain and only
      // ordered semantic roles, never local UUIDs or generation numbers.
      local:=sha256.New();io.WriteString(local,result.LocalPrepared)
      type role struct{Index int;Kind string;Before,After stagePortableRoot}
      roles:=make([]role,0,len(cuts))
      for i,c:=range cuts{
        y:=&r.Roots[i];io.WriteString(local,y.digest(c.staged))
        before,e:=s.portableStageRoot(ctx,c.base);if e!=nil{return nil,e}
        after,e:=s.portableStageRoot(ctx,c.staged);if e!=nil{return nil,e}
        result.Typed=append(result.Typed,StagePortableTyped{Index:i,Kind:y.Kind,Target:y.Target,Staged:y.Staged,BaseGeneration:c.base.gen,StagedGeneration:c.staged.gen,BaseCommitment:hex.EncodeToString(c.base.commit[:]),StagedCommitment:hex.EncodeToString(c.staged.commit[:]),Before:before,After:after})
        roles=append(roles,role{i,y.Kind,before,after})
      }
      result.LocalPrepared=hex.EncodeToString(local.Sum(nil))
      b,e:=json.Marshal(roles);if e!=nil{return nil,e}
      io.WriteString(h,"\\x00typed-stage-v1\\x00");h.Write(b)
    }
	result.Portable = hex.EncodeToString(h.Sum(nil))
	return result, nil''',1)
s=s[:a]+'const hookPortableStageTypedCut="portable-stage-typed-cut"\n\n'+t+s[b:]
Path('/tmp/zs-resume/studies/1774/modified.go.txt').write_text(s)
