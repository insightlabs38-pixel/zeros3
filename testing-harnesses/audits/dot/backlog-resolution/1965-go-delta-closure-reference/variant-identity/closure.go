package delta

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type DV struct {
	StorageType, PathOrInlineDv string
	Offset                      *int64
	SizeInBytes, Cardinality    int64
}

func (d *DV) identity() string {
	if d == nil {
		return ""
	}
	s := d.StorageType + "\x00" + d.PathOrInlineDv
	if d.Offset != nil {
		s += "\x00" + strconv.FormatInt(*d.Offset, 10)
	}
	return s
}

type FileAction struct {
	Path           string
	Size           int64
	Stats          string
	DeletionVector *DV
}
type State struct {
	Live           map[string]FileAction
	MetadataID     string
	Reader, Writer int64
}
type Checkpoint struct {
	Name, File, SHA256 string
	Columns            []string
	Values             []map[string]json.RawMessage
}

func safePath(s string) (string, error) {
	u, e := url.Parse(s)
	if e != nil || u.Scheme != "" || u.Host != "" || u.RawQuery != "" || u.Fragment != "" || u.Path == "" || strings.HasPrefix(u.Path, "/") || strings.ContainsRune(u.Path, 0) {
		return "", fmt.Errorf("nonrelative Delta path")
	}
	for _, v := range strings.Split(u.Path, "/") {
		if v == "" || v == "." || v == ".." {
			return "", fmt.Errorf("noncanonical relative Delta path")
		}
	}
	return u.Path, nil
}

const z85 = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ.-:+=^!/*?&<>()[]{}@%$#"

func z85decode(s string) ([]byte, error) {
	if len(s)%5 != 0 {
		return nil, fmt.Errorf("z85 length")
	}
	b := make([]byte, 0, len(s)/5*4)
	for i := 0; i < len(s); i += 5 {
		var n uint64
		for _, v := range []byte(s[i : i+5]) {
			q := strings.IndexByte(z85, v)
			if q < 0 {
				return nil, fmt.Errorf("z85 symbol")
			}
			n = n*85 + uint64(q)
		}
		if n > 1<<32-1 {
			return nil, fmt.Errorf("z85 range")
		}
		b = binary.BigEndian.AppendUint32(b, uint32(n))
	}
	return b, nil
}
func (d *DV) file() (string, error) {
	if d.StorageType == "i" {
		return "", nil
	}
	if d.StorageType != "u" || len(d.PathOrInlineDv) < 20 {
		return "", fmt.Errorf("external DV requires relocation")
	}
	n := len(d.PathOrInlineDv) - 20
	b, e := z85decode(d.PathOrInlineDv[n:])
	if e != nil || len(b) != 16 {
		return "", fmt.Errorf("DV UUID")
	}
	x := hex.EncodeToString(b)
	u := x[:8] + "-" + x[8:12] + "-" + x[12:16] + "-" + x[16:20] + "-" + x[20:]
	p := d.PathOrInlineDv[:n]
	if p != "" {
		p += "/"
	}
	return safePath(p + "deletion_vector_" + u + ".bin")
}
func (d *DV) proof(root string, records int64) (string, error) {
	path, e := d.file()
	if e != nil {
		return "", e
	}
	if d.SizeInBytes < 12 || d.SizeInBytes > 1<<32-1 || d.Cardinality < 0 || records < 0 {
		return "", fmt.Errorf("DV geometry")
	}
	if path == "" {
		if d.Offset != nil {
			return "", fmt.Errorf("inline DV offset")
		}
		b, e := z85decode(d.PathOrInlineDv)
		if e != nil || int64(len(b)) < d.SizeInBytes || int64(len(b))-d.SizeInBytes > 3 {
			return "", fmt.Errorf("inline DV size")
		}
		for _, v := range b[d.SizeInBytes:] {
			if v != 0 {
				return "", fmt.Errorf("inline DV padding")
			}
		}
		b = b[:d.SizeInBytes]
		if binary.LittleEndian.Uint32(b) != 1681511377 {
			return "", fmt.Errorf("DV magic")
		}
		frame := binary.BigEndian.AppendUint32(nil, uint32(len(b)))
		frame = append(frame, b...)
		frame = binary.BigEndian.AppendUint32(frame, crc32.ChecksumIEEE(b))
		_, _, e = DVProof(bytes.NewReader(frame), int64(len(frame)), uint64(d.Cardinality), records)
		return "", e
	}
	f, e := os.Open(filepath.Join(root, path))
	if e != nil {
		return "", e
	}
	defer f.Close()
	var version [1]byte
	if _, e = io.ReadFull(f, version[:]); e != nil || version[0] != 1 {
		return "", fmt.Errorf("DV file version")
	}
	off := int64(0)
	if d.Offset != nil {
		off = *d.Offset
	}
	info, e := f.Stat()
	if e != nil || off < 1 || off > info.Size() || d.SizeInBytes+8 > info.Size()-off {
		return "", fmt.Errorf("DV file range")
	}
	_, _, e = DVProof(io.NewSectionReader(f, off, d.SizeInBytes+8), d.SizeInBytes+8, uint64(d.Cardinality), records)
	return path, e
}

type action struct {
	add, remove    *FileAction
	metadata       string
	reader, writer int64
	sidecar        string
	sideSize       int64
	checkpoint     *int64
}

func parseJSON(row map[string]json.RawMessage) (a action, e error) {
	for k, v := range row {
		switch k {
		case "add":
			a.add = &FileAction{}
			e = json.Unmarshal(v, a.add)
		case "remove":
			a.remove = &FileAction{}
			e = json.Unmarshal(v, a.remove)
		case "metaData":
			var m struct{ ID string }
			e = json.Unmarshal(v, &m)
			a.metadata = m.ID
		case "protocol":
			var p struct{ MinReaderVersion, MinWriterVersion int64 }
			e = json.Unmarshal(v, &p)
			a.reader, a.writer = p.MinReaderVersion, p.MinWriterVersion
		case "sidecar":
			var s struct {
				Path        string
				SizeInBytes int64
			}
			e = json.Unmarshal(v, &s)
			a.sidecar, a.sideSize = s.Path, s.SizeInBytes
		case "checkpointMetadata":
			var s struct{ Version int64 }
			e = json.Unmarshal(v, &s)
			a.checkpoint = &s.Version
		}
		if e != nil {
			return a, e
		}
	}
	return a, nil
}
func str(m map[string]json.RawMessage, k string) string {
	var x string
	json.Unmarshal(m[k], &x)
	return x
}
func num(m map[string]json.RawMessage, k string) int64 {
	var x int64
	json.Unmarshal(m[k], &x)
	return x
}
func leafAction(m map[string]json.RawMessage) (a action, e error) {
	makeFile := func(k string) *FileAction {
		p := str(m, k+".path")
		if p == "" {
			return nil
		}
		f := &FileAction{Path: p, Size: num(m, k+".size"), Stats: str(m, k+".stats")}
		if typ := str(m, k+".deletionVector.storageType"); typ != "" {
			d := &DV{StorageType: typ, PathOrInlineDv: str(m, k+".deletionVector.pathOrInlineDv"), SizeInBytes: num(m, k+".deletionVector.sizeInBytes"), Cardinality: num(m, k+".deletionVector.cardinality")}
			val := m[k+".deletionVector.offset"]
			if len(val) > 0 && string(val) != "null" {
				x := num(m, k+".deletionVector.offset")
				d.Offset = &x
			}
			f.DeletionVector = d
		}
		return f
	}
	a.add, a.remove = makeFile("add"), makeFile("remove")
	a.metadata = str(m, "metaData.id")
	a.reader, a.writer = num(m, "protocol.minReaderVersion"), num(m, "protocol.minWriterVersion")
	a.sidecar, a.sideSize = str(m, "sidecar.path"), num(m, "sidecar.sizeInBytes")
	return a, nil
}

type deltaBatch struct {
	adds           map[string]FileAction
	removes        map[[2]string]FileAction
	metadata       string
	reader, writer int64
}

func newBatch() *deltaBatch {
	return &deltaBatch{adds: map[string]FileAction{}, removes: map[[2]string]FileAction{}}
}
func (b *deltaBatch) add(a action) error {
	if a.add != nil {
		p, e := safePath(a.add.Path)
		if e != nil {
			return e
		}
		if _, ok := b.adds[p]; ok {
			return fmt.Errorf("duplicate live add path")
		}
		b.adds[p] = *a.add
	}
	if a.remove != nil {
		p, e := safePath(a.remove.Path)
		if e != nil {
			return e
		}
		k := [2]string{p, a.remove.DeletionVector.identity()}
		if _, ok := b.removes[k]; ok {
			return fmt.Errorf("duplicate remove logical file")
		}
		b.removes[k] = *a.remove
	}
	if a.metadata != "" {
		if b.metadata != "" {
			return fmt.Errorf("duplicate metadata")
		}
		b.metadata = a.metadata
	}
	if a.reader != 0 {
		if b.reader != 0 {
			return fmt.Errorf("duplicate protocol")
		}
		b.reader, b.writer = a.reader, a.writer
	}
	return nil
}
func (b *deltaBatch) apply(s *State) error {
	for k := range b.removes {
		if old, ok := s.Live[k[0]]; ok && old.DeletionVector.identity() == k[1] {
			delete(s.Live, k[0])
		}
	}
	for p, a := range b.adds {
		if _, ok := b.removes[[2]string{p, a.DeletionVector.identity()}]; ok {
			return fmt.Errorf("same logical file add/remove")
		}
		s.Live[p] = a
	}
	if b.metadata != "" {
		s.MetadataID = b.metadata
	}
	if b.reader != 0 {
		s.Reader, s.Writer = b.reader, b.writer
	}
	return nil
}
func streamJSON(p string, emit func(action) error) error {
	f, e := os.Open(p)
	if e != nil {
		return e
	}
	defer f.Close()
	d := json.NewDecoder(f)
	for {
		var row map[string]json.RawMessage
		e = d.Decode(&row)
		if e == io.EOF {
			return nil
		}
		if e != nil {
			return e
		}
		a, e := parseJSON(row)
		if e != nil {
			return e
		}
		if e = emit(a); e != nil {
			return e
		}
	}
}
func streamRows(p string, cp map[string]Checkpoint, emit func(action) error) error {
	if strings.HasSuffix(p, ".json") {
		return streamJSON(p, emit)
	}
	body, e := os.ReadFile(p)
	if e != nil {
		return e
	}
	sum := fmt.Sprintf("%x", sha256.Sum256(body))
	x, ok := cp[p]
	if !ok || x.SHA256 != sum {
		ok = false
		for _, candidate := range cp {
			if candidate.SHA256 == sum {
				x = candidate
				ok = true
				break
			}
		}
	}
	if !ok {
		return fmt.Errorf("physical checkpoint identity reference missing %s", p)
	}
	for _, v := range x.Values {
		a, e := leafAction(v)
		if e != nil {
			return e
		}
		if e = emit(a); e != nil {
			return e
		}
	}
	return nil
}

var classic = regexp.MustCompile(`^([0-9]{20})\.checkpoint\.parquet$`)
var multi = regexp.MustCompile(`^([0-9]{20})\.checkpoint\.([0-9]{10})\.([0-9]{10})\.parquet$`)
var uuidcp = regexp.MustCompile(`^([0-9]{20})\.checkpoint\.[0-9a-fA-F-]+\.(json|parquet)$`)

type candidate struct {
	v     int64
	files []string
}

func checkpoints(root string, target int64) ([]candidate, error) {
	dir := filepath.Join(root, "_delta_log")
	ls, e := os.ReadDir(dir)
	if e != nil {
		return nil, e
	}
	var out []candidate
	groups := map[[2]int64]map[int64]string{}
	for _, p := range ls {
		n := p.Name()
		m := classic.FindStringSubmatch(n)
		if m == nil {
			m = uuidcp.FindStringSubmatch(n)
		}
		if m != nil {
			v, _ := strconv.ParseInt(m[1], 10, 64)
			if v <= target {
				out = append(out, candidate{v, []string{"_delta_log/" + n}})
			}
			continue
		}
		if m = multi.FindStringSubmatch(n); m != nil {
			v, _ := strconv.ParseInt(m[1], 10, 64)
			i, _ := strconv.ParseInt(m[2], 10, 64)
			total, _ := strconv.ParseInt(m[3], 10, 64)
			if v <= target && i > 0 && i <= total {
				key := [2]int64{v, total}
				if groups[key] == nil {
					groups[key] = map[int64]string{}
				}
				groups[key][i] = "_delta_log/" + n
			}
		}
	}
	for k, m := range groups {
		if int64(len(m)) == k[1] {
			c := candidate{v: k[0]}
			for i := int64(1); i <= k[1]; i++ {
				c.files = append(c.files, m[i])
			}
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].v != out[j].v {
			return out[i].v > out[j].v
		}
		return len(out[i].files) < len(out[j].files)
	})
	return out, nil
}
func readCheckpoint(root string, c candidate, cp map[string]Checkpoint) (State, map[string]bool, error) {
	b := newBatch()
	selected := map[string]bool{}
	s := State{Live: map[string]FileAction{}}
	var sides []action
	for _, p := range c.files {
		selected[p] = true
		if e := streamRows(filepath.Join(root, p), cp, func(a action) error {
			if a.checkpoint != nil && *a.checkpoint != c.v {
				return fmt.Errorf("checkpoint version")
			}
			if a.sidecar != "" {
				sides = append(sides, a)
				return nil
			}
			return b.add(a)
		}); e != nil {
			return s, nil, e
		}
	}
	if len(sides) > 0 && (len(b.adds) > 0 || len(b.removes) > 0) {
		return s, nil, fmt.Errorf("mixed sidecar and embedded files")
	}
	for _, a := range sides {
		p, e := safePath(a.sidecar)
		if e != nil {
			return s, nil, e
		}
		if !strings.Contains(p, "/") {
			p = "_delta_log/_sidecars/" + p
		}
		if !strings.HasPrefix(p, "_delta_log/_sidecars/") || selected[p] {
			return s, nil, fmt.Errorf("sidecar path")
		}
		info, e := os.Stat(filepath.Join(root, p))
		if e != nil || info.Size() != a.sideSize {
			return s, nil, fmt.Errorf("sidecar size")
		}
		selected[p] = true
		if e := streamRows(filepath.Join(root, p), cp, func(a action) error {
			if a.metadata != "" || a.reader != 0 || a.sidecar != "" || a.checkpoint != nil {
				return fmt.Errorf("non-file sidecar action")
			}
			return b.add(a)
		}); e != nil {
			return s, nil, e
		}
	}
	if e := b.apply(&s); e != nil {
		return s, nil, e
	}
	if s.MetadataID == "" || s.Reader == 0 {
		return s, nil, fmt.Errorf("incomplete checkpoint")
	}
	return s, selected, nil
}
func Plan(root string, target int64, cp map[string]Checkpoint, genesis bool) (State, map[string]bool, int64, error) {
	s := State{Live: map[string]FileAction{}}
	paths := map[string]bool{}
	chosen := int64(-1)
	if !genesis {
		cs, e := checkpoints(root, target)
		if e != nil {
			return s, nil, -1, e
		}
		for _, c := range cs {
			a, p, e := readCheckpoint(root, c, cp)
			if e == nil {
				s, paths, chosen = a, p, c.v
				break
			}
		}
	}
	for v := chosen + 1; v <= target; v++ {
		p := fmt.Sprintf("_delta_log/%020d.json", v)
		b := newBatch()
		if e := streamJSON(filepath.Join(root, p), b.add); e != nil {
			return s, nil, chosen, e
		}
		if e := b.apply(&s); e != nil {
			return s, nil, chosen, e
		}
		paths[p] = true
	}
	if s.MetadataID == "" || s.Reader == 0 {
		return s, nil, chosen, fmt.Errorf("missing metadata/protocol")
	}
	for p, a := range s.Live {
		info, e := os.Stat(filepath.Join(root, p))
		if e != nil || info.Size() != a.Size {
			return s, nil, chosen, fmt.Errorf("data size")
		}
		paths[p] = true
		if a.DeletionVector != nil {
			var stats struct{ NumRecords *int64 }
			if e = json.Unmarshal([]byte(a.Stats), &stats); e != nil || stats.NumRecords == nil {
				return s, nil, chosen, fmt.Errorf("missing exact row count")
			}
			f, e := a.DeletionVector.proof(root, *stats.NumRecords)
			if e != nil {
				return s, nil, chosen, e
			}
			if f != "" {
				paths[f] = true
			}
		}
	}
	p := fmt.Sprintf("_delta_log/%020d.crc", target)
	if _, e := os.Stat(filepath.Join(root, p)); e == nil {
		paths[p] = true
	}
	return s, paths, chosen, nil
}
