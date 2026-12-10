from pathlib import Path
s=Path("ma753/source/zeros3.go").read_text()
assert s.count("var ma753DigestOnly bool\n\n")==1
s=s.replace("var ma753DigestOnly bool\n\n","").replace("!ma753DigestOnly", "false").replace("ma753DecodeStoredSnapshot","decodeStoredSnapshotMode").replace("ma753PortableDigest","snapshotDescriptorDigest")
a=s.index("func encodeSnapshotDescriptor(")
b=s.index("// decodeSnapshotDescriptor parses",a)
old=s[a:b]
assert "crc32.Checksum(frame, castagnoliTable)" in old
new='''func encodeSnapshotDescriptor(d snapshotDescriptorV1) ([]byte, error) {
	payload,err:=snapshotDescriptorPayload(d)
	if err!=nil{return nil,err}
	header:=snapshotFrameHeader(len(payload))
	frame:=make([]byte,snapshotHeaderSize,snapshotHeaderSize+len(payload)+4)
	copy(frame,header[:])
	frame=append(frame,payload...)
	return binary.BigEndian.AppendUint32(frame,crc32.Checksum(frame,castagnoliTable)),nil
}

// snapshotDescriptorPayload is the same canonical representation for both
// the materialized portable frame and its validation-only digest.
func snapshotDescriptorPayload(d snapshotDescriptorV1)([]byte,error){
	payload,err:=json.Marshal(d)
	if err!=nil{return nil,err}
	if len(payload)>maxSnapshotPayload{return nil,fmt.Errorf("snapshot descriptor payload of %d bytes exceeds max %d",len(payload),maxSnapshotPayload)}
	return payload,nil
}

func snapshotFrameHeader(length int)[snapshotHeaderSize]byte{
	var header [snapshotHeaderSize]byte
	copy(header[:4],snapshotMagic)
	binary.BigEndian.PutUint16(header[4:6],snapshotFormatVersion)
	binary.BigEndian.PutUint32(header[6:10],uint32(length))
	return header
}

'''
s=s[:a]+new+s[b:]
a=s.index("func snapshotDescriptorDigest(");b=s.index("func (s *Store) decodeStoredSnapshot(",a)
p=s[a:b]
i=p.index("payload, e := json.Marshal(d)")
j=p.index("crc := ",i)
p=p[:i]+'''payload,e:=snapshotDescriptorPayload(d)
	if e!=nil{return out,e}
	header:=snapshotFrameHeader(len(payload))
	'''+p[j:]
assert "json.Marshal" not in p
s=s[:a]+"// snapshotDescriptorDigest hashes the exact framed bytes without allocating the frame.\n"+p+s[b:]
assert "ma753" not in s
Path("ma754/source/zeros3.go").write_text(s)
s=Path("ma753/source/ma753_test.go").read_text()
a=s.index("func TestMA753PortableDigest")
b=s.index("func TestMA753NativeScanSnapshots")
s='package main\nimport("crypto/sha256";"fmt";"strings";"testing";"time")\n'+s[a:b].replace("MA753","MA754").replace("ma753PortableDigest","snapshotDescriptorDigest")
Path("ma754/source/ma754_test.go").write_text(s)
