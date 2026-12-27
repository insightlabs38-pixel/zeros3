package main
import("bytes";"encoding/binary";"fmt";"hash/crc32")
func stockUnmarshalRepRoot2335(b []byte) (*repRoot, error) {
	if len(b) < len(repRootMagic)+1+4 || len(b) > repMaxRootSize {
		return nil, fmt.Errorf("%w: root length %d", errRepDescriptor, len(b))
	}
	body, tail := b[:len(b)-4], b[len(b)-4:]
	if crc32.Checksum(body, castagnoliTable) != binary.LittleEndian.Uint32(tail) {
		return nil, fmt.Errorf("%w: root checksum", errRepDescriptor)
	}
	if string(body[:4]) != repRootMagic {
		return nil, fmt.Errorf("%w: root magic", errRepDescriptor)
	}
	if body[4] != repRootVersion {
		return nil, fmt.Errorf("%w: root version %d", errRepUnsupported, body[4])
	}
	pos := 5
	ulen, n, err := repMinUvarint(body[pos:])
	if err != nil {
		return nil, err
	}
	pos += n
	if ulen == 0 || ulen > repMaxUUIDLen || uint64(len(body)-pos) < ulen+32 {
		return nil, fmt.Errorf("%w: manifest identity", errRepDescriptor)
	}
	r := &repRoot{ManifestUUID: string(body[pos : pos+int(ulen)]), Descs: map[[32]byte]*repDesc{}}
	pos += int(ulen)
	copy(r.ObjSHA[:], body[pos:])
	pos += 32
	sz, n, err := repMinUvarint(body[pos:])
	if err != nil || sz > 1<<62 {
		return nil, fmt.Errorf("%w: object size", errRepDescriptor)
	}
	r.ObjSize = int64(sz)
	pos += n
	if len(body)-pos < 32 {
		return nil, fmt.Errorf("%w: truncated", errRepDescriptor)
	}
	copy(r.Rep[:], body[pos:])
	pos += 32
	nd, n, err := repMinUvarint(body[pos:])
	if err != nil {
		return nil, err
	}
	pos += n
	if nd > uint64(len(body)-pos)/36 {
		return nil, fmt.Errorf("%w: %d descriptors in %d bytes", errRepDescriptor, nd, len(body)-pos)
	}
	var prev [32]byte
	for i := uint64(0); i < nd; i++ {
		if len(body)-pos < 32 {
			return nil, fmt.Errorf("%w: truncated", errRepDescriptor)
		}
		var id [32]byte
		copy(id[:], body[pos:])
		pos += 32
		if i > 0 && bytes.Compare(id[:], prev[:]) <= 0 {
			return nil, fmt.Errorf("%w: descriptors not strictly ascending", errRepDescriptor)
		}
		prev = id
		d, used, err := parseRepDesc(body[pos:])
		if err != nil {
			return nil, err
		}
		pos += used
		r.Descs[id] = d
	}
	if pos != len(body) {
		return nil, fmt.Errorf("%w: %d trailing bytes", errRepDescriptor, len(body)-pos)
	}
	return r, nil
}
