from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'ma2491/install.py',str(p)],check=True)
s=p.read_text()
sig='func marshalSyncCommitRows(r syncCommitRequest) ([]byte, error) {'
assert s.count(sig)==1
s=s.replace(sig,'''var ma2497Mode int
var ma2497Encode atomic.Int64
func ma2497TimedCommit(r syncCommitRequest)([]byte,error){
 start:=time.Now()
 raw,err:=marshalSyncCommitRows(r)
 ma2497Encode.Add(time.Since(start).Nanoseconds())
 return raw,err
}
'''+sig+'\n\tif ma2497Mode<2{return json.Marshal(r)}',1)
old='reqBody, err := marshalSyncCommitRows(syncCommitRequest{'
assert s.count(old)==1
s=s.replace(old,old.replace('marshalSyncCommitRows','ma2497TimedCommit'))
p.write_text(s)
