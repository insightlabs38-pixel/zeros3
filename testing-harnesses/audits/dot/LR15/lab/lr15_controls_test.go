package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"slices"
	"sort"
)

type lr15JSONBlock struct {
	low  string
	body []byte
	sha  lr15Digest
}
type lr15JSONControl struct {
	head      []byte
	blocks    []lr15JSONBlock
	canonical lr15Digest
}

func lr15BuildJSON(d snapshotDescriptorV1, size int) (lr15JSONControl, error) {
	var o lr15JSONControl
	raw, e := encodeSnapshotDescriptor(d)
	if e != nil {
		return o, e
	}
	o.canonical = sha256.Sum256(raw)
	h := d
	h.Entries = nil
	o.head, e = encodeSnapshotDescriptor(h)
	if e != nil {
		return o, e
	}
	for at := 0; at < len(d.Entries); at += size {
		block := d.Entries[at:min(at+size, len(d.Entries))]
		v, e := json.Marshal(block)
		if e != nil {
			return o, e
		}
		o.blocks = append(o.blocks, lr15JSONBlock{block[0].Key, lr15Wrap(v, gzip.BestCompression), sha256.Sum256(v)})
	}
	return o, nil
}
func lr15JSONRead(b lr15JSONBlock, t *lr15Tally) ([]snapshotEntryV1, error) {
	var raw []byte
	var e error
	t.bytes += len(b.body)
	t.reads++
	if b.body[0] == 0 {
		raw = b.body[1:]
	} else {
		raw, e = lr15Uncompress(b.body[1:], maxSnapshotPayload)
	}
	if e != nil {
		return nil, e
	}
	if sha256.Sum256(raw) != b.sha {
		return nil, errors.New("JSON control block digest")
	}
	var rows []snapshotEntryV1
	e = json.Unmarshal(raw, &rows)
	return rows, e
}
func (c lr15JSONControl) point(key string, t *lr15Tally) (snapshotEntryV1, bool, error) {
	j := sort.Search(len(c.blocks), func(i int) bool { return c.blocks[i].low > key }) - 1
	if j < 0 {
		return snapshotEntryV1{}, false, nil
	}
	rows, e := lr15JSONRead(c.blocks[j], t)
	if e != nil {
		return snapshotEntryV1{}, false, e
	}
	return lr15BSearch(rows, key)
}
func lr15BSearch(rows []snapshotEntryV1, key string) (snapshotEntryV1, bool, error) {
	j, found := slices.BinarySearchFunc(rows, key, func(a snapshotEntryV1, k string) int { return bytes.Compare([]byte(a.Key), []byte(k)) })
	if found {
		return rows[j], true, nil
	}
	return snapshotEntryV1{}, false, nil
}
func (c lr15JSONControl) full(t *lr15Tally) ([]byte, error) {
	d, e := decodeSnapshotDescriptor(c.head)
	if e != nil {
		return nil, e
	}
	for _, b := range c.blocks {
		got, e := lr15JSONRead(b, t)
		if e != nil {
			return nil, e
		}
		d.Entries = append(d.Entries, got...)
	}
	raw, e := encodeSnapshotDescriptor(d)
	if e != nil {
		return nil, e
	}
	if sha256.Sum256(raw) != c.canonical {
		return nil, errors.New("JSON portable digest changed")
	}
	return raw, nil
}
func (c lr15JSONControl) bytes() int {
	// 32-byte canonical digest, paid first-key/size/offset/hash records.
	n := len(c.head) + 32
	for _, b := range c.blocks {
		n += len(b.body) + len(b.low) + 4 + 4 + 8 + 32
	}
	return n
}
