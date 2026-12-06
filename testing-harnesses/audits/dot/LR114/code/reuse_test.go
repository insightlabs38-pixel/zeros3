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

type lr114Root struct {
	rows   []snapshotEntryV1
	json   []byte
	leaves [][32]byte
	charge int
}
type lr114Page struct {
	level uint8
	rows  []metadataPageEntry
}
type lr114Cache struct {
	roots                     map[[32]byte]lr114Root
	order                     [][32]byte
	pages                     map[[32]byte]lr114Page
	keptRoot, keptPage        int
	fragments                 map[[32]byte][]byte
	keptFragments             int
	fragmentHits              int
	reads, rootHits, pageHits int
	pageWork                  bytes.Buffer
}

func (c *lr114Cache) remember(k [32]byte, r lr114Root) {
	if len(r.rows) > 8192 || r.charge > 1<<20 {
		return
	}
	if _, ok := c.roots[k]; ok {
		return
	}
	for len(c.order) >= 4 || c.keptRoot+r.charge > 2<<20 {
		drop := c.order[0]
		c.order = c.order[1:]
		c.keptRoot -= c.roots[drop].charge
		delete(c.roots, drop)
	}
	if c.roots == nil {
		c.roots = map[[32]byte]lr114Root{}
	}
	c.roots[k] = r
	c.order = append(c.order, k)
	c.keptRoot += r.charge
}
func (c *lr114Cache) page(sum [32]byte, b []byte) (uint8, []metadataPageEntry, error) {
	if p, ok := c.pages[sum]; ok {
		c.pageHits++
		return p.level, p.rows, nil
	}
	l, r, e := decodeMetadataPage(b)
	if e != nil {
		return l, r, e
	}
	bill := 3*len(b) + 64*len(r)
	if len(c.pages) < 64 && c.keptPage+bill <= 2<<20 {
		if c.pages == nil {
			c.pages = map[[32]byte]lr114Page{}
		}
		c.pages[sum] = lr114Page{l, r}
		c.keptPage += bill
	}
	return l, r, nil
}
func lr114PortableHash(head snapshotDescriptorV1, rows []byte) ([32]byte, error) {
	head.Entries = nil
	p, e := json.Marshal(head)
	if e != nil {
		return [32]byte{}, e
	}
	if !bytes.HasSuffix(p, []byte("\"entries\":null}")) {
		return [32]byte{}, errSnapshotCorrupt
	}
	p = p[:len(p)-5]
	end := []byte("}")
	n := len(p) + len(rows) + len(end)
	if n > maxSnapshotPayload {
		return [32]byte{}, errSnapshotCorrupt
	}
	var fixed [snapshotHeaderSize]byte
	copy(fixed[:4], snapshotMagic)
	binary.BigEndian.PutUint16(fixed[4:6], snapshotFormatVersion)
	binary.BigEndian.PutUint32(fixed[6:10], uint32(n))
	h := sha256.New()
	h.Write(fixed[:])
	crc := crc32.Checksum(fixed[:], castagnoliTable)
	for _, b := range [][]byte{p, rows, end} {
		crc = crc32.Update(crc, castagnoliTable, b)
		h.Write(b)
	}
	var tail [4]byte
	binary.BigEndian.PutUint32(tail[:], crc)
	h.Write(tail[:])
	var sum [32]byte
	h.Sum(sum[:0])
	return sum, nil
}
func lr114Decode(s *Store, data []byte, c *lr114Cache, mode int) (snapshotDescriptorV1, error) {
	var d snapshotDescriptorV1
	if !bytes.HasPrefix(data, []byte(snapshotPagesMagic)) {
		return decodeSnapshotDescriptor(data)
	}
	if !slices.Contains(s.formatSnapshot().Features, snapshotPagesFeature) {
		return d, errSnapshotCorrupt
	}
	i, e := decodeSnapshotPageIndex(data)
	if e != nil {
		return d, e
	}
	d, e = decodeSnapshotDescriptor(i.head)
	if e != nil || len(d.Entries) != 0 {
		return d, fmt.Errorf("%w: invalid paged snapshot metadata", errSnapshotCorrupt)
	}
	dir := filepath.Join(s.root, snapshotPagesDir)
	read := func(sum [32]byte, scratch bool) ([]byte, error) {
		c.reads++
		path := filepath.Join(dir, hex.EncodeToString(sum[:]))
		if scratch {
			return readSnapshotOwned113(path, metaPageLimit, &c.pageWork)
		}
		return readBoundedFile(path, metaPageLimit)
	}
	root, hit := c.roots[i.root]
	if (mode == 2 || mode == 3) && hit && uint64(len(root.rows)) == i.rows {
		c.rootHits++
		for _, sha := range root.leaves {
			b, e := read(sha, true)
			if e != nil {
				return d, fmt.Errorf("%w: invalid snapshot page tree: %v", errSnapshotCorrupt, e)
			}
			if sha256.Sum256(b) != sha {
				return d, fmt.Errorf("%w: invalid snapshot page tree: metadata page digest mismatch", errSnapshotCorrupt)
			}
		}
		d.Entries = root.rows
		if mode == 3 {
			got, e := lr114PortableHash(d, root.json)
			if e != nil || got != i.legacy {
				return d, fmt.Errorf("%w: paged snapshot disagrees with its portable identity", errSnapshotCorrupt)
			}
			return d, nil
		}
	} else {
		var visits [][32]byte
		load := func(sum [32]byte) ([]byte, error) {
			if mode == 2 || mode == 3 {
				visits = append(visits, sum)
			}
			return read(sum, false)
		}
		accept := func(key []byte, entry *objectEntry) error {
			if uint64(len(d.Entries)) >= i.rows || !validSnapshotUUID(entry.manifestUUID) || entry.seq != 0 {
				return errors.New("invalid snapshot page row")
			}
			d.Entries = append(d.Entries, snapshotEntryV1{Key: string(key), ManifestUUID: entry.manifestUUID,
				ManifestSHA256: hex.EncodeToString(entry.manifestSHA256[:]), Size: entry.size, ETag: entry.etag, ContentType: entry.contentType})
			return nil
		}
		var n uint64
		if mode == 4 {
			n, _, e = walkMetadataTreeDecoded114(i.root, load, accept, c.page)
		} else {
			n, _, e = walkMetadataTree(i.root, load, accept)
		}
		if e != nil || n != i.rows {
			return d, fmt.Errorf("%w: invalid snapshot page tree: %v", errSnapshotCorrupt, e)
		}
		root = lr114Root{rows: d.Entries, leaves: visits}
	}
	frame, e := encodeSnapshotDescriptor(d)
	if e != nil || sha256.Sum256(frame) != i.legacy {
		return d, fmt.Errorf("%w: paged snapshot disagrees with its portable identity", errSnapshotCorrupt)
	}
	if (mode == 2 || mode == 3) && !hit {
		root.charge = len(root.leaves)*32 + len(root.rows)*88
		for _, r := range root.rows {
			root.charge += len(r.Key) + len(r.ManifestUUID) + len(r.ManifestSHA256) + len(r.ETag) + len(r.ContentType)
		}
		if mode == 3 {
			root.json, e = json.Marshal(d.Entries)
			if e != nil {
				return d, e
			}
			root.charge += len(root.json)
			want, e := lr114PortableHash(d, root.json)
			if e != nil || want != i.legacy {
				return d, errSnapshotCorrupt
			}
		}
		c.remember(i.root, root)
	}
	return d, nil
}
