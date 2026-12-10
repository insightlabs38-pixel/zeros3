from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
i=s.index('func snapshotDigestFromPayload(payload []byte) [32]byte {')
j=s.index('	bodyNoMarker',i) if '	bodyNoMarker' in s[i:i+40] else s.index('\n}',i)+2
old=s[i:j]
s=s[:i]+'''var ma776Chunk int

func snapshotDigestFromPayload(payload []byte) [32]byte {
	if ma776Chunk==0 || len(payload)<192<<10 {
		return ma776BulkDigest(payload)
	}
	return ma776BandedDigest(payload,ma776Chunk)
}

func ma776BandedDigest(payload []byte, band int) (out [32]byte){
	header:=snapshotFrameHeader(len(payload))
	crc:=crc32.Checksum(header[:],castagnoliTable)
	h:=sha256.New()
	h.Write(header[:])
	for chunk:=range slices.Chunk(payload,band){
		crc=crc32.Update(crc,castagnoliTable,chunk)
		h.Write(chunk)
	}
	var tr [4]byte
	binary.BigEndian.PutUint32(tr[:],crc)
	h.Write(tr[:])
	h.Sum(out[:0])
	return
}

'''+old.replace('func snapshotDigestFromPayload(', 'func ma776BulkDigest(',1)+s[j:]
p.unlink();p.write_text(s)
