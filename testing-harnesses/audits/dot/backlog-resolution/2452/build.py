from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
q='\tSettings   RecoverySettings `json:"settings"`\n\tRoots      []RecoveryRoot'
assert s.count(q)==1
s=s.replace(q,'\tSettings   RecoverySettings `json:"settings"`\n    ReplicaEvidence []replicaRecord `json:"historical_replica_evidence,omitempty"`\n\tRoots      []RecoveryRoot',1)
a=s.index('func readRecoveryPlan(');b=s.index('\n}\n',a)+2;f=s[a:b]
q='\treturn p, nil'
assert f.count(q)==1
f=f.replace(q,'    if err:=recoveryValidateReplicas(p.Store,p.ReplicaEvidence);err!=nil{return nil,err}\n'+q)
s=s[:a]+f+s[b:]
a=s.index('type RecoveryCheck struct {');b=s.index('\n}',a)
s=s[:b]+'\n\tReplicaEvidence string `json:"historical_replica_evidence,omitempty"`'+s[b:]
q='\tc := RecoveryCheck{Plan: p.Sum, Store: got.Store, Roots: len(p.Roots)}'
assert s.count(q)==1
s=s.replace(q,q+'\n    if len(p.ReplicaEvidence)>0{c.ReplicaEvidence="recorded historical evidence, not checked or applied"}',1)
a=s.index('func checkRecovery(planFile, dir string');b=s.index('\n}\n',a)+2;f=s[a:b]
q='func checkRecovery(planFile, dir string, accept ...string) (RecoveryCheck, error) {'
assert f.count(q)==1
f=f.replace(q,'''func checkRecovery(planFile,dir string,accept ...string)(RecoveryCheck,error){
 return checkRecoveryWithReplicas(planFile,dir,nil,accept...)
}
func checkRecoveryWithReplicas(planFile, dir string, files []string, accept ...string) (RecoveryCheck, error) {''',1)
q='\ts, err := OpenStoreShared(dir)'
f=f.replace(q,'''    var actual []replicaRecord
    if len(files)>0{
     if len(p.ReplicaEvidence)==0{return RecoveryCheck{},recErr("plan has no replica evidence declaration")}
     actual,err=recoveryReplicaFiles(p.Store,files)
     if err!=nil{return RecoveryCheck{},err}
    }
'''+q,1)
q='\treturn p.compare(got, accept...), nil'
assert f.count(q)==1
f=f.replace(q,'''    c:=p.compare(got,accept...)
    if len(files)>0{
      want,err:=json.Marshal(p.ReplicaEvidence);if err!=nil{return c,err}
      have,err:=json.Marshal(actual);if err!=nil{return c,err}
      c.ReplicaEvidence="supplied historical record declarations match; no replica contacted or activated"
      if !bytes.Equal(want,have){
       c.ReplicaEvidence="supplied historical record declarations differ; no replica contacted or activated"
       c.Different=append(c.Different,"historical replica evidence differs from the plan");c.Same=false
      }
    }
    return c,nil''',1)
helper='''
// recoveryReplicaFiles imports only explicit historical evidence records.
// It never consumes replicaConfig, credentials, paths or endpoints as data,
// never contacts a replica and does not assert current custody.
func recoveryReplicaFiles(store string,files []string)([]replicaRecord,error){
 var out []replicaRecord
 var total int64
 for _,path:=range files{
  b,err:=readBoundedFile(path,recoveryMaxBytes-total);if err!=nil{return nil,err}
  total+=int64(len(b));if total>recoveryMaxBytes{return nil,recErr("replica evidence exceeds plan size")}
  var r replicaRecord
  dec:=json.NewDecoder(bytes.NewReader(b));dec.DisallowUnknownFields()
  if err=dec.Decode(&r);err!=nil{return nil,err}
  var trailing json.RawMessage
  if err=dec.Decode(&trailing);err!=io.EOF{return nil,recErr("replica evidence has trailing JSON")}
  for i:=range r.Proofs{r.Proofs[i].At=r.Proofs[i].At.UTC();if !r.Proofs[i].OldestRead.IsZero(){r.Proofs[i].OldestRead=r.Proofs[i].OldestRead.UTC()}}
  out=append(out,r)
 }
 slices.SortFunc(out,recoveryReplicaOrder)
 if err:=recoveryValidateReplicas(store,out);err!=nil{return nil,err}
 return out,nil
}

func recoveryReplicaOrder(a,b replicaRecord)int{
 return cmp.Or(strings.Compare(a.Series,b.Series),strings.Compare(a.Source,b.Source),strings.Compare(a.Replica,b.Replica))
}

func recoveryValidateReplicas(store string,rs []replicaRecord)error{
 for i,r:=range rs{
  if r.Format!=replicaRecordFormat||r.Version!=1||!validSnapshotUUID(r.Series)||!validSnapshotUUID(r.Source)||!validSnapshotUUID(r.Replica)||r.Source==r.Replica||r.Source!=store&&r.Replica!=store{return recErr("replica evidence has invalid or unrelated store identities")}
  if i>0 && recoveryReplicaOrder(rs[i-1],r)>=0{return recErr("duplicate or unordered replica evidence")}
  for j,p:=range r.Proofs{
   if p.Generation==0||!isHexDigestSHA256(p.Commitment)||p.Commitment!=strings.ToLower(p.Commitment)||p.At.IsZero()||p.Chunks<0||p.Bytes<0||p.Since>=p.Generation||!p.OldestRead.IsZero()&&p.OldestRead.After(p.At)||j>0&&r.Proofs[j-1].Generation>=p.Generation{return recErr("replica evidence has invalid historical proof")}
  }
 }
 return nil
}

'''
s=s[:a]+helper+f+s[b:]
q='  plan -store DIR [-domain DIR ...] [ARCHIVE...] -out PLAN'
assert s.count(q)==1;s=s.replace(q,'  plan -store DIR [-domain DIR ...] [-replica-record FILE ...] [ARCHIVE...] -out PLAN',1)
q='  check -plan PLAN -store DIR [-unprotected]   compare a store with the plan: missing, different and extra roots, settings'
assert s.count(q)==1;s=s.replace(q,'  check -plan PLAN -store DIR [-unprotected] [-replica-record FILE ...] compare roots, settings and optional supplied historical replica records; never activates replicas',1)
a=s.index('func runRecoveryCmd(');b=s.index('\n}\n',a)+2;f=s[a:b]
q='var domains, protect stringsFlag'
assert f.count(q)==1;f=f.replace(q,'var domains, protect, replicaFiles stringsFlag\n    f.Var(&replicaFiles,"replica-record","explicit historical replica record, repeatable")',1)
q='\tf.Parse(args[1:])'
assert f.count(q)==1;f=f.replace(q,q+'\n    if len(replicaFiles)>0 && args[0]!="plan" && args[0]!="check"{usage()}',1)
q='\t\tp, err := makeRecoveryPlan(*dir, f.Args(), domains)\n\t\tfail(err)'
assert f.count(q)==1;f=f.replace(q,q+'\n        p.ReplicaEvidence,err=recoveryReplicaFiles(p.Store,replicaFiles)\n        fail(err)',1)
q='checkRecovery(*plan, *dir, accept...)'
assert f.count(q)==1;f=f.replace(q,'checkRecoveryWithReplicas(*plan,*dir,replicaFiles,accept...)',1)
s=s[:a]+f+s[b:]
Path(sys.argv[2]).write_text(s)
