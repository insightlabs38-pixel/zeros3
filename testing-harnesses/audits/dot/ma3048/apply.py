from pathlib import Path
import sys
p,out=map(Path,sys.argv[1:]);s=p.read_text()
def edit(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
edit('bucket, manUUID, sum = ix.bucket, ix.mans[i], ix.sums[i]','bucket, manUUID, sum = ix.bucket, ix.manifestAt(i), ix.sums[i]')
edit('mans       []string   // manifest UUID per key','mans       []string   // manifest UUID per key\n uuids string // compact manifest UUID slab')
edit('ix, err := newSnapshotIndex(id, d, fi)','''build := newSnapshotIndex
 if ma3048Compact { build=ma3048NewIndex }
 ix, err := build(id,d,fi)''')
edit('func (ix *snapshotIndex) find(key string)', '''var ma3048Compact bool

func ma3048NewIndex(id string,d snapshotDescriptorV1,fi os.FileInfo)(*snapshotIndex,error){
 n:=len(d.Entries)
 if n<512 || n>maxSnapshotEntries {return newSnapshotIndex(id,d,fi)}
 ix:=&snapshotIndex{id:id,bucket:d.SourceBucket,file:fi,keys:make([]string,n),sums:make([][32]byte,n)}
 var uuids strings.Builder
 uuids.Grow(36*n)
 for i,e:=range d.Entries {
  if len(e.ManifestUUID)!=36{return newSnapshotIndex(id,d,fi)}
  sum,err:=decodeHexSHA256(e.ManifestSHA256)
  if err!=nil{return nil,fmt.Errorf("%w: entry %q has a malformed manifest_sha256",errSnapshotCorrupt,e.Key)}
  ix.keys[i],ix.sums[i]=e.Key,sum
  uuids.WriteString(e.ManifestUUID)
  ix.cost+=int64(len(e.Key))
 }
 ix.uuids=uuids.String()
 ix.cost+=int64(48*n+uuids.Cap())
 return ix,nil
}

func (ix *snapshotIndex) manifestAt(i int) string{
 if ix.uuids==""{ return ix.mans[i] }
 p:=i*36
 return ix.uuids[p:p+36]
}

func (ix *snapshotIndex) find(key string)''')
out.write_text(s)
