from pathlib import Path
import subprocess,sys
base,out=map(Path,sys.argv[1:]);p=Path(__file__).resolve().parent.parent
tmp=out.parent
shared=tmp/'shared.go'
digested=tmp/'digested.go'
subprocess.run([sys.executable,str(p/'ma3192/generate.py'),str(base),str(shared)],check=True)
subprocess.run([sys.executable,str(p/'ma3187/generate.py'),str(shared),str(p/'ma2503/df84-85-snapshot-stream-identity.patch'),str(digested)],check=True)
s=digested.read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
sub('d,_,fi,err:=s.readSnapshotFrameStatProof(id,&proof)','d,_,fi,err:=s.readSnapshotFrameStatProof(id,false,&proof)')
sub('return s.readSnapshotFrameStatProof(id,nil)','return s.readSnapshotFrameStatProof(id,needPortable,nil)')
sub('func (s *Store) readSnapshotFrameStatProof(id string,proof **snapshotMemo)', 'func (s *Store) readSnapshotFrameStatProof(id string,needPortable bool,proof **snapshotMemo)')
digested.write_text(s)
subprocess.run([sys.executable,str(p/'ma3195/generate.py'),str(digested),str(out)],check=True)
