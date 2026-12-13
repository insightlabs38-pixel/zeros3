from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
sig='func (s *Store) decodeStoredSnapshot(data []byte, notePage func([32]byte)) (snapshotDescriptorV1, []byte, error) {'
assert s.count(sig)==1
s=s.replace(sig,'''var ma2500HashOnly bool
var ma2500Hashed atomic.Uint64

// Hash the exact legacy frame without making a second copy of its JSON payload.
func ma2500PortableSnapshotSHA(d snapshotDescriptorV1) ([32]byte,error) {
	var sum [32]byte
	payload,err:=json.Marshal(d)
	if err!=nil{return sum,err}
	if len(payload)>maxSnapshotPayload{
		return sum,fmt.Errorf("snapshot descriptor payload of %d bytes exceeds max %d",len(payload),maxSnapshotPayload)
	}
	var head [snapshotHeaderSize]byte
	copy(head[0:4],snapshotMagic)
	binary.BigEndian.PutUint16(head[4:6],snapshotFormatVersion)
	binary.BigEndian.PutUint32(head[6:10],uint32(len(payload)))
	crc:=crc32.Update(crc32.Update(0,castagnoliTable,head[:]),castagnoliTable,payload)
	var tail [4]byte
	binary.BigEndian.PutUint32(tail[:],crc)
	h:=sha256.New()
	h.Write(head[:]);h.Write(payload);h.Write(tail[:])
	_ = h.Sum(sum[:0])
	return sum,nil
}
'''+sig+'''
	return s.decodeStoredSnapshotMode(data,notePage,true)
}

func (s *Store) decodeStoredSnapshotMode(data []byte, notePage func([32]byte), needPortable bool) (snapshotDescriptorV1, []byte, error) {''')
a=s.index('func (s *Store) decodeStoredSnapshotMode(');b=s.index('\nfunc ',a+5)
f=s[a:b]
x='legacy, err := encodeSnapshotDescriptor(d)'
assert f.count(x)==1
f=f.replace(x,'''if !needPortable {
		sum,err:=ma2500PortableSnapshotSHA(d)
		if err!=nil||sum!=i.legacy{return d,nil,fmt.Errorf("%w: paged snapshot disagrees with its portable identity",errSnapshotCorrupt)}
		ma2500Hashed.Add(1)
		return d,nil,nil
	}
	'''+x)
s=s[:a]+f+s[b:]
x='d, _, derr := s.decodeStoredSnapshot(data, notePage)'
assert s.count(x)==1
p.write_text(s.replace(x,'d, _, derr := s.decodeStoredSnapshotMode(data, notePage, !ma2500HashOnly)'))
