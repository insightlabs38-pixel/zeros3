package main

import (
	"bytes"
	"cmp"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
)

// NARViewStock3605 is an immutable canonical Nix Archive metadata/selected-content
// view; names and link targets are raw byte spans, not normalized Unicode.
type NARViewStock3605 struct {
	r                io.ReaderAt
	owner            *VolumeReader
	offset, size, at int64
	nodes            []narIndexNodeStock3605
	children         []int
}
type narSpanStock3605 struct{ off, n int64 }
type narIndexNodeStock3605 struct {
	parent             int
	kind               uint8
	executable         bool
	name, target, data narSpanStock3605
	first, count       int
}
type NARNodeStock3605 struct {
	ID, Parent                               int
	Kind                                     string
	Executable                               bool
	NameBytes, TargetBytes, Size, DataOffset int64
	Children                                 int
}
type narFrameStock3605 struct {
	id       int
	last     narSpanStock3605
	children []int
}
type NARFileStock3605 struct {
	v    *NARViewStock3605
	data narSpanStock3605
}

func narBadStock3605(s string) error { return fmt.Errorf("NAR: %s", s) }
func (v *NARViewStock3605) read(p []byte, off int64) error {
	if off < 0 || off > v.size || int64(len(p)) > v.size-off {
		return narBadStock3605("source extent")
	}
	n, e := v.r.ReadAt(p, v.offset+off)
	if n != len(p) {
		return cmp.Or(e, io.ErrUnexpectedEOF)
	}
	if e != nil && e != io.EOF {
		return e
	}
	return nil
}
func (v *NARViewStock3605) span() (narSpanStock3605, error) {
	var b [8]byte
	if e := v.read(b[:], v.at); e != nil {
		return narSpanStock3605{}, e
	}
	v.at += 8
	n := binary.LittleEndian.Uint64(b[:])
	if n > uint64(v.size-v.at) {
		return narSpanStock3605{}, narBadStock3605("string extent")
	}
	x := narSpanStock3605{v.at, int64(n)}
	v.at += x.n
	k := int64((-n) & 7)
	if e := v.read(b[:k], v.at); e != nil {
		return narSpanStock3605{}, e
	}
	for _, z := range b[:k] {
		if z != 0 {
			return narSpanStock3605{}, narBadStock3605("nonzero string padding")
		}
	}
	v.at += k
	return x, nil
}
func (v *NARViewStock3605) token() (string, error) {
	x, e := v.span()
	if e != nil {
		return "", e
	}
	var b [16]byte
	if x.n > int64(len(b)) {
		return "", narBadStock3605("unknown token")
	}
	if e = v.read(b[:x.n], x.off); e != nil {
		return "", e
	}
	return string(b[:x.n]), nil
}
func (v *NARViewStock3605) want(s string) error {
	k, e := v.token()
	if e != nil {
		return e
	}
	if k != s {
		return narBadStock3605("unexpected token")
	}
	return nil
}
func (v *NARViewStock3605) compare(a, b narSpanStock3605) (int, error) {
	var p, q [1024]byte
	for off := int64(0); off < min(a.n, b.n); {
		n := min(int64(len(p)), min(a.n, b.n)-off)
		if e := v.read(p[:n], a.off+off); e != nil {
			return 0, e
		}
		if e := v.read(q[:n], b.off+off); e != nil {
			return 0, e
		}
		if d := bytes.Compare(p[:n], q[:n]); d != 0 {
			return d, nil
		}
		off += n
	}
	return cmp.Compare(a.n, b.n), nil
}
func (v *NARViewStock3605) compareString(a narSpanStock3605, b string) (int, error) {
	var p [1024]byte
	for off := int64(0); off < min(a.n, int64(len(b))); {
		n := min(int64(len(p)), min(a.n, int64(len(b)))-off)
		if e := v.read(p[:n], a.off+off); e != nil {
			return 0, e
		}
		if d := bytes.Compare(p[:n], []byte(b[off:off+n])); d != 0 {
			return d, nil
		}
		off += n
	}
	return cmp.Compare(a.n, int64(len(b))), nil
}
func (v *NARViewStock3605) nameValid(a narSpanStock3605) error {
	if a.n == 0 {
		return narBadStock3605("empty entry name")
	}
	var p [1024]byte
	for off := int64(0); off < a.n; {
		n := min(int64(len(p)), a.n-off)
		if e := v.read(p[:n], a.off+off); e != nil {
			return e
		}
		if bytes.IndexByte(p[:n], 0) >= 0 || bytes.IndexByte(p[:n], '/') >= 0 {
			return narBadStock3605("non-component entry name")
		}
		if off == 0 && (a.n == 1 && p[0] == '.' || a.n == 2 && p[0] == '.' && p[1] == '.') {
			return narBadStock3605("non-component entry name")
		}
		off += n
	}
	return nil
}
func (v *NARViewStock3605) start(parent int, name narSpanStock3605) (int, bool, error) {
	if e := v.want("("); e != nil {
		return 0, false, e
	}
	if e := v.want("type"); e != nil {
		return 0, false, e
	}
	k, e := v.token()
	if e != nil {
		return 0, false, e
	}
	n := narIndexNodeStock3605{parent: parent, name: name}
	switch k {
	case "regular":
		n.kind = 1
		k, e = v.token()
		if e != nil {
			return 0, false, e
		}
		if k == "executable" {
			n.executable = true
			if e = v.want(""); e != nil {
				return 0, false, e
			}
			k, e = v.token()
			if e != nil {
				return 0, false, e
			}
		}
		if k != "contents" {
			return 0, false, narBadStock3605("regular contents token")
		}
		n.data, e = v.span()
		if e != nil {
			return 0, false, e
		}
		if e = v.want(")"); e != nil {
			return 0, false, e
		}
	case "symlink":
		n.kind = 2
		if e = v.want("target"); e != nil {
			return 0, false, e
		}
		n.target, e = v.span()
		if e != nil {
			return 0, false, e
		}
		if e = v.want(")"); e != nil {
			return 0, false, e
		}
	case "directory":
		n.kind = 3
	default:
		return 0, false, narBadStock3605("unknown node type")
	}
	id := len(v.nodes)
	v.nodes = append(v.nodes, n)
	return id, n.kind == 3, nil
}
func OpenNARStock3605(r io.ReaderAt, size, offset, length int64) (*NARViewStock3605, error) {
	if r == nil || size < 0 || offset < 0 || offset > size {
		return nil, narBadStock3605("source geometry")
	}
	if length == 0 {
		length = size - offset
	}
	if length < 24 || length > size-offset {
		return nil, narBadStock3605("view geometry")
	}
	v := &NARViewStock3605{r: r, offset: offset, size: length}
	if e := v.want("nix-archive-1"); e != nil {
		return nil, e
	}
	id, dir, e := v.start(-1, narSpanStock3605{})
	if e != nil {
		return nil, e
	}
	var stack []narFrameStock3605
	if dir {
		stack = append(stack, narFrameStock3605{id: id})
	}
	for len(stack) > 0 {
		f := &stack[len(stack)-1]
		k, e := v.token()
		if e != nil {
			return nil, e
		}
		if k == ")" {
			n := &v.nodes[f.id]
			n.first, n.count = len(v.children), len(f.children)
			v.children = append(v.children, f.children...)
			stack = stack[:len(stack)-1]
			if len(stack) > 0 {
				if e = v.want(")"); e != nil {
					return nil, e
				}
			}
			continue
		}
		if k != "entry" {
			return nil, narBadStock3605("directory entry token")
		}
		if e = v.want("("); e != nil {
			return nil, e
		}
		if e = v.want("name"); e != nil {
			return nil, e
		}
		name, e := v.span()
		if e != nil {
			return nil, e
		}
		if e = v.nameValid(name); e != nil {
			return nil, e
		}
		if len(f.children) > 0 {
			d, e := v.compare(f.last, name)
			if e != nil {
				return nil, e
			}
			if d >= 0 {
				return nil, narBadStock3605("directory names not strictly ordered")
			}
		}
		f.last = name
		if e = v.want("node"); e != nil {
			return nil, e
		}
		child, isDir, e := v.start(f.id, name)
		if e != nil {
			return nil, e
		}
		f.children = append(f.children, child)
		if isDir {
			stack = append(stack, narFrameStock3605{id: child})
		} else if e = v.want(")"); e != nil {
			return nil, e
		}
	}
	if v.at != length {
		return nil, narBadStock3605("trailing archive bytes")
	}
	return v, nil
}
func (v *NARViewStock3605) Close() error {
	if v.owner != nil {
		return v.owner.Close()
	}
	return nil
}
func (v *NARViewStock3605) NodeCount() int { return len(v.nodes) }
func (v *NARViewStock3605) Node(id int) (NARNodeStock3605, error) {
	if id < 0 || id >= len(v.nodes) {
		return NARNodeStock3605{}, os.ErrNotExist
	}
	n := v.nodes[id]
	kind := "regular"
	if n.kind == 2 {
		kind = "symlink"
	} else if n.kind == 3 {
		kind = "directory"
	}
	return NARNodeStock3605{ID: id, Parent: n.parent, Kind: kind, Executable: n.executable, NameBytes: n.name.n, TargetBytes: n.target.n, Size: n.data.n, DataOffset: n.data.off, Children: n.count}, nil
}
func (v *NARViewStock3605) readText(x narSpanStock3605) (string, error) {
	if x.n > int64(math.MaxInt) {
		return "", narBadStock3605("text not addressable")
	}
	b := make([]byte, int(x.n))
	if e := v.read(b, x.off); e != nil {
		return "", e
	}
	return string(b), nil
}
func (v *NARViewStock3605) Name(id int) (string, error) {
	if id < 0 || id >= len(v.nodes) {
		return "", os.ErrNotExist
	}
	return v.readText(v.nodes[id].name)
}
func (v *NARViewStock3605) Readlink(id int) (string, error) {
	if id < 0 || id >= len(v.nodes) {
		return "", os.ErrNotExist
	}
	n := v.nodes[id]
	if n.kind != 2 {
		return "", narBadStock3605("not a symlink")
	}
	return v.readText(n.target)
}
func (v *NARViewStock3605) ListDir(id int, fn func(NARNodeStock3605) error) error {
	if id < 0 || id >= len(v.nodes) {
		return os.ErrNotExist
	}
	n := v.nodes[id]
	if n.kind != 3 {
		return narBadStock3605("not a directory")
	}
	for _, x := range v.children[n.first : n.first+n.count] {
		q, e := v.Node(x)
		if e != nil {
			return e
		}
		if e = fn(q); e != nil {
			return e
		}
	}
	return nil
}
func (v *NARViewStock3605) Lookup(path string) (NARNodeStock3605, error) {
	if path == "" || path == "/" {
		return v.Node(0)
	}
	id := 0
	for _, part := range strings.Split(strings.TrimPrefix(path, "/"), "/") {
		if part == "" || part == "." || part == ".." || strings.IndexByte(part, 0) >= 0 {
			return NARNodeStock3605{}, narBadStock3605("noncanonical path")
		}
		n := v.nodes[id]
		if n.kind != 3 {
			return NARNodeStock3605{}, narBadStock3605("not a directory")
		}
		lo, hi := n.first, n.first+n.count
		for lo < hi {
			mid := lo + (hi-lo)/2
			d, e := v.compareString(v.nodes[v.children[mid]].name, part)
			if e != nil {
				return NARNodeStock3605{}, e
			}
			if d < 0 {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		if lo == n.first+n.count {
			return NARNodeStock3605{}, os.ErrNotExist
		}
		id = v.children[lo]
		d, e := v.compareString(v.nodes[id].name, part)
		if e != nil {
			return NARNodeStock3605{}, e
		}
		if d != 0 {
			return NARNodeStock3605{}, os.ErrNotExist
		}
	}
	return v.Node(id)
}
func (v *NARViewStock3605) OpenFile(id int) (*NARFileStock3605, error) {
	if id < 0 || id >= len(v.nodes) {
		return nil, os.ErrNotExist
	}
	n := v.nodes[id]
	if n.kind != 1 {
		return nil, narBadStock3605("not a regular file")
	}
	return &NARFileStock3605{v: v, data: n.data}, nil
}
func (f *NARFileStock3605) Size() int64 { return f.data.n }
func (f *NARFileStock3605) ReadAt(p []byte, off int64) (int, error) {
	if off < 0 {
		return 0, narBadStock3605("negative file offset")
	}
	if len(p) == 0 {
		return 0, nil
	}
	if off >= f.data.n {
		return 0, io.EOF
	}
	n := min(int64(len(p)), f.data.n-off)
	if e := f.v.read(p[:n], f.data.off+off); e != nil {
		return 0, e
	}
	if n < int64(len(p)) {
		return int(n), io.EOF
	}
	return int(n), nil
}
