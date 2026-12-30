def transform(s):
 a='RecordSHA [32]byte;Sequence uint16;Resident bool;'
 b='RecordSHA,DataRecordSHA [32]byte;Sequence,DataSequence uint16;DataInode uint64;Resident bool;'
 assert s.count(a)==1;s=s.replace(a,b)
 a='type cached struct{rawSHA [32]byte;seq uint16;attrs []ntfsSelectedAttr}'
 b='type cached struct{rawSHA [32]byte;seq uint16;attrs []ntfsResolvedAttr}'
 assert s.count(a)==1;s=s.replace(a,b)
 a='for _,x:=range a{if x.typ==0x20{return fail("attribute list unqualified")}};c=cached{sha256.Sum256(raw),binary.LittleEndian.Uint16(v[16:]),a};'
 b='''baseSeq:=binary.LittleEndian.Uint16(v[16:]);baseSHA:=sha256.Sum256(raw);resolved,e:=ntfsSelectedResolveAttrs(n,d,sel.Inode,baseSeq,baseSHA,a,maxAttrs,maxRuns);if e!=nil{return nil,e};c=cached{baseSHA,baseSeq,resolved};'''
 assert s.count(a)==1;s=s.replace(a,b)
 a='named:=false;var data *ntfsSelectedAttr;'
 b='named:=false;var data *ntfsResolvedAttr;'
 assert s.count(a)==1;s=s.replace(a,b)
 a='RecordSHA:c.rawSHA,Sequence:c.seq,Resident:data.resident'
 b='RecordSHA:c.rawSHA,DataRecordSHA:data.recordSHA,Sequence:c.seq,DataSequence:data.seq,DataInode:data.inode,Resident:data.resident'
 assert s.count(a)==1;s=s.replace(a,b)
 a='s.Selector.Inode>uint64((d.MFTSize-d.RecordBytes)/d.RecordBytes)'
 b='s.DataInode>uint64((d.MFTSize-d.RecordBytes)/d.RecordBytes)'
 assert s.count(a)==1;s=s.replace(a,b)
 a='int64(s.Selector.Inode)*d.RecordBytes,d.RecordBytes'
 b='int64(s.DataInode)*d.RecordBytes,d.RecordBytes'
 assert s.count(a)==1;s=s.replace(a,b)
 a='sha256.Sum256(raw)!=s.RecordSHA'
 b='sha256.Sum256(raw)!=s.DataRecordSHA'
 assert s.count(a)==1;s=s.replace(a,b)
 a='off>math.MaxInt64-length||length>int64(math.MaxInt){return nil,fmt.Errorf("NTFS selected: mapped extent")}'
 b='off>math.MaxInt64-length||length>int64(math.MaxInt)||length>n.budget-n.read{return nil,fmt.Errorf("NTFS selected: mapped extent")}'
 assert s.count(a)==1;s=s.replace(a,b)
 return s
