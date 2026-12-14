#!/usr/bin/env python3
"""Snapshot session compaction experiment: one string arena and u32 key offsets."""
import sys
from pathlib import Path
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
def replace(a,b):
    global s
    assert s.count(a)==1,(s.count(a),a[:90])
    s=s.replace(a,b)
replace('bucket, manUUID, sum = ix.bucket, ix.mans[i], ix.sums[i]', 'bucket, manUUID, sum = ix.bucket, ix.manifestAt(i), ix.sums[i]')
replace('Entries: len(ix.keys)', 'Entries: len(ix.sums)')
replace('keys       []string   // ascending\n\tmans       []string   // manifest UUID per key', '''keys       []string   // ascending in the control
 mans       []string   // manifest UUID per key in the control
 arena      string     // compact keys followed by 36 byte UUIDs
 offsets    []uint32   // includes the terminal key offset''')
replace('ix, err := newSnapshotIndex(id, d, fi)', '''makeIndex := newSnapshotIndex
 if ma3041Compact { makeIndex = ma3041NewIndex }
 ix, err := makeIndex(id, d, fi)''')
replace('func (ix *snapshotIndex) find(key string) (int, bool) {\n\ti := sort.SearchStrings(ix.keys, key)', '''var ma3041Compact bool

func ma3041NewIndex(id string, d snapshotDescriptorV1, fi os.FileInfo) (*snapshotIndex, error) {
 // The legacy frame caps the decoded key bytes at 3*maxSnapshotPayload,
 // even when malformed UTF-8 decodes to replacement runes.
 n := len(d.Entries)
 if n > maxSnapshotEntries { return newSnapshotIndex(id,d,fi) }
 ix := &snapshotIndex{id:id,bucket:d.SourceBucket,sums:make([][32]byte,n),file:fi, offsets:make([]uint32,n+1)}
 var size int
 for i,e := range d.Entries {
  size += len(e.Key)
  ix.offsets[i+1] = uint32(size)
 }
 // The validated descriptor's entry bound and the byte cap keep all
 // offsets representable; keep the compact path guarded independently.
 if uint64(size) > uint64(^uint32(0)) || size > int(^uint(0)>>1)-36*n {
  return newSnapshotIndex(id,d,fi)
 }
 if int64(size)+72*int64(n)+4>maxSnapshotSessionBytes {return newSnapshotIndex(id,d,fi)}
 var arena strings.Builder
 arena.Grow(size+36*n)
 for _,e := range d.Entries { arena.WriteString(e.Key) }
 for i,e := range d.Entries {
  if len(e.ManifestUUID)!=36 { return newSnapshotIndex(id,d,fi) }
  sum,err:=decodeHexSHA256(e.ManifestSHA256)
  if err!=nil {return nil,fmt.Errorf("%w: entry %q has a malformed manifest_sha256",errSnapshotCorrupt,e.Key)}
  ix.sums[i]=sum
  arena.WriteString(e.ManifestUUID)
 }
 ix.arena=arena.String()
 ix.cost=int64(arena.Cap())+int64(4*(n+1)+32*n)
 return ix,nil
}

func (ix *snapshotIndex) manifestAt(i int) string {
 if ix.offsets==nil {return ix.mans[i]}
 p:=int(ix.offsets[len(ix.sums)])+36*i
 return ix.arena[p:p+36]
}

func (ix *snapshotIndex) find(key string) (int, bool) {
 if ix.offsets!=nil {
  n:=len(ix.sums)
  i:=sort.Search(n,func(i int)bool{return ix.arena[ix.offsets[i]:ix.offsets[i+1]]>=key})
  return i,i<n && ix.arena[ix.offsets[i]:ix.offsets[i+1]]==key
 }
 i := sort.SearchStrings(ix.keys, key)''')
dst.write_text(s)
