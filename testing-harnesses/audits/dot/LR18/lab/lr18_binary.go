package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"math"
)

func lr18BinaryView(data []byte) (manifestV1, []byte, error) {
	m := manifestV1{ManifestFormatVersion: manifestFormatVersion, CDCFormatVersion: cdcFormatVersion, HashAlgorithm: "sha256"}
	if len(data) < manifestBinHeader || len(data) > maxManifestBin || string(data[:4]) != manifestBinMagic ||
		data[4]&^15 != 0 || !allZero(data[5:8]) || binary.LittleEndian.Uint64(data[8:]) > math.MaxInt64 {
		return m, nil, errors.New("manifest binary: invalid header")
	}
	flags := data[4]
	m.VerifiedIngest = flags&8 != 0
	m.TotalLength = int64(binary.LittleEndian.Uint64(data[8:]))
	r := binaryManifestReader{rest: data[manifestBinHeader:]}
	m.ManifestUUID, m.VersionID, m.ContentType, m.ETag = r.text(), r.text(), r.text(), r.text()
	stamp := r.text()
	if err := m.CreatedAt.UnmarshalText([]byte(stamp)); err != nil || m.ManifestUUID == "" {
		return m, nil, errors.New("manifest binary: invalid identity or creation time")
	}
	if canonical, _ := m.CreatedAt.MarshalText(); string(canonical) != stamp {
		return m, nil, errors.New("manifest binary: noncanonical creation time")
	}
	if flags&4 != 0 {
		m.ObjectSHA256 = hex.EncodeToString(r.take(sha256.Size))
	}
	nm := r.count(min(len(r.rest)/2, 1<<20))
	if flags&2 == 0 || nm != 0 {
		m.Metadata = make([]metadataKV, nm)
	}
	for i := range m.Metadata {
		m.Metadata[i] = metadataKV{Key: r.text(), Value: r.text()}
		if i > 0 && m.Metadata[i-1].Key >= m.Metadata[i].Key {
			return m, nil, errors.New("manifest binary: unordered metadata")
		}
	}
	n := r.count(len(r.rest) / manifestBinChunk)
	rows := r.take(n * manifestBinChunk)
	claimed := r.take(sha256.Size)
	if r.err != nil {
		return m, nil, r.err
	}
	clid := manifestChunkListID(rows)
	if len(r.rest) != 0 || !bytes.Equal(clid[:], claimed) || flags&1 != 0 && n != 0 || flags&2 != 0 && nm != 0 {
		return m, nil, errors.New("manifest binary: chunk-list identity, flags, or length mismatch")
	}
	var total int64
	for i := range n {
		row := rows[i*manifestBinChunk:]
		length := int64(binary.LittleEndian.Uint32(row[32:]))
		if length == 0 || length > cdcMaxChunkSize {
			return m, nil, errors.New("manifest binary: invalid chunk length")
		}
		total += length
	}
	if total != m.TotalLength {
		return m, nil, errors.New("manifest binary: chunk lengths disagree with total")
	}
	return m, rows, nil
}
