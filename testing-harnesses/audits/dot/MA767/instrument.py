from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
before='''	header := snapshotFrameHeader(len(payload))
	frame := make([]byte, snapshotHeaderSize, snapshotHeaderSize+len(payload)+4)'''
after='''	return snapshotFrameFromPayload(payload), nil
}

func snapshotFrameFromPayload(payload []byte) []byte {
	header := snapshotFrameHeader(len(payload))
	frame := make([]byte, snapshotHeaderSize, snapshotHeaderSize+len(payload)+4)'''
assert s.count(before)==1;s=s.replace(before,after,1).replace('AppendUint32(frame, crc32.Checksum(frame, castagnoliTable)), nil','AppendUint32(frame, crc32.Checksum(frame, castagnoliTable))',1)
i=s.index('func (s *Store) buildSnapshotPages(');j=s.index('// snapshotDescriptorDigest',i)
block=s[i:j];d=block.index('\n\tentries')
block=block[:d]+'''
	return s.buildSnapshotPagesFrom(d, snapshotPortableSource{frame:legacy})
}

// Exactly one of frame (validated import or already materialized) and payload
// (canonical native JSON) is present. The import path never re-encodes its bytes.
type snapshotPortableSource struct {
	frame, payload []byte
}

func (x snapshotPortableSource) bytes() []byte {
	if x.frame != nil { return x.frame }
	return snapshotFrameFromPayload(x.payload)
}

func (x snapshotPortableSource) digest() [32]byte {
	if x.frame != nil { return sha256.Sum256(x.frame) }
	return snapshotDigestFromPayload(x.payload)
}

func (s *Store) buildSnapshotPagesFrom(d snapshotDescriptorV1, portable snapshotPortableSource) ([]byte, error) {'''+block[d:].replace('return legacy, nil','return portable.bytes(), nil').replace('sha256.Sum256(legacy)','portable.digest()')
s=s[:i]+block+s[j:]
i=s.index('func snapshotDescriptorDigest(');j=s.index('\n\theader :=',i)
s=s[:j]+'''
	return snapshotDigestFromPayload(payload), nil
}

func snapshotDigestFromPayload(payload []byte) [32]byte {
	var out [32]byte'''+s[j:]
i=s.index('func snapshotDigestFromPayload(');j=s.index('\n}',i);s=s[:i]+s[i:j].replace('return out, nil','return out')+s[j:]
i=s.index('func (s *Store) publishSnapshot(');j=s.index('// publishSnapshotFrame',i)
new=s[i:j].replace('publishSnapshot(d','publishSnapshotDeferred(d',1)
start=new.index('\tdata, err :=')
end=new.index('\ts.snapshotMu.Lock()')
new=new[:start]+'''	payload, err := snapshotDescriptorPayload(d)
	if err != nil { return err }
	var data []byte
	if s.writeSnapshotPages {
		data, err = s.buildSnapshotPagesFrom(d,snapshotPortableSource{payload:payload})
		if err != nil { return err }
	} else {
		data = snapshotFrameFromPayload(payload)
	}
'''+new[end:]
p.unlink();p.write_text(s[:j]+new+s[j:])
