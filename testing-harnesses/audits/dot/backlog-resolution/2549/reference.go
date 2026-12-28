package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

type counted2549 struct {
	r          io.ReaderAt
	size, read int64
	calls      int
}

func (c *counted2549) readAt(off int64, n int) ([]byte, error) {
	if off < 0 || off > c.size || n < 0 || int64(n) > c.size-off {
		return nil, fmt.Errorf("metadata extent")
	}
	b := make([]byte, n)
	nn, e := c.r.ReadAt(b, off)
	if nn != n || e != nil {
		return nil, fmt.Errorf("metadata read: %v", e)
	}
	c.read += int64(n)
	c.calls++
	return b, nil
}

// CFrame's uint16-sized metalayer index maps names to absolute offsets of
// bin32 entries. Read and verify the directory and bin headers while only
// fetching the desired B2ND value, not arbitrary unrelated opaque blobs.
func selectMeta2549(r *counted2549) ([]byte, error) {
	bad := func() ([]byte, error) { return nil, fmt.Errorf("observed metalayer geometry") }
	h, e := r.readAt(0, 94)
	if e != nil {
		return nil, e
	}
	if !bytes.Equal(h[:11], []byte{0x9e, 0xa8, 'b', '2', 'f', 'r', 'a', 'm', 'e', 0, 0xd2}) || h[15] != 0xcf || binary.BigEndian.Uint64(h[16:]) != uint64(r.size) || h[87] != 0x93 || h[88] != 0xcd || h[91] != 0xde {
		return bad()
	}
	hlen := int64(binary.BigEndian.Uint32(h[11:]))
	mapEnd := int64(87 + int(binary.BigEndian.Uint16(h[89:])))
	count := int(binary.BigEndian.Uint16(h[92:]))
	if count < 1 || hlen > r.size || mapEnd < 94 || mapEnd > hlen-3 {
		return bad()
	}
	directory, e := r.readAt(94, int(mapEnd-94)+3)
	if e != nil {
		return nil, e
	}
	if directory[len(directory)-3] != 0xdc || int(binary.BigEndian.Uint16(directory[len(directory)-2:])) != count {
		return bad()
	}
	d := directory[:len(directory)-3]
	at := 0
	offsets := map[int64]string{}
	names := map[string]bool{}
	for j := 0; j < count; j++ {
		if at >= len(d) {
			return bad()
		}
		tag := d[at]
		at++
		var n int
		switch {
		case tag >= 0xa0 && tag <= 0xbf:
			n = int(tag & 31)
		case tag == 0xd9:
			if at >= len(d) {
				return bad()
			}
			n = int(d[at])
			at++
		case tag == 0xda:
			if len(d)-at < 2 {
				return bad()
			}
			n = int(binary.BigEndian.Uint16(d[at:]))
			at += 2
		default:
			return bad()
		}
		if n < 1 || len(d)-at < n+5 || d[at+n] != 0xd2 {
			return bad()
		}
		name := string(d[at : at+n])
		at += n + 1
		off := int64(binary.BigEndian.Uint32(d[at:]))
		at += 4
		if names[name] || off < mapEnd+3 || off >= hlen {
			return bad()
		}
		if _, ok := offsets[off]; ok {
			return bad()
		}
		names[name] = true
		offsets[off] = name
	}
	if at != len(d) {
		return bad()
	}
	pos := mapEnd + 3
	var found []byte
	for j := 0; j < count; j++ {
		name, ok := offsets[pos]
		if !ok || hlen-pos < 5 {
			return bad()
		}
		b, e := r.readAt(pos, 5)
		if e != nil {
			return nil, e
		}
		if b[0] != 0xc6 {
			return bad()
		}
		n := int64(binary.BigEndian.Uint32(b[1:]))
		pos += 5
		if n > hlen-pos {
			return bad()
		}
		if name == "b2nd" {
			if n == 0 || n > 4<<20 {
				return bad()
			}
			found, e = r.readAt(pos, int(n))
			if e != nil {
				return nil, e
			}
		}
		pos += n
	}
	if pos != hlen || len(found) == 0 {
		return bad()
	}
	return found, nil
}
func main() {
	type fixture struct {
		Name, Path, SHA, MetadataSHA string
		Header                       int64
	}
	b, e := os.ReadFile("fixtures.json")
	if e != nil {
		panic(e)
	}
	var rows []fixture
	if e = json.Unmarshal(b, &rows); e != nil {
		panic(e)
	}
	for _, r := range rows {
		f, e := os.Open(r.Path)
		if e != nil {
			panic(e)
		}
		h := sha256.New()
		n, e := io.Copy(h, f)
		if e != nil || fmt.Sprintf("%x", h.Sum(nil)) != r.SHA {
			panic("source pin")
		}
		c := &counted2549{r: f, size: n}
		m, e := selectMeta2549(c)
		if e != nil {
			panic(fmt.Sprintf("%s: %v", r.Name, e))
		}
		if fmt.Sprintf("%x", sha256.Sum256(m)) != r.MetadataSHA {
			panic("actual selected metadata hash")
		}
		fmt.Printf("actual %s fullHeader=%d selectedMetadata=%d sourceRead=%d calls=%d\n", r.Name, r.Header, len(m), c.read, c.calls)
		f.Close()
	}
}
