package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

type hudiStat1971 struct {
	partition, id, path, base, prev string
	logs                            []string
	size                            int64
}
type hudiEvent1971 struct {
	requested, completion, kind string
	writes                      []hudiStat1971
	replaces                    map[string][]string
}
type hudiGroup1971 struct{ partition, id string }
type hudiSlice1971 struct {
	Base string
	Logs []string
}

const hudiNameField1971 = 1 << 30 // dynamic Hudi Avro schema uses names rather than Iceberg IDs
func hudiRelative1971(p string) (string, error) {
	if p == "" || strings.HasPrefix(p, "/") || strings.Contains(p, "://") || strings.ContainsRune(p, 0) {
		return "", fmt.Errorf("nonrelative Hudi path")
	}
	for _, v := range strings.Split(p, "/") {
		if v == "" || v == "." || v == ".." {
			return "", fmt.Errorf("noncanonical Hudi path")
		}
	}
	return p, nil
}
func hudiJoin1971(part, name string) (string, error) {
	if part == "" {
		return hudiRelative1971(name)
	}
	return hudiRelative1971(part + "/" + name)
}
func hudiString1971(b []byte) (string, int, error) {
	n, k := binary.Varint(b)
	if k <= 0 || n < 0 || n > int64(len(b)-k) || !utf8.Valid(b[k:k+int(n)]) {
		return "", 0, fmt.Errorf("invalid Avro string")
	}
	return string(b[k : k+int(n)]), k + int(n), nil
}
func hudiUnion1971(t *bergAvroType, b []byte) (*bergAvroType, []byte, error) {
	for t != nil && t.kind == "union" {
		v, n := binary.Varint(b)
		if n <= 0 || v < 0 || v >= int64(len(t.union)) {
			return nil, nil, fmt.Errorf("invalid Avro union")
		}
		t, b = t.union[v], b[n:]
	}
	if t != nil && t.kind == "null" {
		return nil, nil, nil
	}
	return t, b, nil
}
func hudiArrayStrings1971(t *bergAvroType, b []byte) ([]string, error) {
	t, b, e := hudiUnion1971(t, b)
	if e != nil || t == nil {
		return nil, e
	}
	if t.kind != "array" {
		return nil, fmt.Errorf("expected Avro array")
	}
	var out []string
	var err error
	n, ok := t.items(b, 0, func(v []byte) {
		if err != nil {
			return
		}
		it, raw, e := hudiUnion1971(t.item, v)
		if e != nil || it == nil || it.kind != "string" {
			err = fmt.Errorf("invalid Avro array element")
			return
		}
		q, n, e := hudiString1971(raw)
		if e != nil || n != len(raw) {
			err = fmt.Errorf("bad string element")
			return
		}
		out = append(out, q)
	})
	if !ok || n != len(b) {
		return nil, fmt.Errorf("invalid Avro array geometry")
	}
	return out, err
}
func hudiRecord1971(r *bergAvroRecord, e *hudiEvent1971) error {
	t, b, _ := r.value(hudiNameField1971, "partitionToWriteStats")
	if t == nil || t.kind != "map" {
		return fmt.Errorf("no Hudi write map")
	}
	var bad error
	seen := map[string]bool{}
	n, ok := t.items(b, 0, func(raw []byte) {
		if bad != nil {
			return
		}
		part, k, err := hudiString1971(raw)
		if err != nil || seen[part] {
			bad = fmt.Errorf("bad/duplicate partition")
			return
		}
		seen[part] = true
		array, body, err := hudiUnion1971(t.item, raw[k:])
		if err != nil || array == nil || array.kind != "array" {
			bad = fmt.Errorf("bad Hudi write items")
			return
		}
		used, good := array.items(body, 0, func(v []byte) {
			if bad != nil {
				return
			}
			rec, b, err := hudiUnion1971(array.item, v)
			if err != nil || rec == nil {
				bad = fmt.Errorf("invalid stat record")
				return
			}
			x, err := rec.cut(b)
			if err != nil {
				bad = err
				return
			}
			var w hudiStat1971
			w.partition = part
			w.id, _ = x.text(hudiNameField1971, "fileId")
			w.path, _ = x.text(hudiNameField1971, "path")
			w.base, _ = x.text(hudiNameField1971, "baseFile")
			w.prev, _ = x.text(hudiNameField1971, "prevCommit")
			if p, yes := x.text(hudiNameField1971, "partitionPath"); yes && p != part {
				bad = fmt.Errorf("Hudi partition mismatch")
				return
			}
			if n, yes := x.long(hudiNameField1971, "fileSizeInBytes"); yes {
				w.size = n
			} else {
				w.size = -1
			}
			a, b, _ := x.value(hudiNameField1971, "logFiles")
			w.logs, err = hudiArrayStrings1971(a, b)
			if err != nil {
				bad = err
				return
			}
			if w.id == "" || w.path == "" {
				bad = fmt.Errorf("missing stat path/id")
				return
			}
			e.writes = append(e.writes, w)
		})
		if !good || used != len(body) {
			bad = fmt.Errorf("invalid Hudi write stats array")
		}
	})
	if !ok || n != len(b) {
		return fmt.Errorf("invalid Hudi map geometry")
	}
	if bad != nil {
		return bad
	}
	t, b, _ = r.value(hudiNameField1971, "partitionToReplaceFileIds")
	if t == nil {
		return nil
	}
	if t.kind != "map" {
		return fmt.Errorf("replace map kind")
	}
	e.replaces = map[string][]string{}
	n, ok = t.items(b, 0, func(v []byte) {
		if bad != nil {
			return
		}
		p, k, err := hudiString1971(v)
		if err != nil {
			bad = err
			return
		}
		if _, exists := e.replaces[p]; exists {
			bad = fmt.Errorf("duplicate replacement partition")
			return
		}
		e.replaces[p], bad = hudiArrayStrings1971(t.item, v[k:])
	})
	if !ok || n != len(b) {
		return fmt.Errorf("replace map geometry")
	}
	return bad
}

var hudiTimeline1971 = regexp.MustCompile(`^([0-9]+)_([0-9]+)\.([a-z]+)$`)

func hudiEvents1971(root, cut string) ([]hudiEvent1971, error) {
	dir := filepath.Join(root, ".hoodie", "timeline")
	hist := filepath.Join(dir, "history")
	if _, e := os.Stat(hist); e == nil {
		if e = filepath.WalkDir(hist, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if !d.IsDir() {
				x, e := d.Info()
				if e != nil {
					return e
				}
				if x.Size() > 0 {
					return fmt.Errorf("archived timeline not covered")
				}
			}
			return nil
		}); e != nil {
			return nil, e
		}
	}
	entries, e := os.ReadDir(dir)
	if e != nil {
		return nil, e
	}
	var out []hudiEvent1971
	for _, f := range entries {
		if f.IsDir() {
			continue
		}
		m := hudiTimeline1971.FindStringSubmatch(f.Name())
		if m == nil || cut != "" && m[2] > cut {
			continue
		}
		switch m[3] {
		case "clean", "savepoint", "indexing":
			continue
		case "commit", "deltacommit", "replacecommit":
		default:
			return nil, fmt.Errorf("unsupported completed timeline action %s", m[3])
		}
		raw, e := os.ReadFile(filepath.Join(dir, f.Name()))
		if e != nil {
			return nil, e
		}
		av, e := bergAvroOpen(raw)
		if e != nil {
			return nil, e
		}
		v := hudiEvent1971{requested: m[1], completion: m[2], kind: m[3]}
		records := 0
		if e = av.each(nil, func(r *bergAvroRecord) error {
			records++
			if records != 1 {
				return fmt.Errorf("multiple timeline records")
			}
			return hudiRecord1971(r, &v)
		}); e != nil {
			return nil, e
		}
		if records != 1 {
			return nil, fmt.Errorf("missing event record")
		}
		out = append(out, v)
	}
	slices.SortFunc(out, func(a, b hudiEvent1971) int { return strings.Compare(a.completion, b.completion) })
	for i := range out {
		if i > 0 && out[i-1].requested >= out[i].requested {
			return nil, fmt.Errorf("nonsequential requested timeline not covered")
		}
	}
	return out, nil
}
func hudiClosure1971(root, cut string) (map[hudiGroup1971]hudiSlice1971, map[string]bool, map[string]bool, error) {
	ev, e := hudiEvents1971(root, cut)
	if e != nil {
		return nil, nil, nil, e
	}
	groups := map[hudiGroup1971]hudiSlice1971{}
	instants := map[string]bool{}
	sizes := map[string]int64{}
	for _, v := range ev {
		instants[v.requested] = true
		for p, ids := range v.replaces {
			for _, id := range ids {
				k := hudiGroup1971{p, id}
				if _, ok := groups[k]; !ok {
					return nil, nil, nil, fmt.Errorf("unknown replaced group")
				}
				delete(groups, k)
			}
		}
		for _, w := range v.writes {
			path, e := hudiRelative1971(w.path)
			if e != nil {
				return nil, nil, nil, e
			}
			dir, name := filepath.ToSlash(filepath.Dir(path)), filepath.Base(path)
			if dir == "." {
				dir = ""
			}
			if dir != w.partition {
				return nil, nil, nil, fmt.Errorf("physical partition")
			}
			k := hudiGroup1971{w.partition, w.id}
			cur := groups[k]
			if strings.HasPrefix(name, ".") && strings.Contains(name, ".log.") {
				if !strings.HasPrefix(name, "."+w.id+"_") {
					return nil, nil, nil, fmt.Errorf("log group")
				}
				if w.base != "" && w.base != "null" {
					p, e := hudiJoin1971(w.partition, w.base)
					if e != nil {
						return nil, nil, nil, e
					}
					if cur.Base != "" && cur.Base != p {
						return nil, nil, nil, fmt.Errorf("log base changed")
					}
					cur.Base = p
				}
				if !slices.Contains(cur.Logs, path) {
					cur.Logs = append(cur.Logs, path)
				}
				for _, name := range w.logs {
					p, e := hudiJoin1971(w.partition, name)
					if e != nil {
						return nil, nil, nil, e
					}
					if !slices.Contains(cur.Logs, p) {
						cur.Logs = append(cur.Logs, p)
					}
				}
			} else {
				if !strings.HasPrefix(name, w.id+"_") {
					return nil, nil, nil, fmt.Errorf("base group")
				}
				cur = hudiSlice1971{Base: path}
			}
			groups[k] = cur
			if w.size >= 0 {
				sizes[path] = w.size
			}
		}
	}
	active := map[string]bool{}
	for _, v := range groups {
		if v.Base != "" {
			active[v.Base] = true
		}
		for _, p := range v.Logs {
			active[p] = true
		}
	}
	for p := range active {
		st, e := os.Stat(filepath.Join(root, p))
		if e != nil || !st.Mode().IsRegular() || st.Size() < sizes[p] {
			return nil, nil, nil, fmt.Errorf("active Hudi file missing/short: %s", p)
		}
	}
	return groups, active, instants, nil
}

type hudiBlock1971 struct {
	Type                  uint32
	Instant               string
	ContentBytes, Records int64
	Start, End            int64
}

func hudiLog1971(r io.ReaderAt, size int64, instants map[string]bool) ([]hudiBlock1971, error) {
	var out []hudiBlock1971
	at := int64(0)
	read := func(p []byte, off int64) error {
		if off < 0 || off > size || int64(len(p)) > size-off {
			return io.ErrUnexpectedEOF
		}
		return repPQreadFull(r, p, off)
	}
	for at < size {
		start := at
		var head [22]byte
		if e := read(head[:], at); e != nil {
			return nil, e
		}
		if string(head[:6]) != "#HUDI#" || binary.BigEndian.Uint32(head[14:]) != 1 {
			return nil, fmt.Errorf("invalid actual Hudi frame")
		}
		length := binary.BigEndian.Uint64(head[6:])
		if length > uint64(size-at-14) || length < 16 {
			return nil, fmt.Errorf("Hudi block bounds")
		}
		end := at + 14 + int64(length)
		typ := binary.BigEndian.Uint32(head[18:])
		at += 22
		parseMap := func() (map[uint32]string, error) {
			var w [8]byte
			if at > end-12 || read(w[:4], at) != nil {
				return nil, io.ErrUnexpectedEOF
			}
			count := binary.BigEndian.Uint32(w[:4])
			at += 4
			if uint64(count) > uint64(end-at-8)/8 {
				return nil, fmt.Errorf("Hudi metadata map")
			}
			m := map[uint32]string{}
			for i := uint32(0); i < count; i++ {
				if at > end-16 || read(w[:], at) != nil {
					return nil, io.ErrUnexpectedEOF
				}
				k, n := binary.BigEndian.Uint32(w[:4]), binary.BigEndian.Uint32(w[4:])
				at += 8
				if int64(n) > end-at-8 {
					return nil, io.ErrUnexpectedEOF
				}
				if _, ok := m[k]; ok {
					return nil, fmt.Errorf("duplicate Hudi metadata")
				}
				// Only the completed requested instant is needed for physical closure.
				if k == 0 {
					if n > 128 {
						return nil, fmt.Errorf("Hudi instant width")
					}
					b := make([]byte, n)
					if e := read(b, at); e != nil {
						return nil, e
					}
					m[k] = string(b)
				} else {
					m[k] = ""
				}
				at += int64(n)
			}
			return m, nil
		}
		h, e := parseMap()
		if e != nil {
			return nil, e
		}
		if !instants[h[0]] {
			return nil, fmt.Errorf("uncommitted Hudi log block")
		}
		var word [8]byte
		if at > end-16 || read(word[:], at) != nil {
			return nil, io.ErrUnexpectedEOF
		}
		n := binary.BigEndian.Uint64(word[:])
		at += 8
		if end-at < 12 || n > uint64(end-at-12) {
			return nil, io.ErrUnexpectedEOF
		}
		records := int64(-1)
		switch typ {
		case 5:
			f, e := repPQOpen(io.NewSectionReader(r, at, int64(n)), int64(n), repStructuredParquetLimits())
			if e != nil {
				return nil, e
			}
			records = f.NumRows
		case 1, 3, 4, 6:
		default:
			return nil, fmt.Errorf("unsupported Hudi block type %d", typ)
		}
		at += int64(n)
		if _, e = parseMap(); e != nil {
			return nil, e
		}
		if at != end-8 || read(word[:], at) != nil || binary.BigEndian.Uint64(word[:]) != length+6 {
			return nil, fmt.Errorf("Hudi reverse block extent")
		}
		at = end
		out = append(out, hudiBlock1971{typ, h[0], int64(n), records, start, end})
	}
	return out, nil
}
func TestBacklogReferenceHudiTimeline1971(t *testing.T) {
	root := "/tmp/zs-resume/studies/1969/data"
	raw, e := os.ReadFile(filepath.Join(root, "producer-receipts.json"))
	if e != nil {
		t.Fatal(e)
	}
	var r struct {
		Snapshots []struct {
			Table, Completion string
			Step, Rows        int
			Slices            []struct {
				FileID          string `json:"file_id"`
				Partition, Base string
				Logs            []string
			}
			Selected []struct {
				Path, SHA256 string
				Bytes        int
			}
		}
	}
	if e = json.Unmarshal(raw, &r); e != nil {
		t.Fatal(e)
	}
	var nlogs, blocks int
	seenLogs := map[string]bool{}
	for _, x := range r.Snapshots {
		t.Run(fmt.Sprintf("%s/%d", x.Table, x.Step), func(t *testing.T) {
			capRoot := filepath.Join(root, "captures", x.Table, fmt.Sprint(x.Step))
			final := filepath.Join(root, x.Table)
			got, paths, inst, e := hudiClosure1971(capRoot, "")
			if e != nil {
				t.Fatal(e)
			}
			historical, hp, _, e := hudiClosure1971(final, x.Completion)
			if e != nil || len(historical) != len(got) || len(hp) != len(paths) {
				t.Fatal("historical physical groups", e)
			}
			if len(got) != len(x.Slices) {
				t.Fatal("actual group count")
			}
			for _, v := range x.Slices {
				k := hudiGroup1971{v.Partition, v.FileID}
				a, ok := got[k]
				h, yes := historical[k]
				if !ok || !yes || a.Base != v.Base || h.Base != v.Base || !slices.Equal(a.Logs, v.Logs) || !slices.Equal(h.Logs, v.Logs) {
					t.Fatal("actual independent slice", k, a, h, v)
				}
			}
			hashes := map[string]string{}
			for _, v := range x.Selected {
				hashes[v.Path] = v.SHA256
			}
			for p := range paths {
				a, e := os.ReadFile(filepath.Join(capRoot, p))
				if e != nil || fmt.Sprintf("%x", sha256.Sum256(a)) != hashes[p] {
					t.Fatal("captured content", p, e)
				}
				b, e := os.ReadFile(filepath.Join(final, p))
				if e != nil || !bytes.Equal(a, b) {
					t.Fatal("retained actual body", p, e)
				}
				if strings.Contains(filepath.Base(p), ".log.") && !seenLogs[x.Table+p] {
					seenLogs[x.Table+p] = true
					nlogs++
					parsed, e := hudiLog1971(bytes.NewReader(a), int64(len(a)), inst)
					if e != nil {
						t.Fatal("actual native Hudi log", p, e)
					}
					blocks += len(parsed)
					t.Logf("log=%s block=%+v", p, parsed)
				}
			}
			_, md, _, e := hudiClosure1971(filepath.Join(capRoot, ".hoodie", "metadata"), "")
			if e != nil {
				t.Fatal("metadata table closure", e)
			}
			for p := range md {
				if _, ok := hashes[".hoodie/metadata/"+p]; !ok {
					t.Fatal("metadata missing", p)
				}
			}
			// Exact recursive selection includes metadata control. Compare actual path set
			// with prior independent copy receipts; in this panel every metadata body is live.
			expected := map[string]bool{}
			for p := range paths {
				expected[p] = true
			}
			for p := range hashes {
				if strings.HasPrefix(p, ".hoodie/metadata/") {
					q := strings.TrimPrefix(p, ".hoodie/metadata/")
					if strings.HasPrefix(q, ".hoodie/") || md[q] || strings.HasPrefix(filepath.Base(q), ".hoodie_partition_metadata") {
						expected[p] = true
					}
				} else if strings.HasPrefix(p, ".hoodie/") || strings.HasPrefix(filepath.Base(p), ".hoodie_partition_metadata") {
					expected[p] = true
				}
			}
			if len(expected) != len(hashes) {
				t.Fatal("recursive selected closure divergence", len(expected), len(hashes))
			}
			t.Logf("table=%s step=%d rows=%d current_files=%d metadata_active=%d exact", x.Table, x.Step, x.Rows, len(paths), len(md))
		})
	}
	if len(r.Snapshots) != 20 || nlogs != 4 || blocks != 4 {
		t.Fatal("actual source coverage", len(r.Snapshots), nlogs, blocks)
	}
}
