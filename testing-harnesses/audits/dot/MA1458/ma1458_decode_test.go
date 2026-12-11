package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"math"
	"strconv"
	"strings"
	"time"
)

func (m *manifestV1) ma1458Text(flags byte, uuidRaw, uuidText, versionRaw, versionText []byte, ctype uint64,
	ctypeText, etagRaw, etagText []byte, parts uint64, objectSum []byte, kvs [][2][]byte) {
	size := len(uuidText) + len(versionText) + len(ctypeText) + len(etagText) + 2*len(objectSum) + 2*len(etagRaw)
	if flags&zmf4UUIDText == 0 {
		size += 36
	}
	if flags&(zmf4Version|zmf4VersionText) == zmf4Version {
		size += 36
	}
	var digits [12]byte
	var suffix []byte
	if parts != 0 {
		suffix = strconv.AppendUint(append(digits[:0], '-'), parts, 10)
		size += len(suffix)
	}
	for _, kv := range kvs {
		size += len(kv[0]) + len(kv[1])
	}
	var b strings.Builder
	b.Grow(size)
	var tmp [2 * sha256.Size]byte
	var ends [5]int // ManifestUUID, VersionID, ContentType, ETag, ObjectSHA256 end in b
	if flags&zmf4UUIDText == 0 {
		b.Write(nsAppendUUID(tmp[:0], uuidRaw))
	} else {
		b.Write(uuidText)
	}
	ends[0] = b.Len()
	switch {
	case flags&zmf4VersionText != 0:
		b.Write(versionText)
	case flags&zmf4Version != 0:
		b.Write(nsAppendUUID(tmp[:0], versionRaw))
	}
	ends[1] = b.Len()
	b.Write(ctypeText)
	ends[2] = b.Len()
	if etagRaw != nil {
		b.Write(hex.AppendEncode(tmp[:0], etagRaw))
		if parts != 0 {
			b.Write(suffix)
		}
	} else {
		b.Write(etagText)
	}
	ends[3] = b.Len()
	if flags&zmf4ObjectSum != 0 {
		b.Write(hex.AppendEncode(tmp[:0], objectSum))
	}
	ends[4] = b.Len()
	for _, kv := range kvs {
		b.Write(kv[0])
		b.Write(kv[1])
	}
	all := b.String()
	m.ManifestUUID = all[:ends[0]]
	m.VersionID = m.ManifestUUID
	if flags&zmf4Version != 0 {
		m.VersionID = all[ends[0]:ends[1]]
	}
	m.ContentType = all[ends[1]:ends[2]]
	if ctype != 0 {
		m.ContentType = manifestContentTypes[ctype-1]
	}
	m.ETag, m.ObjectSHA256 = all[ends[2]:ends[3]], all[ends[3]:ends[4]]
	if kvs != nil {
		m.Metadata = make([]metadataKV, len(kvs))
		off := ends[4]
		for i, kv := range kvs {
			k, v := off+len(kv[0]), off+len(kv[0])+len(kv[1])
			m.Metadata[i] = metadataKV{Key: all[off:k], Value: all[k:v]}
			off = v
		}
	}
}

func ma1458Decode1(data []byte, refs, text bool) (manifestV1, []byte, error) {
	m := manifestV1{ManifestFormatVersion: manifestFormatVersion, CDCFormatVersion: cdcFormatVersion, HashAlgorithm: "sha256"}
	if len(data) < manifestCompactHeader || len(data) > maxManifestBin || string(data[:4]) != manifestCompactMagic {
		return m, nil, errors.New("manifest compact: invalid header")
	}
	flags, forms := data[4], data[5]
	if forms&^(zmf4ETagMask|zmf4TimeUnix) != 0 || forms&zmf4ETagMask == 3 ||
		flags&zmf4VersionText != 0 && flags&zmf4Version == 0 || flags&zmf4SumIsChunk != 0 && flags&zmf4ObjectSum == 0 {
		return m, nil, errors.New("manifest compact: invalid header")
	}
	m.VerifiedIngest = flags&zmf4Verified != 0
	r := binaryManifestReader{rest: data[manifestCompactHeader:]}
	var uuidRaw, uuidText, versionRaw, versionText, ctypeText, etagRaw, etagText, stamp []byte
	if flags&zmf4UUIDText != 0 {
		uuidText = r.textBytes()
	} else {
		uuidRaw = r.take(16)
	}
	if flags&zmf4VersionText != 0 {
		versionText = r.textBytes()
	} else if flags&zmf4Version != 0 {
		versionRaw = r.take(16)
	}
	ctype := r.uvarint(uint64(len(manifestContentTypes)))
	if ctype == 0 {
		ctypeText = r.textBytes()
	}
	var parts uint64
	switch forms & zmf4ETagMask {
	case zmf4ETagText:
		etagText = r.textBytes()
	case zmf4ETagMD5:
		etagRaw = r.take(16)
	default:
		etagRaw = r.take(16)
		parts = r.uvarint(math.MaxInt32)
	}
	if forms&zmf4TimeUnix != 0 {
		if b := r.take(8); b != nil {
			m.CreatedAt = time.Unix(0, int64(binary.LittleEndian.Uint64(b))).UTC()
		}
	} else {
		stamp = r.textBytes()
	}
	var objectSum []byte
	if flags&(zmf4ObjectSum|zmf4SumIsChunk) == zmf4ObjectSum {
		objectSum = r.take(sha256.Size)
	}
	nm := r.count(min(len(r.rest)/2, 1<<20))
	var kvs [][2][]byte
	if text && (flags&zmf4MetaNil == 0 || nm != 0) {
		kvs = make([][2][]byte, 0, nm)
	}
	var prev []byte
	for i := range nm {
		k, v := r.textBytes(), r.textBytes()
		if i > 0 && bytes.Compare(prev, k) >= 0 { // read errors leave empty keys: unordered
			return m, nil, errors.New("manifest compact: unordered metadata")
		}
		prev = k
		if kvs != nil {
			kvs = append(kvs, [2][]byte{k, v})
		}
	}
	n := r.count(len(r.rest) / manifestBinChunk)
	rows := r.take(n * manifestBinChunk)
	if r.err != nil {
		return m, nil, r.err
	}
	if len(r.rest) != 0 || flags&zmf4ChunksNil != 0 && n != 0 || flags&zmf4MetaNil != 0 && nm != 0 ||
		flags&zmf4SumIsChunk != 0 && n != 1 || ctype == 0 && manifestContentTypeIndex[string(ctypeText)] != 0 {
		return m, nil, errors.New("manifest compact: noncanonical fields, flags, or length mismatch")
	}
	// The rarely used text forms must hold values the compact forms cannot.
	if flags&zmf4UUIDText != 0 {
		if _, ok := nsParseUUID(string(uuidText)); ok || len(uuidText) == 0 {
			return m, nil, errors.New("manifest compact: noncanonical identity")
		}
	}
	if flags&zmf4VersionText != 0 {
		if _, ok := nsParseUUID(string(versionText)); ok || flags&zmf4UUIDText != 0 && bytes.Equal(versionText, uuidText) {
			return m, nil, errors.New("manifest compact: noncanonical identity")
		}
	}
	if flags&(zmf4UUIDText|zmf4Version|zmf4VersionText) == zmf4Version && bytes.Equal(versionRaw, uuidRaw) ||
		forms&zmf4ETagMask == zmf4ETagText && manifestETagTextCompactable(etagText) ||
		forms&zmf4ETagMask == zmf4ETagMultipart && parts == 0 {
		return m, nil, errors.New("manifest compact: noncanonical identity")
	}
	if stamp != nil {
		var canonical [64]byte
		if err := m.CreatedAt.UnmarshalText(stamp); err != nil {
			return m, nil, errors.New("manifest compact: invalid creation time")
		}
		if c, _ := m.CreatedAt.AppendText(canonical[:0]); !bytes.Equal(c, stamp) {
			return m, nil, errors.New("manifest compact: noncanonical creation time")
		}
		if _, ok := manifestUnixNano(m.CreatedAt); ok {
			return m, nil, errors.New("manifest compact: noncanonical creation time")
		}
	}
	if objectSum != nil && n == 1 && bytes.Equal(objectSum, rows[:sha256.Size]) {
		return m, nil, errors.New("manifest compact: noncanonical object digest")
	}
	var total int64
	for i := range n {
		length := int64(binary.LittleEndian.Uint32(rows[i*manifestBinChunk+sha256.Size:]))
		if length == 0 || length > cdcMaxChunkSize {
			return m, nil, errors.New("manifest compact: invalid chunk length")
		}
		total += length
	}
	m.TotalLength = total
	if text {
		if flags&zmf4SumIsChunk != 0 {
			objectSum = rows[:sha256.Size]
		}
		m.materializeCompact(flags, uuidRaw, uuidText, versionRaw, versionText, ctype, ctypeText, etagRaw, etagText, parts,
			objectSum, kvs)
	}
	if refs && flags&zmf4ChunksNil == 0 {
		if n == 1 && text && flags&zmf4SumIsChunk != 0 {
			m.Chunks = []chunkRef{{SHA256: m.ObjectSHA256, Length: int64(binary.LittleEndian.Uint32(rows[sha256.Size:]))}}
			return m, rows, nil
		}
		m.Chunks = make([]chunkRef, n)
		var digests strings.Builder // every chunk's hex digest, one allocation sliced per row
		digests.Grow(n * 2 * sha256.Size)
		for i := range n {
			var h [2 * sha256.Size]byte
			hex.Encode(h[:], rows[i*manifestBinChunk:i*manifestBinChunk+sha256.Size])
			digests.Write(h[:])
		}
		all := digests.String()
		for i := range n {
			m.Chunks[i] = chunkRef{SHA256: all[i*2*sha256.Size : (i+1)*2*sha256.Size],
				Length: int64(binary.LittleEndian.Uint32(rows[i*manifestBinChunk+sha256.Size:]))}
		}
	}
	return m, rows, nil
}

func ma1458Decode2(data []byte, refs, text bool) (manifestV1, []byte, error) {
	m := manifestV1{ManifestFormatVersion: manifestFormatVersion, CDCFormatVersion: cdcFormatVersion, HashAlgorithm: "sha256"}
	if len(data) < manifestCompactHeader || len(data) > maxManifestBin || string(data[:4]) != manifestCompactMagic {
		return m, nil, errors.New("manifest compact: invalid header")
	}
	flags, forms := data[4], data[5]
	if forms&^(zmf4ETagMask|zmf4TimeUnix) != 0 || forms&zmf4ETagMask == 3 ||
		flags&zmf4VersionText != 0 && flags&zmf4Version == 0 || flags&zmf4SumIsChunk != 0 && flags&zmf4ObjectSum == 0 {
		return m, nil, errors.New("manifest compact: invalid header")
	}
	m.VerifiedIngest = flags&zmf4Verified != 0
	r := binaryManifestReader{rest: data[manifestCompactHeader:]}
	var uuidRaw, uuidText, versionRaw, versionText, ctypeText, etagRaw, etagText, stamp []byte
	if flags&zmf4UUIDText != 0 {
		uuidText = r.textBytes()
	} else {
		uuidRaw = r.take(16)
	}
	if flags&zmf4VersionText != 0 {
		versionText = r.textBytes()
	} else if flags&zmf4Version != 0 {
		versionRaw = r.take(16)
	}
	ctype := r.uvarint(uint64(len(manifestContentTypes)))
	if ctype == 0 {
		ctypeText = r.textBytes()
	}
	var parts uint64
	switch forms & zmf4ETagMask {
	case zmf4ETagText:
		etagText = r.textBytes()
	case zmf4ETagMD5:
		etagRaw = r.take(16)
	default:
		etagRaw = r.take(16)
		parts = r.uvarint(math.MaxInt32)
	}
	if forms&zmf4TimeUnix != 0 {
		if b := r.take(8); b != nil {
			m.CreatedAt = time.Unix(0, int64(binary.LittleEndian.Uint64(b))).UTC()
		}
	} else {
		stamp = r.textBytes()
	}
	var objectSum []byte
	if flags&(zmf4ObjectSum|zmf4SumIsChunk) == zmf4ObjectSum {
		objectSum = r.take(sha256.Size)
	}
	nm := r.count(min(len(r.rest)/2, 1<<20))
	var kvs [][2][]byte
	if text && (flags&zmf4MetaNil == 0 || nm != 0) {
		kvs = make([][2][]byte, 0, nm)
	}
	var prev []byte
	for i := range nm {
		k, v := r.textBytes(), r.textBytes()
		if i > 0 && bytes.Compare(prev, k) >= 0 { // read errors leave empty keys: unordered
			return m, nil, errors.New("manifest compact: unordered metadata")
		}
		prev = k
		if kvs != nil {
			kvs = append(kvs, [2][]byte{k, v})
		}
	}
	n := r.count(len(r.rest) / manifestBinChunk)
	rows := r.take(n * manifestBinChunk)
	if r.err != nil {
		return m, nil, r.err
	}
	if len(r.rest) != 0 || flags&zmf4ChunksNil != 0 && n != 0 || flags&zmf4MetaNil != 0 && nm != 0 ||
		flags&zmf4SumIsChunk != 0 && n != 1 || ctype == 0 && manifestContentTypeIndex[string(ctypeText)] != 0 {
		return m, nil, errors.New("manifest compact: noncanonical fields, flags, or length mismatch")
	}
	// The rarely used text forms must hold values the compact forms cannot.
	if flags&zmf4UUIDText != 0 {
		if _, ok := nsParseUUID(string(uuidText)); ok || len(uuidText) == 0 {
			return m, nil, errors.New("manifest compact: noncanonical identity")
		}
	}
	if flags&zmf4VersionText != 0 {
		if _, ok := nsParseUUID(string(versionText)); ok || flags&zmf4UUIDText != 0 && bytes.Equal(versionText, uuidText) {
			return m, nil, errors.New("manifest compact: noncanonical identity")
		}
	}
	if flags&(zmf4UUIDText|zmf4Version|zmf4VersionText) == zmf4Version && bytes.Equal(versionRaw, uuidRaw) ||
		forms&zmf4ETagMask == zmf4ETagText && manifestETagTextCompactable(etagText) ||
		forms&zmf4ETagMask == zmf4ETagMultipart && parts == 0 {
		return m, nil, errors.New("manifest compact: noncanonical identity")
	}
	if stamp != nil {
		var canonical [64]byte
		if err := m.CreatedAt.UnmarshalText(stamp); err != nil {
			return m, nil, errors.New("manifest compact: invalid creation time")
		}
		if c, _ := m.CreatedAt.AppendText(canonical[:0]); !bytes.Equal(c, stamp) {
			return m, nil, errors.New("manifest compact: noncanonical creation time")
		}
		if _, ok := manifestUnixNano(m.CreatedAt); ok {
			return m, nil, errors.New("manifest compact: noncanonical creation time")
		}
	}
	if objectSum != nil && n == 1 && bytes.Equal(objectSum, rows[:sha256.Size]) {
		return m, nil, errors.New("manifest compact: noncanonical object digest")
	}
	var total int64
	for i := range n {
		length := int64(binary.LittleEndian.Uint32(rows[i*manifestBinChunk+sha256.Size:]))
		if length == 0 || length > cdcMaxChunkSize {
			return m, nil, errors.New("manifest compact: invalid chunk length")
		}
		total += length
	}
	m.TotalLength = total
	if text {
		if flags&zmf4SumIsChunk != 0 {
			objectSum = rows[:sha256.Size]
		}
		m.ma1458Text(flags, uuidRaw, uuidText, versionRaw, versionText, ctype, ctypeText, etagRaw, etagText, parts,
			objectSum, kvs)
	}
	if refs && flags&zmf4ChunksNil == 0 {
		m.Chunks = make([]chunkRef, n)
		var digests strings.Builder // every chunk's hex digest, one allocation sliced per row
		digests.Grow(n * 2 * sha256.Size)
		for i := range n {
			var h [2 * sha256.Size]byte
			hex.Encode(h[:], rows[i*manifestBinChunk:i*manifestBinChunk+sha256.Size])
			digests.Write(h[:])
		}
		all := digests.String()
		for i := range n {
			m.Chunks[i] = chunkRef{SHA256: all[i*2*sha256.Size : (i+1)*2*sha256.Size],
				Length: int64(binary.LittleEndian.Uint32(rows[i*manifestBinChunk+sha256.Size:]))}
		}
	}
	return m, rows, nil
}

func ma1458Decode3(data []byte, refs, text bool) (manifestV1, []byte, error) {
	m := manifestV1{ManifestFormatVersion: manifestFormatVersion, CDCFormatVersion: cdcFormatVersion, HashAlgorithm: "sha256"}
	if len(data) < manifestCompactHeader || len(data) > maxManifestBin || string(data[:4]) != manifestCompactMagic {
		return m, nil, errors.New("manifest compact: invalid header")
	}
	flags, forms := data[4], data[5]
	if forms&^(zmf4ETagMask|zmf4TimeUnix) != 0 || forms&zmf4ETagMask == 3 ||
		flags&zmf4VersionText != 0 && flags&zmf4Version == 0 || flags&zmf4SumIsChunk != 0 && flags&zmf4ObjectSum == 0 {
		return m, nil, errors.New("manifest compact: invalid header")
	}
	m.VerifiedIngest = flags&zmf4Verified != 0
	r := binaryManifestReader{rest: data[manifestCompactHeader:]}
	var uuidRaw, uuidText, versionRaw, versionText, ctypeText, etagRaw, etagText, stamp []byte
	if flags&zmf4UUIDText != 0 {
		uuidText = r.textBytes()
	} else {
		uuidRaw = r.take(16)
	}
	if flags&zmf4VersionText != 0 {
		versionText = r.textBytes()
	} else if flags&zmf4Version != 0 {
		versionRaw = r.take(16)
	}
	ctype := r.uvarint(uint64(len(manifestContentTypes)))
	if ctype == 0 {
		ctypeText = r.textBytes()
	}
	var parts uint64
	switch forms & zmf4ETagMask {
	case zmf4ETagText:
		etagText = r.textBytes()
	case zmf4ETagMD5:
		etagRaw = r.take(16)
	default:
		etagRaw = r.take(16)
		parts = r.uvarint(math.MaxInt32)
	}
	if forms&zmf4TimeUnix != 0 {
		if b := r.take(8); b != nil {
			m.CreatedAt = time.Unix(0, int64(binary.LittleEndian.Uint64(b))).UTC()
		}
	} else {
		stamp = r.textBytes()
	}
	var objectSum []byte
	if flags&(zmf4ObjectSum|zmf4SumIsChunk) == zmf4ObjectSum {
		objectSum = r.take(sha256.Size)
	}
	nm := r.count(min(len(r.rest)/2, 1<<20))
	var kvs [][2][]byte
	if text && (flags&zmf4MetaNil == 0 || nm != 0) {
		kvs = make([][2][]byte, 0, nm)
	}
	var prev []byte
	for i := range nm {
		k, v := r.textBytes(), r.textBytes()
		if i > 0 && bytes.Compare(prev, k) >= 0 { // read errors leave empty keys: unordered
			return m, nil, errors.New("manifest compact: unordered metadata")
		}
		prev = k
		if kvs != nil {
			kvs = append(kvs, [2][]byte{k, v})
		}
	}
	n := r.count(len(r.rest) / manifestBinChunk)
	rows := r.take(n * manifestBinChunk)
	if r.err != nil {
		return m, nil, r.err
	}
	if len(r.rest) != 0 || flags&zmf4ChunksNil != 0 && n != 0 || flags&zmf4MetaNil != 0 && nm != 0 ||
		flags&zmf4SumIsChunk != 0 && n != 1 || ctype == 0 && manifestContentTypeIndex[string(ctypeText)] != 0 {
		return m, nil, errors.New("manifest compact: noncanonical fields, flags, or length mismatch")
	}
	// The rarely used text forms must hold values the compact forms cannot.
	if flags&zmf4UUIDText != 0 {
		if _, ok := nsParseUUID(string(uuidText)); ok || len(uuidText) == 0 {
			return m, nil, errors.New("manifest compact: noncanonical identity")
		}
	}
	if flags&zmf4VersionText != 0 {
		if _, ok := nsParseUUID(string(versionText)); ok || flags&zmf4UUIDText != 0 && bytes.Equal(versionText, uuidText) {
			return m, nil, errors.New("manifest compact: noncanonical identity")
		}
	}
	if flags&(zmf4UUIDText|zmf4Version|zmf4VersionText) == zmf4Version && bytes.Equal(versionRaw, uuidRaw) ||
		forms&zmf4ETagMask == zmf4ETagText && manifestETagTextCompactable(etagText) ||
		forms&zmf4ETagMask == zmf4ETagMultipart && parts == 0 {
		return m, nil, errors.New("manifest compact: noncanonical identity")
	}
	if stamp != nil {
		var canonical [64]byte
		if err := m.CreatedAt.UnmarshalText(stamp); err != nil {
			return m, nil, errors.New("manifest compact: invalid creation time")
		}
		if c, _ := m.CreatedAt.AppendText(canonical[:0]); !bytes.Equal(c, stamp) {
			return m, nil, errors.New("manifest compact: noncanonical creation time")
		}
		if _, ok := manifestUnixNano(m.CreatedAt); ok {
			return m, nil, errors.New("manifest compact: noncanonical creation time")
		}
	}
	if objectSum != nil && n == 1 && bytes.Equal(objectSum, rows[:sha256.Size]) {
		return m, nil, errors.New("manifest compact: noncanonical object digest")
	}
	var total int64
	for i := range n {
		length := int64(binary.LittleEndian.Uint32(rows[i*manifestBinChunk+sha256.Size:]))
		if length == 0 || length > cdcMaxChunkSize {
			return m, nil, errors.New("manifest compact: invalid chunk length")
		}
		total += length
	}
	m.TotalLength = total
	if text {
		if flags&zmf4SumIsChunk != 0 {
			objectSum = rows[:sha256.Size]
		}
		m.ma1458Text(flags, uuidRaw, uuidText, versionRaw, versionText, ctype, ctypeText, etagRaw, etagText, parts,
			objectSum, kvs)
	}
	if refs && flags&zmf4ChunksNil == 0 {
		if n == 1 && text && flags&zmf4SumIsChunk != 0 {
			m.Chunks = []chunkRef{{SHA256: m.ObjectSHA256, Length: int64(binary.LittleEndian.Uint32(rows[sha256.Size:]))}}
			return m, rows, nil
		}
		m.Chunks = make([]chunkRef, n)
		var digests strings.Builder // every chunk's hex digest, one allocation sliced per row
		digests.Grow(n * 2 * sha256.Size)
		for i := range n {
			var h [2 * sha256.Size]byte
			hex.Encode(h[:], rows[i*manifestBinChunk:i*manifestBinChunk+sha256.Size])
			digests.Write(h[:])
		}
		all := digests.String()
		for i := range n {
			m.Chunks[i] = chunkRef{SHA256: all[i*2*sha256.Size : (i+1)*2*sha256.Size],
				Length: int64(binary.LittleEndian.Uint32(rows[i*manifestBinChunk+sha256.Size:]))}
		}
	}
	return m, rows, nil
}
