package main

import (
	"crypto/sha256"
	"encoding/binary"
)

func ma2684OldprojectionIdentity(id syncIdentity) ([32]byte, error) {
	if !id.known || id.size < 0 {
		return [32]byte{}, errProjectionUnavailable
	}
	b := append([]byte("zeros3/projection/content/v1\x00"), id.sha[:]...)
	b = binary.AppendUvarint(b, uint64(id.size))
	b = appendManifestString(b, id.contentType)
	b = binary.AppendUvarint(b, uint64(len(id.metadata)))
	for _, item := range id.metadata {
		b = appendManifestString(b, item.Key)
		b = appendManifestString(b, item.Value)
	}
	return sha256.Sum256(b), nil
}

func ma2684OldprojectionEntryDigest(boundary [32]byte, key string, sum [32]byte) [32]byte {
	buf := append([]byte("zeros3/projection/entry/v1\x00"), boundary[:]...)
	buf = appendManifestString(buf, key)
	return sha256.Sum256(append(buf, sum[:]...))
}
