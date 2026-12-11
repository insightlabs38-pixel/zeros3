package main

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math/bits"
	"unicode/utf8"
)

func ma1459ExactCapacity(m manifestV1) ([]byte, error) {
	if m.ManifestFormatVersion != manifestFormatVersion || m.CDCFormatVersion != cdcFormatVersion ||
		m.HashAlgorithm != "sha256" || m.TotalLength < 0 || m.ManifestUUID == "" ||
		len(m.Metadata) > 1<<20 || len(m.Chunks) > maxManifestBin/manifestBinChunk {
		return nil, errors.New("manifest compact: unsupported manifest schema or size")
	}
	var scratch [64]byte
	var stamp []byte
	unix, unixOK := manifestUnixNano(m.CreatedAt)
	if !unixOK {
		var err error
		if stamp, err = m.CreatedAt.AppendText(scratch[:0]); err != nil {
			return nil, err
		}
	}
	flags, forms := byte(0), byte(0)
	if m.Chunks == nil {
		flags |= zmf4ChunksNil
	}
	if m.Metadata == nil {
		flags |= zmf4MetaNil
	}
	if m.VerifiedIngest {
		flags |= zmf4Verified
	}
	var objectSum [32]byte
	if m.ObjectSHA256 != "" {
		sum, err := decodeHexSHA256(m.ObjectSHA256)
		if err != nil {
			return nil, err
		}
		objectSum, flags = sum, flags|zmf4ObjectSum
		if len(m.Chunks) == 1 {
			if c, err := decodeHexSHA256(m.Chunks[0].SHA256); err == nil && c == sum {
				flags |= zmf4SumIsChunk
			}
		}
	}
	uuid, uuidPacked := nsParseUUID(m.ManifestUUID)
	distinctVersion := m.VersionID != m.ManifestUUID
	var version [16]byte
	var versionPacked bool
	if distinctVersion {
		version, versionPacked = nsParseUUID(m.VersionID)
	}
	ctype, knownType := manifestContentTypeIndex[m.ContentType]
	form, md5, parts := manifestETagForm(m.ETag)
	ulen := func(n uint64) int { return max(1, (bits.Len64(n)+6)/7) }
	textLen := func(n int) int { return n + ulen(uint64(n)) }
	size := manifestCompactHeader + ulen(uint64(len(m.Metadata))) + ulen(uint64(len(m.Chunks))) + len(m.Chunks)*manifestBinChunk
	if uuidPacked {
		size += 16
	} else {
		size += textLen(len(m.ManifestUUID))
	}
	if distinctVersion {
		if versionPacked {
			size += 16
		} else {
			size += textLen(len(m.VersionID))
		}
	}
	if knownType {
		size += ulen(ctype)
	} else {
		size += 1 + textLen(len(m.ContentType))
	}
	if form == zmf4ETagText {
		size += textLen(len(m.ETag))
	} else {
		size += 16
		if form == zmf4ETagMultipart {
			size += ulen(parts)
		}
	}
	if unixOK {
		size += 8
	} else {
		size += textLen(len(stamp))
	}
	if flags&zmf4ObjectSum != 0 && flags&zmf4SumIsChunk == 0 {
		size += sha256.Size
	}
	for _, v := range m.Metadata {
		size += textLen(len(v.Key)) + textLen(len(v.Value))
	}
	out := make([]byte, manifestCompactHeader, size)
	copy(out, manifestCompactMagic)
	text := func(s string) error {
		if !utf8.ValidString(s) {
			return errors.New("manifest compact: invalid UTF-8")
		}
		out = appendManifestString(out, s)
		return nil
	}
	if uuidPacked {
		out = append(out, uuid[:]...)
	} else if err := text(m.ManifestUUID); err != nil {
		return nil, err
	} else {
		flags |= zmf4UUIDText
	}
	if distinctVersion {
		flags |= zmf4Version
		if versionPacked {
			out = append(out, version[:]...)
		} else if err := text(m.VersionID); err != nil {
			return nil, err
		} else {
			flags |= zmf4VersionText
		}
	}
	if knownType {
		out = binary.AppendUvarint(out, ctype)
	} else {
		out = append(out, 0)
		if err := text(m.ContentType); err != nil {
			return nil, err
		}
	}
	forms |= form
	switch form {
	case zmf4ETagText:
		if err := text(m.ETag); err != nil {
			return nil, err
		}
	case zmf4ETagMD5:
		out = append(out, md5[:]...)
	default:
		out = binary.AppendUvarint(append(out, md5[:]...), parts)
	}
	if unixOK {
		forms |= zmf4TimeUnix
		out = binary.LittleEndian.AppendUint64(out, uint64(unix))
	} else {
		out = appendManifestString(out, string(stamp))
	}
	if flags&zmf4ObjectSum != 0 && flags&zmf4SumIsChunk == 0 {
		out = append(out, objectSum[:]...)
	}
	out = binary.AppendUvarint(out, uint64(len(m.Metadata)))
	for i, item := range m.Metadata {
		if !utf8.ValidString(item.Key) || !utf8.ValidString(item.Value) || i > 0 && m.Metadata[i-1].Key >= item.Key {
			return nil, errors.New("manifest compact: metadata keys must be valid UTF-8 in canonical order")
		}
		out = appendManifestString(out, item.Key)
		out = appendManifestString(out, item.Value)
	}
	out = binary.AppendUvarint(out, uint64(len(m.Chunks)))
	var total int64
	for _, chunk := range m.Chunks {
		sum, err := decodeHexSHA256(chunk.SHA256)
		if err != nil || chunk.Length < 1 || chunk.Length > cdcMaxChunkSize {
			return nil, errors.New("manifest compact: invalid chunk reference")
		}
		out = append(out, sum[:]...)
		out = binary.LittleEndian.AppendUint32(out, uint32(chunk.Length))
		total += chunk.Length
	}
	if total != m.TotalLength || len(out) > maxManifestBin {
		return nil, errors.New("manifest compact: inconsistent or excessive manifest length")
	}
	out[4], out[5] = flags, forms
	return out, nil
}

func ma1459CapacityAndFirstDigest(m manifestV1) ([]byte, error) {
	if m.ManifestFormatVersion != manifestFormatVersion || m.CDCFormatVersion != cdcFormatVersion ||
		m.HashAlgorithm != "sha256" || m.TotalLength < 0 || m.ManifestUUID == "" ||
		len(m.Metadata) > 1<<20 || len(m.Chunks) > maxManifestBin/manifestBinChunk {
		return nil, errors.New("manifest compact: unsupported manifest schema or size")
	}
	var scratch [64]byte
	var stamp []byte
	unix, unixOK := manifestUnixNano(m.CreatedAt)
	if !unixOK {
		var err error
		if stamp, err = m.CreatedAt.AppendText(scratch[:0]); err != nil {
			return nil, err
		}
	}
	flags, forms := byte(0), byte(0)
	if m.Chunks == nil {
		flags |= zmf4ChunksNil
	}
	if m.Metadata == nil {
		flags |= zmf4MetaNil
	}
	if m.VerifiedIngest {
		flags |= zmf4Verified
	}
	var objectSum [32]byte
	var firstChunk [32]byte
	var haveFirstChunk bool
	if m.ObjectSHA256 != "" {
		sum, err := decodeHexSHA256(m.ObjectSHA256)
		if err != nil {
			return nil, err
		}
		objectSum, flags = sum, flags|zmf4ObjectSum
		if len(m.Chunks) == 1 {
			if c, err := decodeHexSHA256(m.Chunks[0].SHA256); err == nil {
				firstChunk, haveFirstChunk = c, true
				if c == sum {
					flags |= zmf4SumIsChunk
				}
			}
		}
	}
	uuid, uuidPacked := nsParseUUID(m.ManifestUUID)
	distinctVersion := m.VersionID != m.ManifestUUID
	var version [16]byte
	var versionPacked bool
	if distinctVersion {
		version, versionPacked = nsParseUUID(m.VersionID)
	}
	ctype, knownType := manifestContentTypeIndex[m.ContentType]
	form, md5, parts := manifestETagForm(m.ETag)
	ulen := func(n uint64) int { return max(1, (bits.Len64(n)+6)/7) }
	textLen := func(n int) int { return n + ulen(uint64(n)) }
	size := manifestCompactHeader + ulen(uint64(len(m.Metadata))) + ulen(uint64(len(m.Chunks))) + len(m.Chunks)*manifestBinChunk
	if uuidPacked {
		size += 16
	} else {
		size += textLen(len(m.ManifestUUID))
	}
	if distinctVersion {
		if versionPacked {
			size += 16
		} else {
			size += textLen(len(m.VersionID))
		}
	}
	if knownType {
		size += ulen(ctype)
	} else {
		size += 1 + textLen(len(m.ContentType))
	}
	if form == zmf4ETagText {
		size += textLen(len(m.ETag))
	} else {
		size += 16
		if form == zmf4ETagMultipart {
			size += ulen(parts)
		}
	}
	if unixOK {
		size += 8
	} else {
		size += textLen(len(stamp))
	}
	if flags&zmf4ObjectSum != 0 && flags&zmf4SumIsChunk == 0 {
		size += sha256.Size
	}
	for _, v := range m.Metadata {
		size += textLen(len(v.Key)) + textLen(len(v.Value))
	}
	out := make([]byte, manifestCompactHeader, size)
	copy(out, manifestCompactMagic)
	text := func(s string) error {
		if !utf8.ValidString(s) {
			return errors.New("manifest compact: invalid UTF-8")
		}
		out = appendManifestString(out, s)
		return nil
	}
	if uuidPacked {
		out = append(out, uuid[:]...)
	} else if err := text(m.ManifestUUID); err != nil {
		return nil, err
	} else {
		flags |= zmf4UUIDText
	}
	if distinctVersion {
		flags |= zmf4Version
		if versionPacked {
			out = append(out, version[:]...)
		} else if err := text(m.VersionID); err != nil {
			return nil, err
		} else {
			flags |= zmf4VersionText
		}
	}
	if knownType {
		out = binary.AppendUvarint(out, ctype)
	} else {
		out = append(out, 0)
		if err := text(m.ContentType); err != nil {
			return nil, err
		}
	}
	forms |= form
	switch form {
	case zmf4ETagText:
		if err := text(m.ETag); err != nil {
			return nil, err
		}
	case zmf4ETagMD5:
		out = append(out, md5[:]...)
	default:
		out = binary.AppendUvarint(append(out, md5[:]...), parts)
	}
	if unixOK {
		forms |= zmf4TimeUnix
		out = binary.LittleEndian.AppendUint64(out, uint64(unix))
	} else {
		out = appendManifestString(out, string(stamp))
	}
	if flags&zmf4ObjectSum != 0 && flags&zmf4SumIsChunk == 0 {
		out = append(out, objectSum[:]...)
	}
	out = binary.AppendUvarint(out, uint64(len(m.Metadata)))
	for i, item := range m.Metadata {
		if !utf8.ValidString(item.Key) || !utf8.ValidString(item.Value) || i > 0 && m.Metadata[i-1].Key >= item.Key {
			return nil, errors.New("manifest compact: metadata keys must be valid UTF-8 in canonical order")
		}
		out = appendManifestString(out, item.Key)
		out = appendManifestString(out, item.Value)
	}
	out = binary.AppendUvarint(out, uint64(len(m.Chunks)))
	var total int64
	for i, chunk := range m.Chunks {
		sum := firstChunk
		var err error
		if i != 0 || !haveFirstChunk {
			sum, err = decodeHexSHA256(chunk.SHA256)
		}
		if err != nil || chunk.Length < 1 || chunk.Length > cdcMaxChunkSize {
			return nil, errors.New("manifest compact: invalid chunk reference")
		}
		out = append(out, sum[:]...)
		out = binary.LittleEndian.AppendUint32(out, uint32(chunk.Length))
		total += chunk.Length
	}
	if total != m.TotalLength || len(out) > maxManifestBin {
		return nil, errors.New("manifest compact: inconsistent or excessive manifest length")
	}
	out[4], out[5] = flags, forms
	return out, nil
}
