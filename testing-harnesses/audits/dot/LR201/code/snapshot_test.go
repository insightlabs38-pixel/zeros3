package lr201

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"time"
)

const snapshotMagic = "ZSS1"
const snapshotHeaderSize = 10
const snapshotFormatVersion = 1
const maxSnapshotPayload = 256 * 1024 * 1024

var castagnoliTable = crc32.MakeTable(crc32.Castagnoli)

type snapshotEntryV1 struct {
	Key            string `json:"key"`
	ManifestUUID   string `json:"manifest_uuid"`
	ManifestSHA256 string `json:"manifest_sha256"`
	Size           int64  `json:"size"`
	ETag           string `json:"etag"`
	ContentType    string `json:"content_type"`
}

// snapshotDescriptorV1 is one durable snapshot's complete, immutable
// content: format version, identity, creation time, source scope, and
// its canonically-ordered (strictly ascending by Key -- see
// decodeSnapshotDescriptor) entry list. Nothing here is ever mutated
// after publication; a snapshot is deleted outright, never edited.
type snapshotDescriptorV1 struct {
	SnapshotFormatVersion int               `json:"snapshot_format_version"`
	SnapshotID            string            `json:"snapshot_id"`
	CreatedAt             time.Time         `json:"created_at"`
	SourceBucket          string            `json:"source_bucket"`
	SourcePrefix          string            `json:"source_prefix"`
	Entries               []snapshotEntryV1 `json:"entries"`
}

func encodeSnapshotDescriptor(d snapshotDescriptorV1) ([]byte, error) {
	var w snapshotFrameWriter
	if err := json.NewEncoder(&w).Encode(d); err != nil {
		return nil, err
	}
	// Encoder.Encode adds exactly one trailing newline, not part of this frame.
	n := w.n - 1
	if n > maxSnapshotPayload {
		return nil, fmt.Errorf("snapshot descriptor payload of %d bytes exceeds max %d", n, maxSnapshotPayload)
	}
	if len(w.frame) != snapshotHeaderSize+w.n || w.n == 0 || w.frame[len(w.frame)-1] != '\n' {
		return nil, errors.New("snapshot descriptor encoder framing invariant")
	}
	frame := w.frame[:snapshotHeaderSize+n]
	h := snapshotHeader178(n)
	copy(frame, h[:])
	return binary.BigEndian.AppendUint32(frame, crc32.Checksum(frame, castagnoliTable)), nil
}

type snapshotFrameWriter struct {
	frame []byte
	n     int
}

func (w *snapshotFrameWriter) Write(p []byte) (int, error) {
	w.n += len(p)
	if w.n > maxSnapshotPayload+1 {
		// Count all bytes for the same limit error as Marshal, but do not
		// allocate an output buffer for an already oversized descriptor.
		w.frame = nil
		return len(p), nil
	}
	if w.frame == nil {
		w.frame = make([]byte, snapshotHeaderSize, snapshotHeaderSize+len(p)+3)
	}
	w.frame = append(w.frame, p...)
	return len(p), nil
}

func snapshotHeader178(n int) (h [snapshotHeaderSize]byte) {
	copy(h[:4], snapshotMagic)
	binary.BigEndian.PutUint16(h[4:6], snapshotFormatVersion)
	binary.BigEndian.PutUint32(h[6:10], uint32(n))
	return
}
