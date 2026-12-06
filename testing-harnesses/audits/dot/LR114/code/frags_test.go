package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"path/filepath"
	"slices"
)

func lr114LeafSummary(s *Store, raw []byte, c *lr114Cache) (snapshotSummary, error) {
	var empty snapshotSummary
	if !slices.Contains(s.formatSnapshot().Features, snapshotPagesFeature) {
		return empty, errSnapshotCorrupt
	}
	i, e := decodeSnapshotPageIndex(raw)
	if e != nil {
		return empty, e
	}
	d, e := decodeSnapshotDescriptor(i.head)
	if e != nil || len(d.Entries) != 0 {
		return empty, fmt.Errorf("%w: invalid paged snapshot metadata", errSnapshotCorrupt)
	}
	dir := filepath.Join(s.root, snapshotPagesDir)
	sum := summarizeSnapshot(d)
	var spans [][]byte
	n, _, e := walkMetadataTreeFrags114(i.root, func(sha [32]byte) ([]byte, error) {
		c.reads++
		return readBoundedFile(filepath.Join(dir, hex.EncodeToString(sha[:])), metaPageLimit)
	}, func(_ []byte, row *objectEntry) error {
		if uint64(sum.ObjectCount) >= i.rows || !validSnapshotUUID(row.manifestUUID) || row.seq != 0 {
			return errors.New("invalid snapshot page row")
		}
		sum.LogicalBytes += row.size
		sum.ObjectCount++
		return nil
	}, c.page, func(sha [32]byte, rows []metadataPageEntry) error {
		if len(rows) == 0 {
			return nil
		}
		if p, ok := c.fragments[sha]; ok {
			c.fragmentHits++
			spans = append(spans, p)
			return nil
		}
		d := make([]snapshotEntryV1, 0, len(rows))
		for _, r := range rows {
			entry := r.object
			d = append(d, snapshotEntryV1{Key: string(r.key), ManifestUUID: entry.manifestUUID,
				ManifestSHA256: hex.EncodeToString(entry.manifestSHA256[:]), Size: entry.size, ETag: entry.etag, ContentType: entry.contentType})
		}
		b, e := json.Marshal(d)
		if e != nil {
			return e
		}
		spans = append(spans, b[1:len(b)-1])
		if len(c.fragments) < 64 && c.keptFragments+cap(b) <= 2<<20 {
			if c.fragments == nil {
				c.fragments = map[[32]byte][]byte{}
			}
			c.fragments[sha] = b[1 : len(b)-1]
			c.keptFragments += cap(b)
		}
		return nil
	})
	if e != nil || n != i.rows {
		return empty, fmt.Errorf("%w: invalid snapshot page tree: %v", errSnapshotCorrupt, e)
	}
	head, e := json.Marshal(d)
	if e != nil || !bytes.HasSuffix(head, []byte("\"entries\":null}")) {
		return empty, errSnapshotCorrupt
	}
	if n > 0 {
		head = head[:len(head)-5]
		k := len(head) + 3 + len(spans) - 1
		for _, b := range spans {
			k += len(b)
		}
		if k > maxSnapshotPayload {
			return empty, errSnapshotCorrupt
		}
		var fixed [snapshotHeaderSize]byte
		copy(fixed[:4], snapshotMagic)
		binary.BigEndian.PutUint16(fixed[4:6], snapshotFormatVersion)
		binary.BigEndian.PutUint32(fixed[6:10], uint32(k))
		hash := sha256.New()
		hash.Write(fixed[:])
		crc := crc32.Checksum(fixed[:], castagnoliTable)
		w := func(b []byte) { hash.Write(b); crc = crc32.Update(crc, castagnoliTable, b) }
		w(head)
		w([]byte("["))
		for j, b := range spans {
			if j > 0 {
				w([]byte(","))
			}
			w(b)
		}
		w([]byte("]}"))
		var tail [4]byte
		binary.BigEndian.PutUint32(tail[:], crc)
		hash.Write(tail[:])
		var got [32]byte
		hash.Sum(got[:0])
		if got != i.legacy {
			return empty, fmt.Errorf("%w: paged snapshot disagrees with its portable identity", errSnapshotCorrupt)
		}
	} else {
		frame, e := encodeSnapshotDescriptor(d)
		if e != nil || sha256.Sum256(frame) != i.legacy {
			return empty, errSnapshotCorrupt
		}
	}
	return sum, nil
}
