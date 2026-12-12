from pathlib import Path
import subprocess,sys
p=Path(sys.argv[2])
subprocess.run([sys.executable,str(Path(__file__).resolve().parents[1]/'ma2364'/'generate-test.py'),sys.argv[1],str(p)],check=True)
s=p.read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
sub('TestMA2364RefreshKeptPackAfterRetention','TestMA2367PlacementReleasesRetiredMetadata')
sub('"fmt"','"fmt"\n "time"')
sub('for _,enabled:=range []bool{false,true}{','for _,pinSnapshot:=range []bool{false,true}{')
sub('t.Run(fmt.Sprintf("refresh-%t",enabled),func(t *testing.T){ma2364Retention(t,enabled)})','t.Run(fmt.Sprintf("snapshot-pin-%t",pinSnapshot),func(t *testing.T){ma2367Retention(t,pinSnapshot)})')
sub('func ma2364Retention(t *testing.T,enabled bool){\n ma2364Refresh.Store(enabled)\n defer ma2364Refresh.Store(false)','func ma2367Retention(t *testing.T,pinSnapshot bool){\n const enabled=true')
sub(' mustOK(t,ss.DeleteObject("b","retiring"))',''' var snapID string
 if pinSnapshot{
  entries,e:=ss.captureSnapshotEntries("b","");mustOK(t,e)
  if len(entries)!=2||entries[0].Key!="retiring"{t.Fatal("snapshot must hold both roots, including retiring metadata")}
  snapID=newUUIDv7()
  mustOK(t,ss.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:snapID,CreatedAt:time.Now().UTC(),SourceBucket:"b",Entries:entries}))
 }
 mustOK(t,ss.DeleteObject("b","retiring"))''')
sub(' ss.maintPruneHistory(0)',''' ss.maintPruneHistory(0)
 if pinSnapshot{
  if pr:=step(true,true);pr.Offload!=nil||pr.OffloadError!=""||ss.offloadCandidates(){t.Fatalf("snapshot still pins the metadata: %+v",pr)}
  mustOK(t,ss.deleteSnapshot(snapID))
 }''')
assert 'ma2364Refresh' not in s
p.write_text(s)
