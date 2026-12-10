from pathlib import Path
p=Path("ma753/source/zeros3.go")
s=p.read_text()
a=s.index("func (s *Store) decodeStoredSnapshot(")
b=s.index("func (s *Store) publishSnapshot(",a)
d=s[a:b]
sig="func (s *Store) decodeStoredSnapshot(data []byte, notePage func([32]byte)) (snapshotDescriptorV1, []byte, error) {"
assert d.startswith(sig)
d='''var ma753DigestOnly bool

func ma753PortableDigest(d snapshotDescriptorV1)([32]byte,error){
	var out [32]byte
	payload,e:=json.Marshal(d)
	if e!=nil{return out,e}
	if len(payload)>maxSnapshotPayload{return out,fmt.Errorf("snapshot descriptor payload of %d bytes exceeds max %d",len(payload),maxSnapshotPayload)}
	var header [snapshotHeaderSize]byte
	copy(header[:4],snapshotMagic)
	binary.BigEndian.PutUint16(header[4:6],snapshotFormatVersion)
	binary.BigEndian.PutUint32(header[6:10],uint32(len(payload)))
	crc:=crc32.Update(crc32.Checksum(header[:],castagnoliTable),castagnoliTable,payload)
	var trailer [4]byte
	binary.BigEndian.PutUint32(trailer[:],crc)
	h:=sha256.New()
	h.Write(header[:]);h.Write(payload);h.Write(trailer[:]);h.Sum(out[:0])
	return out,nil
}

'''+sig+'''
	return s.ma753DecodeStoredSnapshot(data,notePage,true)
}

'''+d.replace(sig,"func (s *Store) ma753DecodeStoredSnapshot(data []byte,notePage func([32]byte),wantPortable bool) (snapshotDescriptorV1,[]byte,error){",1)
old="\tlegacy, err := encodeSnapshotDescriptor(d)"
assert d.count(old)==1
d=d.replace(old,'''	if !wantPortable {
		digest,e:=ma753PortableDigest(d)
		if e!=nil||digest!=i.legacy{
			return d,nil,fmt.Errorf("%w: paged snapshot disagrees with its portable identity",errSnapshotCorrupt)
		}
		return d,nil,nil
	}
'''+old)
s=s[:a]+d+s[b:]
old='d, _, derr := s.decodeStoredSnapshot(data, notePage)'
assert s.count(old)==1
s=s.replace(old,'d, _, derr := s.ma753DecodeStoredSnapshot(data, notePage, !ma753DigestOnly)')
p.write_text(s)
