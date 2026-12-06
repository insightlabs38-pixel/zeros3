#!/usr/bin/env python3
"""Stream exact flat snapshot summaries; keep paged catalogs unchanged."""
from pathlib import Path
import sys

s=Path(sys.argv[1]).read_text()
def edit(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
a='func (s *Store) scanSnapshotsWithPages(notePage func([32]byte)) (valid []snapshotDescriptorV1, issues []VerifyIssue) {'
edit(a,a+'''
 return s.scanSnapshotCatalog176(notePage,nil)
}

// A visit consumes each verified flat descriptor synchronously.
func(s *Store) scanSnapshotCatalog176(notePage func([32]byte),visit func(snapshotDescriptorV1))(valid []snapshotDescriptorV1,issues []VerifyIssue){
 var work bytes.Buffer''')
i=s.index('func(s *Store) scanSnapshotCatalog176(')
j=s.index('type snapshotPagesGCReport',i)
f=s[i:j]
a='data, rerr := readBoundedFile(filepath.Join(dir, name), maxSnapshotPayload+snapshotHeaderSize+4)'
assert f.count(a)==1
f=f.replace(a,'''path:=filepath.Join(dir,name)
  var data []byte
  var rerr error
  if visit!=nil{data,rerr=readSnapshotOwned113(path,maxSnapshotPayload+snapshotHeaderSize+4,&work)
  }else{data,rerr=readBoundedFile(path,maxSnapshotPayload+snapshotHeaderSize+4)}''')
a="valid = append(valid, d)"
assert f.count(a)==1
f=f.replace(a,"if visit==nil{valid=append(valid,d)}else{visit(d)}")
f+='''
// Bound retained scratch without changing the original over-limit
// sentinel or any bytes consumed by the native descriptor verifier.
func readSnapshotOwned113(path string,limit int64,b *bytes.Buffer)([]byte,error){
 f,e:=os.Open(path)
 if e!=nil{return nil,e}
 defer f.Close()
 b.Reset()
 _,e=io.CopyN(b,f,limit+1)
 if e==io.EOF{e=nil}
 out:=b.Bytes()
 if b.Cap()>1<<20{*b=bytes.Buffer{}}
 return out,e
}

'''
s=s[:i]+f+s[j:]
a='''descs, err := srv.store.listSnapshots()
	if err != nil {
		writeSyncError(w, http.StatusInternalServerError, "SnapshotCorrupt", err.Error())
		return
	}
	summaries := make([]snapshotSummary, len(descs))
	for i, d := range descs {
		summaries[i] = summarizeSnapshot(d)
	}'''
edit(a,'''summaries,err:=srv.store.listSnapshotSummaries176()
 if err!=nil{writeSyncError(w,http.StatusInternalServerError,"SnapshotCorrupt",err.Error());return}
''')
a='// readSnapshot looks up exactly one snapshot by ID'
edit(a,'''// listSnapshotSummaries176 never exposes a partial catalog.
func(s *Store) listSnapshotSummaries176()([]snapshotSummary,error){
 // The flat path is qualified independently. Paged stores retain the
 // original scan until repeated proof work has its own qualification.
 if slices.Contains(s.formatSnapshot().Features,snapshotPagesFeature){
  descs,e:=s.listSnapshots()
  if e!=nil{return nil,e}
  summaries:=make([]snapshotSummary,len(descs))
  for i,d:=range descs{summaries[i]=summarizeSnapshot(d)}
  return summaries,nil
 }
 s.snapshotMu.RLock()
 defer s.snapshotMu.RUnlock()
 summaries:=make([]snapshotSummary,0)
 _,issues:=s.scanSnapshotCatalog176(nil,func(d snapshotDescriptorV1){summaries=append(summaries,summarizeSnapshot(d))})
 if len(issues)>0{
  iss:=issues[0]
  return nil,fmt.Errorf("%w: %s: %s (and %d more issue(s))",errSnapshotCorrupt,iss.Subject,iss.Detail,len(issues)-1)
 }
 return summaries,nil
}

'''+a)
sys.stdout.write(s)
