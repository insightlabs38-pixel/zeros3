import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
def once(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b,1)
once('ValueBytes int64;ValueSHA [32]byte}', 'ValueBytes,ValueOffset int64;ValueSHA [32]byte}')
once('type LevelDBLegacyBatch struct{Sequence uint64;Count uint32;SHA [32]byte;Entries []LevelDBLegacyBatchEntry}','type LevelDBLegacyBatch struct{Sequence uint64;Count uint32;SHA [32]byte;FirstFragment,FragmentCount int;RecordBytes int64;Entries []LevelDBLegacyBatchEntry}')
once('batch:=LevelDBLegacyBatch{Sequence:seq,Count:n,SHA:rec.SHA}','batch:=LevelDBLegacyBatch{Sequence:seq,Count:n,SHA:rec.SHA,FirstFragment:at-rec.Fragments,FragmentCount:rec.Fragments,RecordBytes:rec.Bytes}')
once('vh:=sha256.New();if _,e=io.CopyN(vh,b,int64(length));','entry.ValueOffset=rec.Bytes-limited.N-int64(b.Buffered());vh:=sha256.New();if _,e=io.CopyN(vh,b,int64(length));')
s+='\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()+'\n'
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
if '--extract' in sys.argv:p.write_text(s)
