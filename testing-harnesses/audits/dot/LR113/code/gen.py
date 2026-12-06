#!/usr/bin/env python3
"""Keep the existing snapshot proof, vary only descriptor retention."""
from pathlib import Path
import sys

s=Path(sys.argv[1]).read_text()
a='func (s *Store) scanSnapshotsWithPages(notePage func([32]byte)) (valid []snapshotDescriptorV1, issues []VerifyIssue) {'
assert s.count(a)==1
s=s.replace(a,a+'''
 return s.scanSnapshotsVisitor113(notePage,nil)
}

// A nil visitor retains the original full scan result. A summary
// visitor only retains summary values; page and descriptor proofs run unchanged.
func(s *Store) scanSnapshotsVisitor113(notePage func([32]byte), visit func(snapshotDescriptorV1))(valid []snapshotDescriptorV1,issues []VerifyIssue){
''',1)
i=s.index('func(s *Store) scanSnapshotsVisitor113(')
j=s.index('type snapshotPagesGCReport',i)
p=s[i:j]
a='valid = append(valid, d)'
assert p.count(a)==1
p=p.replace(a,'if visit==nil{valid=append(valid,d)}else{visit(d)}',1)
s=s[:i]+p+s[j:]
if len(sys.argv)>2 and sys.argv[2]=="hash":
 a="func (s *Store) decodeStoredSnapshot(data []byte, notePage func([32]byte)) (snapshotDescriptorV1, []byte, error) {"
 assert s.count(a)==1
 s=s.replace(a,a+"""
 return s.decodeStoredSnapshotMode113(data,notePage,false)
}

func(s *Store) decodeStoredSnapshotMode113(data []byte,notePage func([32]byte),hashOnly bool)(snapshotDescriptorV1,[]byte,error){
""",1)
 a="legacy, err := encodeSnapshotDescriptor(d)\n\tif err != nil || sha256.Sum256(legacy) != i.legacy {"
 assert s.count(a)==1
 s=s.replace(a,"""if hashOnly{
  sum,e:=hashPortableSnapshot113(d)
  if e!=nil||sum!=i.legacy{return d,nil,fmt.Errorf("%w: paged snapshot disagrees with its portable identity",errSnapshotCorrupt)}
  return d,nil,nil
 }
 """+a,1)
 i=s.index("func(s *Store) scanSnapshotsVisitor113(")
 j=s.index("type snapshotPagesGCReport",i)
 f=s[i:j]
 a="(valid []snapshotDescriptorV1,issues []VerifyIssue){"
 assert f.count(a)==1
 f=f.replace(a,a+"""
 return s.scanSnapshotsProof113(notePage,visit,false)
}

func(s *Store) scanSnapshotsProof113(notePage func([32]byte),visit func(snapshotDescriptorV1),hashOnly bool)(valid []snapshotDescriptorV1,issues []VerifyIssue){
""",1)
 f=f.replace("s.decodeStoredSnapshot(data, notePage)","s.decodeStoredSnapshotMode113(data,notePage,hashOnly)",1)
 s=s[:i]+f+s[j:]
 s+="""
// Compute the same portable frame digest without materializing a second frame.
func hashPortableSnapshot113(d snapshotDescriptorV1)([32]byte,error){
 p,e:=json.Marshal(d)
 if e!=nil||len(p)>maxSnapshotPayload{return [32]byte{},errSnapshotCorrupt}
 var h [snapshotHeaderSize]byte
 copy(h[:4],snapshotMagic)
 binary.BigEndian.PutUint16(h[4:6],snapshotFormatVersion)
 binary.BigEndian.PutUint32(h[6:10],uint32(len(p)))
 crc:=crc32.Update(crc32.Checksum(h[:],castagnoliTable),castagnoliTable,p)
 var tail [4]byte
 binary.BigEndian.PutUint32(tail[:],crc)
 digest:=sha256.New()
 digest.Write(h[:]);digest.Write(p);digest.Write(tail[:])
 var sum [32]byte
 digest.Sum(sum[:0])
 return sum,nil
}
"""
if len(sys.argv)>3 and sys.argv[3]=="reuse":
 i=s.index("func(s *Store) scanSnapshotsProof113(")
 j=s.index("type snapshotPagesGCReport",i)
 f=s[i:j]
 a="(valid []snapshotDescriptorV1,issues []VerifyIssue){"
 assert f.count(a)==1
 f=f.replace(a,a+"""
 return s.scanSnapshotsRead113(notePage,visit,hashOnly,false)
}

func(s *Store) scanSnapshotsRead113(notePage func([32]byte),visit func(snapshotDescriptorV1),hashOnly,reuse bool)(valid []snapshotDescriptorV1,issues []VerifyIssue){
 var work bytes.Buffer
""",1)
 a="data, rerr := readBoundedFile(filepath.Join(dir, name), maxSnapshotPayload+snapshotHeaderSize+4)"
 assert f.count(a)==1
 f=f.replace(a,"""var data []byte
  var rerr error
  path:=filepath.Join(dir,name)
  if reuse{
   data,rerr=readSnapshotOwned113(path,maxSnapshotPayload+snapshotHeaderSize+4,&work)
  }else{data,rerr=readBoundedFile(path,maxSnapshotPayload+snapshotHeaderSize+4)}""",1)
 s=s[:i]+f+s[j:]
 s+="""
// Descriptor read scratch is not shared with recursive per-page readers.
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
"""
if len(sys.argv)>4 and sys.argv[4]=="portable":
 a="func(s *Store) decodeStoredSnapshotMode113(data []byte,notePage func([32]byte),hashOnly bool)(snapshotDescriptorV1,[]byte,error){"
 assert s.count(a)==1
 s=s.replace(a,a+"""
 return s.decodeStoredSnapshotWork113(data,notePage,hashOnly,nil)
}

func(s *Store) decodeStoredSnapshotWork113(data []byte,notePage func([32]byte),hashOnly bool, scratch *bytes.Buffer)(snapshotDescriptorV1,[]byte,error){
""",1)
 a="sum,e:=hashPortableSnapshot113(d)"
 assert s.count(a)==1
 s=s.replace(a,"sum,e:=hashPortableSnapshotOwned113(d,scratch)",1)
 a="func(s *Store) scanSnapshotsRead113(notePage func([32]byte),visit func(snapshotDescriptorV1),hashOnly,reuse bool)(valid []snapshotDescriptorV1,issues []VerifyIssue){"
 assert s.count(a)==1
 s=s.replace(a,a+"""
 return s.scanSnapshotsWork113(notePage,visit,hashOnly,reuse,false)
}

func(s *Store) scanSnapshotsWork113(notePage func([32]byte),visit func(snapshotDescriptorV1),hashOnly,reuse,portableReuse bool)(valid []snapshotDescriptorV1,issues []VerifyIssue){
 var portable *bytes.Buffer
 if portableReuse{portable=&bytes.Buffer{}}
""",1)
 a="s.decodeStoredSnapshotMode113(data,notePage,hashOnly)"
 assert s.count(a)==1
 s=s.replace(a,"s.decodeStoredSnapshotWork113(data,notePage,hashOnly,portable)",1)
 a="func hashPortableSnapshot113(d snapshotDescriptorV1)([32]byte,error){\n p,e:=json.Marshal(d)"
 assert s.count(a)==1
 s=s.replace(a,"""
func hashPortableSnapshot113(d snapshotDescriptorV1)([32]byte,error){
 return hashPortableSnapshotOwned113(d,nil)
}
func hashPortableSnapshotOwned113(d snapshotDescriptorV1,buf *bytes.Buffer)([32]byte,error){
 var p []byte
 var e error
 if buf==nil{p,e=json.Marshal(d)
 }else{
  buf.Reset()
  e=json.NewEncoder(buf).Encode(d)
  if e==nil{p=buf.Bytes()[:buf.Len()-1]}
  if buf.Cap()>1<<20{*buf=bytes.Buffer{}}
 }
""",1)
sys.stdout.write(s)
