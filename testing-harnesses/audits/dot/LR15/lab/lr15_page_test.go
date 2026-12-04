package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"slices"
	"sort"
)

type lr15Digest = [32]byte
type lr15Pages = map[lr15Digest][]byte
type lr15Snapshot struct {
	desc         snapshotDescriptorV1
	plain, index []byte
	root         lr15Digest
	pages        lr15Pages
}

var lr15Boundary = sha256.Sum256([]byte("lr15-native-snapshot-page-anchor-v1"))

func lr15Build(d snapshotDescriptorV1) (lr15Snapshot, error) {
	p := lr15Snapshot{desc: d, pages: make(lr15Pages)}
	native, e := encodeSnapshotDescriptor(d)
	if e != nil {
		return p, e
	}
	p.plain = native
	head := d
	if len(head.Entries) != 0 {
		head.Entries = nil
	}
	prefix, e := encodeSnapshotDescriptor(head)
	if e != nil {
		return p, e
	}
	b := newMetadataTree(lr15Boundary, func(sum lr15Digest, x []byte) error {
		p.pages[sum] = bytes.Clone(x)
		return nil
	})
	for _, r := range d.Entries {
		h, e := decodeHexSHA256(r.ManifestSHA256)
		if e != nil {
			return p, e
		}
		if e := b.add([]byte(r.Key), &objectEntry{manifestUUID: r.ManifestUUID, manifestSHA256: h, size: r.Size, etag: r.ETag, contentType: r.ContentType}); e != nil {
			return p, e
		}
	}
	root, e := b.finish()
	if e != nil {
		return p, e
	}
	p.root = root.sum
	p.index = encodeSnapshotPageIndex(snapshotPageIndex{root: p.root, legacy: sha256.Sum256(p.plain), rows: root.rows, head: prefix})
	return p, nil
}

func lr15Compress(p []byte, level int) []byte {
	var b bytes.Buffer
	w, e := gzip.NewWriterLevel(&b, level)
	if e != nil {
		panic(e)
	}
	if _, e := w.Write(p); e != nil {
		panic(e)
	}
	if e = w.Close(); e != nil {
		panic(e)
	}
	return b.Bytes()
}

func lr15Uncompress(p []byte, max int) ([]byte, error) {
	rd, e := gzip.NewReader(bytes.NewReader(p))
	if e != nil {
		return nil, e
	}
	defer rd.Close()
	raw, e := io.ReadAll(io.LimitReader(rd, int64(max)+1))
	if e != nil {
		return nil, e
	}
	if len(raw) > max {
		return nil, errors.New("size outside fixture bound")
	}
	return raw, nil
}

func lr15Wrap(p []byte, level int) []byte {
	alt := lr15Compress(p, level)
	if len(alt) < len(p) {
		return append([]byte{1}, alt...)
	}
	return append([]byte{0}, p...)
}
func lr15Unwrap(p []byte) ([]byte, error) {
	if len(p) == 0 {
		return nil, errors.New("empty local page fixture")
	}
	switch p[0] {
	case 0:
		return p[1:], nil
	case 1:
		return lr15Uncompress(p[1:], metaPageLimit)
	}
	return nil, errors.New("unknown local page mode")
}
func lr15WrapPages(p lr15Pages, level int) lr15Pages {
	o := make(lr15Pages, len(p))
	for h, b := range p {
		o[h] = lr15Wrap(b, level)
	}
	return o
}

type lr15Read func(lr15Digest) ([]byte, error)
type lr15Tally struct{ bytes, reads int }

func lr15PageReader(p lr15Pages, wrapped bool, t *lr15Tally) lr15Read {
	return func(h lr15Digest) ([]byte, error) {
		b, ok := p[h]
		if !ok {
			return nil, errors.New("missing expected original page")
		}
		t.bytes += len(b)
		t.reads++
		if wrapped {
			return lr15Unwrap(b)
		}
		return b, nil
	}
}

type lr15Span struct {
	at int64
	n  int
}
type lr15Packed struct {
	body      []byte
	directory []byte
	root      lr15Digest
	wrapped   bool
}

func lr15Join(p lr15Pages, wrapped bool) lr15Packed {
	var out lr15Packed
	out.wrapped = wrapped
	ids := make([]lr15Digest, 0, len(p))
	for h := range p {
		ids = append(ids, h)
	}
	slices.SortFunc(ids, func(a, b lr15Digest) int { return bytes.Compare(a[:], b[:]) })
	out.directory = append(out.directory, []byte("LR15")...)
	flag := byte(0)
	if wrapped {
		flag = 1
	}
	out.directory = append(out.directory, flag)
	out.directory = binary.BigEndian.AppendUint32(out.directory, uint32(len(ids)))
	for _, id := range ids {
		part := p[id]
		out.directory = append(out.directory, id[:]...)
		out.directory = binary.BigEndian.AppendUint64(out.directory, uint64(len(out.body)))
		out.directory = binary.BigEndian.AppendUint32(out.directory, uint32(len(part)))
		out.body = append(out.body, part...)
	}
	out.root = sha256.Sum256(out.directory)
	return out
}

// Only opens a directory whose full digest matches the verified local
// artifact at open time. Page reads still verify original native page
// digests individually; no production format or trust change.
func lr15OpenIndex(d []byte, expected lr15Digest, body io.ReaderAt, size int, t *lr15Tally) (lr15Read, error) {
	if len(d) < 9 || string(d[:4]) != "LR15" || d[4] > 1 || sha256.Sum256(d) != expected {
		return nil, errors.New("local directory identity changed")
	}
	count := int(binary.BigEndian.Uint32(d[5:9]))
	rest := d[9:]
	if count > len(rest)/44 || count*44 != len(rest) {
		return nil, errors.New("local directory count mismatch")
	}
	v := make(map[lr15Digest]lr15Span, count)
	for i := 0; i < count; i++ {
		row := rest[i*44 : (i+1)*44]
		var h lr15Digest
		copy(h[:], row[:32])
		at := binary.BigEndian.Uint64(row[32:40])
		n := uint64(binary.BigEndian.Uint32(row[40:44]))
		if at > uint64(size) || n > uint64(size)-at || n == 0 || n > metaPageLimit+32 {
			return nil, errors.New("local extent disagrees with directory")
		}
		v[h] = lr15Span{int64(at), int(n)}
	}
	wrapped := d[4] == 1
	return func(h lr15Digest) ([]byte, error) {
		at, ok := v[h]
		if !ok {
			return nil, errors.New("page absent from directory")
		}
		b := make([]byte, at.n)
		if _, e := body.ReadAt(b, at.at); e != nil {
			return nil, e
		}
		t.bytes += len(b)
		t.reads++
		if wrapped {
			return lr15Unwrap(b)
		}
		return b, nil
	}, nil
}
func lr15Row(key string, e *objectEntry) snapshotEntryV1 {
	return snapshotEntryV1{Key: key, ManifestUUID: e.manifestUUID, ManifestSHA256: hex.EncodeToString(e.manifestSHA256[:]), Size: e.size, ETag: e.etag, ContentType: e.contentType}
}
func lr15Full(i []byte, read lr15Read) ([]byte, error) {
	ix, e := decodeSnapshotPageIndex(i)
	if e != nil {
		return nil, e
	}
	d, e := decodeSnapshotDescriptor(ix.head)
	if e != nil {
		return nil, e
	}
	n, _, e := walkMetadataTree(ix.root, read, func(k []byte, v *objectEntry) error {
		d.Entries = append(d.Entries, lr15Row(string(k), v))
		return nil
	})
	if e != nil {
		return nil, e
	}
	if n != ix.rows {
		return nil, errors.New("changed count after native reconstruction")
	}
	all, e := encodeSnapshotDescriptor(d)
	if e != nil {
		return nil, e
	}
	if sha256.Sum256(all) != ix.legacy {
		return nil, errors.New("changed native portable snapshot")
	}
	return all, nil
}
func lr15Point(root lr15Digest, key []byte, read lr15Read) (snapshotEntryV1, bool, error) {
	levelWant := -1
	var first []byte
	for dep := 0; dep < 16; dep++ {
		v, e := read(root)
		if e != nil {
			return snapshotEntryV1{}, false, e
		}
		if sha256.Sum256(v) != root {
			return snapshotEntryV1{}, false, errors.New("native page binding")
		}
		lvl, rows, e := decodeMetadataPage(v)
		if e != nil {
			return snapshotEntryV1{}, false, e
		}
		if levelWant >= 0 && int(lvl) != levelWant || first != nil && (len(rows) == 0 || !bytes.Equal(first, rows[0].key)) {
			return snapshotEntryV1{}, false, errors.New("native page parent binding")
		}
		if len(rows) == 0 {
			return snapshotEntryV1{}, false, nil
		}
		slot := sort.Search(len(rows), func(i int) bool { return bytes.Compare(rows[i].key, key) > 0 }) - 1
		if slot < 0 {
			return snapshotEntryV1{}, false, nil
		}
		r := rows[slot]
		if lvl == 0 {
			if !bytes.Equal(key, r.key) {
				return snapshotEntryV1{}, false, nil
			}
			return lr15Row(string(r.key), r.object), true, nil
		}
		root, levelWant, first = r.child, int(lvl)-1, r.key
	}
	return snapshotEntryV1{}, false, errors.New("unexpected fixture tree depth")
}
