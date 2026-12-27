package main
import("bytes";"crypto/sha256";"fmt";"os";"slices";"testing";"time")
func TestBacklogAtomicRecoveryNamespace2399(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base235/zeros3.go");must(e);if fmt.Sprintf("%x",sha256.Sum256(raw))!="f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69"{t.Fatal("owner")}
 for _,n:=range []int{2,32}{t.Run(fmt.Sprint(n),func(t *testing.T){
  s,e:=OpenStore(t.TempDir());must(e);defer s.Close();names:=make([]string,n)
  for i:=range n{b:=fmt.Sprintf("bucket-%03d",i);names[i]=b;must(s.CreateBucket(b));if i%2==0{must(s.KeepVersions(b))};var req TransactionRequest;req.Version=1
   for j:=range 64{at:=(i*7719+j*1303)%(len(raw)-1024);v:=string(raw[at:at+1024]);req.Do=append(req.Do,TransactionChange{Put:fmt.Sprintf("s3://%s/key-%03d",b,j),Text:&v})}
   _,e:=s.Transact(t.Context(),req);must(e)
  }
  commit:=func(tag string){v:=tag+string(raw[1000:2000]);q:=TransactionRequest{Version:1,Do:[]TransactionChange{{Put:"s3://"+names[0]+"/key-000",Text:&v},{Put:"s3://"+names[1]+"/key-000",Text:&v}}};r,e:=s.Transact(t.Context(),q);must(e);if r.Written!=2{t.Fatal("actual atomic pair",r)}}
  states:=func(p *RecoveryPlan)map[string]string{out:=map[string]string{};for _,r:=range p.Roots{if r.Kind=="bucket"{out[r.ID]=r.Commitment}};return out}
  before,e:=s.recoveryState();must(e);old:=states(before)
  _,seq:=s.journalEnd();if before.JournalSeq!=seq{t.Fatal("native initial frontier")}
  a,e:=s.scopeNow(names[0],"");must(e);commit("after-first-root");b,e:=s.scopeNow(names[1],"");must(e)
  after,e:=s.recoveryState();must(e);newer:=states(after)
  if a.state!=old[names[0]]||b.state!=newer[names[1]]||a.state==newer[names[0]]||b.state==old[names[1]]||after.JournalSeq<=seq{t.Fatal("actual cross-root moment proof")}
  // Capture stable views at one committed namespace point, not materialize while holding commitMu.
  type cutItem struct{x *scopeState;objs *nsView[*objectEntry];hist *nsView[[]*historyVersionEntry];releases []func();uploads int}
  var items []cutItem;start:=time.Now();s.commitMu.Lock();s.mu.Lock();cutSeq:=s.journal.nextSeq-1
  for _,name:=range names{
   x:=&scopeState{bucket:name};bk:=s.buckets[name];at:=bk.createdAt;x.bucketCreated=&at;if bk.versions{x.versioning=versioningEnabled};rules:=bk.lifecycle.record();x.lifecycle=&rules;x.d=snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SourceBucket:name,CreatedAt:time.Now().UTC()}
   lo:=nsKey(name,"");objs,release,e:=s.nsObjectView(lo);if e!=nil{s.mu.Unlock();s.commitMu.Unlock();t.Fatal(e)}
   hist,releaseHist,e:=s.nsHistoryView(lo);if e!=nil{release();s.mu.Unlock();s.commitMu.Unlock();t.Fatal(e)}
   item:=cutItem{x:x,objs:objs,hist:hist,releases:[]func(){release,releaseHist}}
   for _,u:=range s.uploads{if u.bucket==name{item.uploads++}};items=append(items,item)
  }
  s.mu.Unlock();s.commitMu.Unlock();held:=time.Since(start)
  defer func(){for _,item:=range items{for _,f:=range item.releases{f()}}}()
  if cutSeq!=after.JournalSeq{t.Fatal("capture frontier")}
  // A later committed transaction occurs before any materialization.
  commit("after-capture");latest,e:=s.recoveryState();must(e);latestStates:=states(latest);if latest.JournalSeq<=cutSeq{t.Fatal("actual later commit")}
  start=time.Now();for _,item:=range items{x:=item.x;bucket:=x.bucket;lo:=nsKey(bucket,"");hist:=item.hist
   for hist.next()&&bytes.HasPrefix(hist.key,[]byte(lo)){l,e:=hist.value();must(e);bySeq:=func(a,b *historyVersionEntry)int{if a.seq<b.seq{return -1};if a.seq>b.seq{return 1};return 0};if !slices.IsSortedFunc(l,bySeq){l=slices.SortedFunc(slices.Values(l),bySeq)};key:=string(hist.key[len(bucket)+1:]);for _,v:=range l{x.rows=append(x.rows,scopeRow{snapshotEntryV1{key,v.manifestUUID,fmt.Sprintf("%x",v.manifestSHA256),v.size,v.etag,v.contentType},v.versionID,v.archivedAt.UTC(),v.reason})}}
   must(hist.err);x.d.Entries,e=s.snapshotEntriesOf(item.objs,bucket,"");must(e);if item.uploads>0{x.leftOut=&archiveLeftOut{Uploads:item.uploads}};x.state=x.digest()
   if x.state!=newer[bucket]{t.Fatal("exact captured native named bucket",bucket,x.state,newer[bucket])}
   if (bucket==names[0]||bucket==names[1])&&x.state==latestStates[bucket]{t.Fatal("not old cut")}
  }
  materialized:=time.Since(start);v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
  t.Logf("buckets=%d objects_per_bucket=64 per_root_mixed=true journal_old=%d journal_cut=%d journal_later=%d hold=%s materialize=%s exact_namespace_cut=true",n,seq,cutSeq,latest.JournalSeq,held,materialized)
 })}
}
