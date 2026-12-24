package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"math"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// =============================================================================
// 16zg. Generations read from afar: S3 names, tensors, incremental restores (DF178)
//
// A generation of a file tree, a checkpoint group among them, is used where it is not stored: by jobs on other hosts. Three
// ways lead to it on a running server. What they return differs in kind and is kept apart.
//
// Files under S3 names. The bucket "tree-UUID-GENERATION" holds the files of that generation, "tree-UUID" those of the
// head, under their paths, to ListObjectsV2, HEAD and GET with ranges and conditions. It is a name and not a bucket:
// nothing is stored for it, ListBuckets leaves it out, writes are refused, and a real bucket of that name goes first. The
// bytes are those of the files. A reader of a framework that knows S3 needs nothing else.
//
// Tensors by coordinates. zeros3CheckpointPath returns what the files of a group declare, and boxes of named tensors as one
// new Safetensors file, out of any layout. That is derived content: a rank of a new topology receives its own part, not the
// files or rows that contain it. The declarations are read once per generation and kept for a few.
//
// Restores. treeRestore makes a host directory that is a generation, out of what the host already has and what it lacks.
// The client reads the generation's map as `transfer` does, node by node from its root, each proved by the digest its parent
// names. So it knows the digest of every chunk of every file, and needs no word of the server about anything else.
//
//   - Directories given as have, the one that is to be replaced (update), and what an interrupted run left may hold
//     chunks. Where they lie follows from a generation's map read the other way round: the file's extents say which bytes
//     of which chunk they are. A woven extent holds a strided part of its sources; the parts in several ranks' files
//     together are whole chunks. That is a guess like any other: a chunk counts as found once the bytes have its digest.
//   - Chunks not found so are looked for by content: the files are cut as a store cuts them, a sample first.
//   - The others are fetched as chunks. If only one of many ranks is missing, its woven extents need all chunks of whole
//     matrices, though the file has a small part of each. Then the server sends the file's range, and the digests
//     of the chunks prove it together with the other ranks. A selection of files that lacks the other parts cannot prove
//     them so; it takes such ranges as an ordinary download does, and counts them (unproven_bytes).
//   - The directory appears at once, by a rename or by an exchange with the one it replaces. Files that were found whole are linked
//     from that one, so an update needs space for what differs. No file that existed before is ever written to. The
//     staging directory of a run that was cut off is found by its name and serves the next run.
// =============================================================================

// ---- S3 names -----------------------------------------------------------------

const treeBucketPrefix = "tree-"

// treeBucket reads "tree-UUID" and "tree-UUID-GENERATION".
func treeBucket(name string) (id string, gen uint64, ok bool) {
	rest, ok := strings.CutPrefix(name, treeBucketPrefix)
	if !ok || len(rest) < 36 || !validSnapshotUUID(rest[:36]) {
		return "", 0, false
	}
	if id, rest = rest[:36], rest[36:]; rest == "" {
		return id, 0, true
	}
	gen, err := strconv.ParseUint(rest[1:], 10, 64)
	return id, gen, err == nil && gen > 0 && rest == fmt.Sprintf("-%d", gen)
}

func treeBucketName(id string, gen uint64) string {
	return fmt.Sprintf("%s%s-%d", treeBucketPrefix, id, gen)
}

// treeETag names a file of a generation. The dash keeps clients from taking it for an MD5.
func treeETag(r *FileTreeRoot, ino uint64) string {
	h := sha256.Sum256(fmt.Appendf(nil, "%x/%d", r.commit, ino))
	return hex.EncodeToString(h[:16]) + "-1"
}

// handleTreeBucket answers a request to a bucket that is a generation; false: it is not one.
func (srv *Server) handleTreeBucket(w http.ResponseWriter, r *http.Request, bucket, key string, q url.Values, rawQuery string) bool {
	id, gen, ok := treeBucket(bucket)
	if !ok || srv.store.HeadBucket(bucket) == nil {
		return false
	}
	res := "/" + bucket
	if key != "" {
		res += "/" + key
	}
	fail := func(code, msg string) {
		if r.Method == http.MethodHead {
			writeS3ErrorStatusOnly(w, code)
		} else {
			writeS3Error(w, code, msg, res)
		}
	}
	rd, err := srv.store.FileTreeOpenReader(id, gen)
	if errors.Is(err, errNoSuchFileTree) {
		return false
	} else if err != nil {
		fail("InternalError", err.Error())
		return true
	}
	defer rd.Close()
	get := r.Method == http.MethodGet || r.Method == http.MethodHead
	switch {
	case !get:
		fail("AccessDenied", "a generation of a file tree is read-only")
	case q.Has("uploads") || q.Has("uploadId"):
		fail("NotImplemented", "a generation of a file tree has no multipart uploads")
	case key == "" && r.Method == http.MethodHead:
		w.WriteHeader(http.StatusOK)
	case key == "" && q.Has("location"):
		srv.writeLocation(w)
	case key == "":
		srv.listTree(w, rd, bucket, rawQuery)
	default:
		srv.getTreeFile(w, r, rd, bucket, key, fail)
	}
	return true
}

func (srv *Server) getTreeFile(w http.ResponseWriter, r *http.Request, rd *FileTreeReader, bucket, key string, fail func(code, msg string)) {
	info, err := rd.Stat(key)
	if err != nil && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, syscall.ENOTDIR) && !errors.Is(err, syscall.EINVAL) && !errors.Is(err, syscall.ENAMETOOLONG) {
		fail("InternalError", err.Error())
		return
	}
	if err != nil || info.Type != 0 || path.Clean(key) != key || key[0] == '/' {
		fail("NoSuchKey", "the generation has no such file")
		return
	}
	cond, err := parseGetCondition(r)
	if err != nil {
		fail("InvalidArgument", err.Error())
		return
	}
	entry := &objectEntry{etag: treeETag(rd.root, info.Ino), size: info.Size, contentType: "application/octet-stream"}
	outcome := evaluateGetCondition(cond, entry.etag)
	if outcome == getConditionPreconditionFailed {
		fail("PreconditionFailed", "At least one of the pre-conditions you specified did not hold")
		return
	}
	head := manifestV1{CreatedAt: info.Mtime}
	if outcome == getConditionNotModified || r.Method == http.MethodHead {
		writeObjectHeaders(w, entry, head)
		if outcome == getConditionNotModified {
			w.WriteHeader(http.StatusNotModified)
		}
		return
	}
	rng, status := byteRange{start: 0, end: info.Size - 1}, http.StatusOK
	if x := r.Header.Get("Range"); x != "" {
		parsed, present, satisfiable := parseRangeSpec(x, info.Size)
		if present && !satisfiable {
			w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", info.Size))
			fail("InvalidRange", "the requested range is not satisfiable")
			return
		}
		if present {
			rng, status = parsed, http.StatusPartialContent
		}
	}
	begun := false
	begin := func() { // once the first bytes are proved
		if begun {
			return
		}
		begun = true
		writeObjectHeaders(w, entry, head)
		if status == http.StatusPartialContent {
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", rng.start, rng.end, info.Size))
		}
		w.Header().Set("Content-Length", strconv.FormatInt(rng.end-rng.start+1, 10))
		w.WriteHeader(status)
	}
	f := &FileTreeFileReader{rd, info}
	const window = ftReadWindow
	first := rng.start / window
	n := 0
	if rng.end >= rng.start {
		n = int(rng.end/window - first + 1)
	}
	gone := false
	err = inOrder(n, min(3, maintWorkers()), func(i int, _ *[]byte) ([]byte, error) {
		lo, hi := max(rng.start, (first+int64(i))*window), min(rng.end+1, (first+int64(i)+1)*window)
		b := pieceBuf(hi - lo)
		if k, err := f.ReadAt(b, lo); k < len(b) {
			return nil, cmpErr(err, io.ErrUnexpectedEOF)
		}
		return b, nil
	}, func(b []byte) error {
		begin()
		_, err := w.Write(b)
		pieceDone(b)
		gone = err != nil
		return err
	})
	switch {
	case err == nil:
		begin()
	case gone:
	case !begun:
		fail("InternalError", err.Error())
	default:
		log.Printf("zeros3: GET /%s/%s aborted mid-stream: %v", bucket, key, err)
	}
}

func (srv *Server) listTree(w http.ResponseWriter, rd *FileTreeReader, bucket, rawQuery string) {
	listType, prefix, delimiter, token, encoding, most, err := parseListObjectsV2Query(rawQuery)
	after := ""
	if err == nil && listType != "2" {
		err = errors.New("only list-type=2 (ListObjectsV2) is supported")
	}
	if err == nil && token != "" {
		if after, err = decodeContinuationToken(token); err != nil {
			err = errors.New("invalid continuation token")
		}
	}
	if err != nil {
		writeS3Error(w, "InvalidArgument", err.Error(), "/"+bucket)
		return
	}
	page, times, err := rd.listKeys(prefix, delimiter, after, most)
	if err != nil {
		writeInternalError(w, err, "/"+bucket)
		return
	}
	writeListPage(w, bucket, prefix, delimiter, token, encoding, most, &page, func(i int) (time.Time, error) { return times[i], nil })
}

var errListed = errors.New("page is full")

// listKeys is ListObjectsV2 over the paths of regular files: in the order of keys, which is not that of directories.
func (r *FileTreeReader) listKeys(prefix, delimiter, after string, most int) (page listObjectsV2Page, times []time.Time, err error) {
	defer r.st.s.beginRead()()
	if most <= 0 {
		return page, nil, nil
	}
	group := ""                       // the last common prefix
	skip := func(under string) bool { // whether no key that starts so is wanted
		return !strings.HasPrefix(under, prefix) && !strings.HasPrefix(prefix, under) || // elsewhere
			under < after && !strings.HasPrefix(after, under) || // before
			group != "" && strings.HasPrefix(under, group)
	}
	if g, ok := listGroup(after, prefix, delimiter); ok {
		group = g
	}
	room := func() bool {
		page.truncated = len(page.contents)+len(page.commonPrefixes) >= most
		return !page.truncated
	}
	type entry struct {
		name string
		typ  uint8
		ino  uint64
	}
	var down func(base string, dir uint64) error
	down = func(base string, dir uint64) error {
		var in []entry
		if err := r.st.entries(dir, "", func(name string, typ uint8, ino uint64) error {
			if typ == ftDir {
				name += "/"
			}
			if typ != ftLink && !skip(base+name) {
				in = append(in, entry{name, typ, ino})
			}
			return nil
		}); err != nil {
			return err
		}
		slices.SortFunc(in, func(a, b entry) int { return strings.Compare(a.name, b.name) })
		for _, e := range in {
			key := base + e.name
			if e.typ == ftDir {
				if !skip(key) {
					if err := down(key, e.ino); err != nil {
						return err
					}
				}
				continue
			}
			if key <= after || !strings.HasPrefix(key, prefix) || group != "" && strings.HasPrefix(key, group) {
				continue
			}
			if !room() {
				return errListed
			}
			if g, ok := listGroup(key, prefix, delimiter); ok {
				group = g
				page.commonPrefixes = append(page.commonPrefixes, g)
				page.lastConsumedKey = g
				continue
			}
			n, err := r.st.inode(e.ino)
			if err != nil {
				return err
			}
			page.contents = append(page.contents, listedObject{key, &objectEntry{etag: treeETag(r.root, e.ino), size: n.size}})
			times = append(times, ftInfo(key, e.ino, &n).Mtime)
			page.lastConsumedKey = key
		}
		return nil
	}
	if err = down("", ftRootIno); err == errListed {
		err = nil
	}
	return page, times, err
}

// ---- tensors ------------------------------------------------------------------

// zeros3CheckpointPath: GET describes a generation (tree, generation; tensors=1 lists them), POST with a
// CheckpointRequest returns the boxes it names as a Safetensors file.
const (
	zeros3CheckpointPath = "/_zeros3/v1/checkpoint"
	ckMaxRequest         = 16 << 20
	ckLayoutsKept        = 4
	ckLayoutsMaxParts    = 1 << 18 // of one that is kept
)

// CheckpointRequest selects tensors: boxes, or else all whose DIR/NAME matches Match and whose format is Format, if set.
type CheckpointRequest struct {
	Tensors []CheckpointBox `json:"tensors,omitempty"`
	Match   string          `json:"match,omitempty"`
	Format  string          `json:"format,omitempty"`
}

// CheckpointDescription is the answer to a GET.
type CheckpointDescription struct {
	Tree       string             `json:"tree"`
	Generation uint64             `json:"generation"`
	Commitment string             `json:"commitment"`
	Status     CheckpointStatus   `json:"status"`
	Tensors    []CheckpointTensor `json:"tensors,omitempty"`
}

func (c *CheckpointReader) describe(tensors bool) CheckpointDescription {
	d := CheckpointDescription{Tree: c.r.root.Tree, Generation: c.r.root.Gen, Commitment: hex.EncodeToString(c.r.root.commit[:]), Status: c.Status()}
	if tensors {
		d.Tensors = c.Tensors()
	}
	return d
}

// ckLayouts keeps what the files of a few generations declare: jobs ask for one generation many times.
type ckLayouts struct {
	mu   sync.Mutex
	kept []*ckLayoutKept // least recently used first
}

type ckLayoutKept struct {
	commit [32]byte
	once   sync.Once
	l      *ckLayout
	groups map[ckKey]map[string][]*ckPart
	err    error
}

// layout returns the declarations of r's generation. Those who ask at the same time read them once.
func (k *ckLayouts) layout(r *FileTreeReader) (*ckLayout, map[ckKey]map[string][]*ckPart, error) {
	k.mu.Lock()
	i := slices.IndexFunc(k.kept, func(x *ckLayoutKept) bool { return x.commit == r.root.commit })
	x := &ckLayoutKept{commit: r.root.commit}
	if i >= 0 {
		x = k.kept[i]
		k.kept = slices.Delete(k.kept, i, i+1)
	} else if len(k.kept) >= ckLayoutsKept {
		k.kept = slices.Delete(k.kept, 0, 1)
	}
	k.kept = append(k.kept, x)
	k.mu.Unlock()
	x.once.Do(func() {
		var files *ckFiles
		if files, _, x.err = ckTreeFiles(r); x.err == nil {
			if x.l, x.err = ckScan(files); x.err == nil {
				x.groups = ckGroups(x.l.parts)
			}
		}
	})
	if x.err != nil || len(x.l.parts) > ckLayoutsMaxParts {
		k.mu.Lock()
		k.kept = slices.DeleteFunc(k.kept, func(y *ckLayoutKept) bool { return x == y })
		k.mu.Unlock()
	}
	return x.l, x.groups, x.err
}

// handleCheckpoint serves zeros3CheckpointPath.
func (srv *Server) handleCheckpoint(w http.ResponseWriter, r *http.Request, rawQuery string, check payloadCheck) {
	s := srv.store
	body, ok := readBufferedBodyLimit(w, r, zeros3CheckpointPath, check, ckMaxRequest)
	if !ok {
		return
	}
	q := parseVolQuery(rawQuery, "tree", "generation", "tensors")
	gen, list := uint64(q.num("generation", false)), q.flag("tensors")
	err := q.err
	var req CheckpointRequest
	switch {
	case r.Method == http.MethodPost && err == nil:
		err = volJSON(body, &req)
	case r.Method != http.MethodGet && err == nil:
		writeSyncError(w, http.StatusNotFound, "UnknownOperation", "unknown checkpoint operation or method")
		return
	}
	var match func(*CheckpointTensor) bool
	if err == nil {
		if match, err = ckMatch(req.Match, req.Format); err != nil {
			err = fmt.Errorf("%w: match: %v", errVolumeArgument, err)
		}
	}
	if err != nil {
		writeVolumeError(w, err)
		return
	}
	rd, err := s.FileTreeOpenReader(q.q.Get("tree"), gen)
	if err != nil {
		writeVolumeError(w, err)
		return
	}
	defer rd.Close()
	c := &CheckpointReader{r: rd}
	if c.l, c.groups, err = s.ckLayouts.layout(rd); err != nil {
		writeVolumeError(w, err)
		return
	}
	if r.Method == http.MethodGet {
		writeSyncJSON(w, http.StatusOK, c.describe(list))
		return
	}
	var boxes []ckBox
	if len(req.Tensors) > 0 {
		boxes, err = c.Boxes(req.Tensors)
	} else {
		boxes, err = c.Match(match)
	}
	begun := false
	if err == nil {
		err = c.WriteSafetensors(w, boxes, func(size int64) {
			begun = true
			h := w.Header()
			h.Set("Content-Type", "application/octet-stream")
			h.Set("Content-Length", strconv.FormatInt(size, 10))
			h.Set("X-Zeros3-Generation", strconv.FormatUint(rd.root.Gen, 10))
		})
	}
	switch {
	case err == nil:
	case begun: // the length that was promised tells the client
		if r.Context().Err() == nil {
			log.Printf("zeros3: tensors of %s aborted mid-stream: %v", volKeyOf(rd.root.Tree, rd.root.Gen), err)
		}
	default:
		writeSyncError(w, http.StatusBadRequest, "InvalidArgument", err.Error())
	}
}

func ckMatch(match, format string) (func(*CheckpointTensor) bool, error) {
	re, err := regexp.Compile(match)
	return func(t *CheckpointTensor) bool {
		return re.MatchString(path.Join(t.Dir, t.Name)) && (format == "" || t.Format == format)
	}, err
}

func ckQuery(id string, gen uint64) string {
	return zeros3CheckpointPath + "?" + url.Values{"tree": {id}, "generation": {fmt.Sprint(gen)}}.Encode()
}

// describeCheckpoint asks a server what a generation's files declare.
func describeCheckpoint(cfg syncClientConfig, id string, gen uint64, tensors bool) (d CheckpointDescription, err error) {
	p := ckQuery(id, gen)
	if tensors {
		p += "&tensors=1"
	}
	resp, err := cfg.signAndDoStream(context.Background(), http.MethodGet, p, nil, nil)
	if err != nil {
		return d, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
		return d, nativeError(resp, b)
	}
	return d, json.NewDecoder(resp.Body).Decode(&d)
}

// fetchCheckpoint writes the boxes that a server returns for req to w.
func fetchCheckpoint(cfg syncClientConfig, id string, gen uint64, req *CheckpointRequest, w io.Writer) error {
	body, err := json.Marshal(req)
	if err != nil {
		return err
	}
	resp, err := cfg.signAndDoStream(context.Background(), http.MethodPost, ckQuery(id, gen), body, map[string]string{"Content-Type": "application/json"})
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
		return nativeError(resp, b)
	}
	if n, err := io.Copy(w, resp.Body); err != nil {
		return err
	} else if n != resp.ContentLength {
		return io.ErrUnexpectedEOF
	}
	return nil
}

// ---- where a restore reads ------------------------------------------------------

// treeSource gives generations and their content to a restore.
type treeSource interface {
	load(id string, gen uint64, hold bool) (*FileTreeReader, error)                        // its map; held until close
	fetch(ctx context.Context, want []chunkSum, emit func(i int, data []byte) error) error // proved chunks, on several goroutines
	render(ctx context.Context, r *FileTreeRoot, path string, off int64, p []byte) error   // a file's range as the source reads it
	counts() (wire, index int64)
	close()
}

// treeStore reads an open store.
type treeStore struct {
	s     *Store
	open  []*FileTreeReader
	bytes atomic.Int64
}

func (t *treeStore) load(id string, gen uint64, _ bool) (*FileTreeReader, error) {
	r, err := t.s.FileTreeOpenReader(id, gen)
	if err == nil {
		t.open = append(t.open, r)
	}
	return r, err
}

func (t *treeStore) fetch(ctx context.Context, want []chunkSum, emit func(i int, data []byte) error) error {
	var mu sync.Mutex
	var first error
	parallelForState(len(want), maintWorkers(), 16, func() *packHandles { return &packHandles{fds: &t.s.fds} }, (*packHandles).close, func(h *packHandles, i int) {
		mu.Lock()
		stop := first != nil
		mu.Unlock()
		if stop {
			return
		}
		end := t.s.beginRead()
		data, _, err := t.s.casReadOrVirtualH(want[i].sum, h)
		if err == nil && int64(len(data)) != want[i].n {
			err = fmt.Errorf("chunk %x has another length", want[i].sum)
		}
		if err == nil {
			t.bytes.Add(want[i].n)
			err = emit(i, data)
		}
		end()
		if err != nil {
			mu.Lock()
			first = cmp.Or(first, err)
			mu.Unlock()
		}
	})
	return cmp.Or(first, ctx.Err())
}

func (t *treeStore) render(_ context.Context, r *FileTreeRoot, path string, off int64, p []byte) error {
	for _, rd := range t.open {
		if rd.root.commit == r.commit {
			f, err := rd.Open(path)
			if err == nil {
				_, err = io.ReadFull(io.NewSectionReader(f, off, int64(len(p))), p)
			}
			return err
		}
	}
	return errNoSuchFileTree
}

func (t *treeStore) counts() (int64, int64) { return 0, 0 }

func (t *treeStore) close() {
	for _, r := range t.open {
		r.Close()
	}
}

// treePeer reads a running server: roots over zeros3RootPath, nodes and chunks over the bulk transport, ranges under S3 names.
type treePeer struct {
	cfg         syncClientConfig
	workers     int
	mbit        int
	wire, index atomic.Int64
	release     []func()
	stub        Store
}

func (t *treePeer) load(id string, gen uint64, hold bool) (*FileTreeReader, error) {
	q := url.Values{"tree": {id}, "generation": {fmt.Sprint(gen)}}
	if hold {
		q.Set("hold", newUUIDv7())
	}
	raw, err := rootCall(t.cfg, http.MethodGet, q, nil, nil)
	if err != nil {
		return nil, err
	}
	root, err := parseFileTreeRoot(raw)
	if err == nil && (root.Tree != id || gen != 0 && root.Gen != gen) {
		err = errors.New("the server sent another generation")
	}
	if err != nil {
		return nil, err
	}
	if q.Set("generation", fmt.Sprint(root.Gen)); hold {
		t.release = append(t.release, keepRootHold(t.cfg, q))
	}
	nodes := map[volRef]*ftNode{}
	for refs := root.refs(); len(refs) > 0; {
		var want []chunkSum
		var todo []volRef
		for _, ref := range refs {
			if _, ok := nodes[ref]; !ok {
				nodes[ref] = nil
				todo = append(todo, ref)
				want = append(want, chunkSum{ref.sum, int64(ref.n)})
				t.index.Add(int64(ref.n))
			}
		}
		got := make([]*ftNode, len(todo))
		if err := t.fetch(context.Background(), want, func(i int, data []byte) (err error) {
			got[i], err = parseFTNode(bytes.Clone(data), todo[i].level)
			return err
		}); err != nil {
			return nil, fmt.Errorf("reading the generation's map: %w", err)
		}
		refs = nil
		for i, n := range got {
			nodes[todo[i]] = n
			refs = append(refs, n.kids...)
		}
	}
	var rows []ftRow
	var down func(ref volRef)
	down = func(ref volRef) {
		if n := nodes[ref]; n.vals != nil {
			rows = append(rows, n.rows()...)
		} else {
			for _, k := range n.kids {
				down(k)
			}
		}
	}
	if root.tree.n > 0 {
		down(root.tree)
	}
	for _, run := range root.runs {
		rows = ftMergeRows(rows, nodes[run].rows())
	}
	if !slices.IsSortedFunc(rows, func(a, b ftRow) int { return strings.Compare(a.key, b.key) }) {
		return nil, fmt.Errorf("%w: key order", errFileTreeNode)
	}
	m := &ftRows{n: len(rows), bytes: ftRowsBytes(rows), blocks: slices.Collect(slices.Chunk(rows, ftRowBlock))}
	return &FileTreeReader{root: root, st: ftState{s: &t.stub, view: ftView{s: &t.stub, delta: m}}}, nil
}

var treeFetchBytes = int64(4 << 20) // of chunks in one request; a variable for tests

func (t *treePeer) fetch(ctx context.Context, want []chunkSum, emit func(i int, data []byte) error) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	size := treeFetchBytes
	if t.mbit > 0 { // so that a slow link has all its requests moving
		size = min(size, 1<<20)
	}
	var cuts []int
	n := int64(0)
	for i := range want {
		if i == 0 || n+want[i].n > size || i-cuts[len(cuts)-1] >= maxNativeStreamRecords {
			cuts, n = append(cuts, i), 0
		}
		n += want[i].n
	}
	var once sync.Once
	var first error
	parallelFor(len(cuts), t.workers, 1, func(k int) {
		at, end := cuts[k], len(want)
		if k+1 < len(cuts) {
			end = cuts[k+1]
		}
		descs := make([]syncChunkDescriptor, 0, end-at)
		for _, c := range want[at:end] {
			descs = append(descs, syncChunkDescriptor{hex.EncodeToString(c.sum[:]), c.n})
		}
		for attempt := 1; ctx.Err() == nil; attempt++ {
			from := at
			wire, err := fetchWireChunks(ctx, t.cfg, descs[len(descs)-(end-at):], t.mbit, func(i int, data []byte) error {
				at = from + i + 1
				return emit(from+i, data)
			})
			t.wire.Add(wire)
			if err == nil || at == end {
				return
			}
			if !peerCutShort(err) || attempt >= peerAttempts || !peerBackoff(ctx, attempt) {
				once.Do(func() { first = err; cancel() })
				return
			}
		}
	})
	return cmp.Or(first, ctx.Err())
}

func (t *treePeer) render(ctx context.Context, r *FileTreeRoot, path string, off int64, p []byte) error {
	for attempt := 1; ; attempt++ {
		err := func() error {
			resp, err := t.cfg.signAndDoStream(ctx, http.MethodGet, syncObjectPath(treeBucketName(r.Tree, r.Gen), path), nil,
				map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", off, off+int64(len(p))-1)})
			if err != nil {
				return err
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusPartialContent || resp.ContentLength >= 0 && resp.ContentLength != int64(len(p)) {
				return bulkStatusError("range of "+path, resp)
			}
			n, err := io.ReadFull(resp.Body, p)
			t.wire.Add(int64(n))
			return err
		}()
		if err == nil || !peerCutShort(err) || attempt >= peerAttempts || !peerBackoff(ctx, attempt) {
			return err
		}
	}
}

func (t *treePeer) counts() (int64, int64) { return t.wire.Load(), t.index.Load() }

func (t *treePeer) close() {
	for _, f := range t.release {
		f()
	}
}

// ---- restores -------------------------------------------------------------------

// TreeHave is a host directory that may hold content of the generation. Tree and Gen, if set, name the generation it was
// restored from or saved as.
type TreeHave struct {
	Dir  string
	Tree string
	Gen  uint64
}

type treeRestoreConfig struct {
	Source treeSource
	Tree   string
	Gen    uint64 // 0: the head
	Out    string
	Have   []TreeHave
	Update bool // Out may exist: it becomes the generation and serves as a TreeHave
	Delete bool // with Update: what the generation lacks may go
	Files  func(path string) bool
	Owners bool
	Check  func(stage string) error // of the complete files, before they are published
}

// TreeRestoreResult says where the content of a restored directory came from.
type TreeRestoreResult struct {
	Tree       string `json:"tree"`
	Generation uint64 `json:"generation"`
	Commitment string `json:"commitment"`
	FileTreeExportResult
	Unchanged      int64 `json:"files_unchanged"`          // found whole on the host
	UnchangedBytes int64 `json:"bytes_unchanged"`          //
	Local          int64 `json:"bytes_from_host"`          // of other files, proved and copied
	Fetched        int64 `json:"bytes_fetched"`            // as chunks, proved
	Ranges         int64 `json:"bytes_as_ranges"`          // as ranges of files
	Unproven       int64 `json:"unproven_bytes,omitempty"` // of those, not covered by any digest
	Wire           int64 `json:"wire_bytes"`
	Index          int64 `json:"index_bytes"`
	Resumed        bool  `json:"resumed,omitempty"`
	Millis         struct {
		Index int64 `json:"index"`
		Host  int64 `json:"host"` // looking for content there
		Fetch int64 `json:"fetch"`
		Write int64 `json:"write"`
	} `json:"milliseconds"`
}

// rsDir is a directory whose files may hold chunks, and the generation that says where.
type rsDir struct {
	dir    string
	link   bool // files may be linked from it
	files  map[string]fs.FileInfo
	credit []int64 // of the wanted generation: bytes proved per file; far below zero once some are wrong
}

// rsPlace is a range of a host file that may hold bytes of a chunk: extent e, or its source src if it is woven.
type rsPlace struct {
	path string // of the host
	e    *ftExt
	src  int
	file int // the wanted file at that path, if the directory is one of those: its bytes count for it; else -1
	dir  int
}

// rsUse is a place in a wanted file that takes bytes of a chunk.
type rsUse struct{ file, ext, src int32 }

type rsChunk struct {
	chunkSum
	uses   []rsUse
	places [][]rsPlace // by group: those of one directory and generation fit together
	from   []rsPlace   // these have it
	trust  bool        // its parts came as ranges nothing can prove
	ranged bool        // from has ranges, which it proved
}

type treeRestore struct {
	cfg    *treeRestoreConfig
	ctx    context.Context
	r      *FileTreeReader
	l      *ftLayout
	stage  string
	ext    [][]ftExt // of the files of l
	chunks map[[32]byte]*rsChunk
	order  []*rsChunk // by first use
	dirs   []*rsDir
	groups int
	out    []*rsOut
	ranged map[rsUse]bool // woven extents (src 0) that came as ranges
	res    TreeRestoreResult

	written atomic.Int64
}

func (p *rsPlace) woven() bool { return p.e.flags == ftWoven }

// whole reports whether the place has all of a chunk.
func (p *rsPlace) whole() bool { return !p.woven() && p.e.off == 0 && p.e.n == p.e.clen }

// read passes the bytes of the chunk that the place has to fn, which may stop it, with their place in the chunk.
func (p *rsPlace) read(f io.ReaderAt, fn func(at int64, b []byte) bool) error {
	e := p.e
	if !p.woven() {
		b := make([]byte, e.n)
		if n, err := f.ReadAt(b, e.start()); n < len(b) {
			return cmpErr(err, io.ErrUnexpectedEOF)
		}
		fn(e.off, b)
		return nil
	}
	w := e.weave
	x := &w.src[p.src]
	stride := x.n
	for _, l := range w.lanes {
		stride = min(stride, l.stride)
	}
	span := min((x.n/stride+2)*w.period, 256<<10) // of the file, that the source reaches
	var b []byte
	at, bad, stop := int64(0), error(nil), false // b is the pattern from at on
	w.runs(e.off, e.off+e.n, w.ends[p.src]-x.n, x.n, func(to, from, k int64) {
		if bad != nil || stop {
			return
		}
		if to < at || to+k > at+int64(len(b)) {
			n := min(e.n-to, max(k, span))
			b, at = slices.Grow(b[:0], int(n))[:n], to
			if got, err := f.ReadAt(b, e.start()+to); got < len(b) {
				bad = cmpErr(err, io.ErrUnexpectedEOF)
				return
			}
		}
		stop = !fn(x.off+from, b[to-at:to-at+k])
	})
	return bad
}

// rsJoin puts a chunk together.
type rsJoin struct {
	b    []byte
	mask []byte // 1: that byte of b is known
	n    int64
}

func (j *rsJoin) reset(n int64) {
	j.b, j.mask, j.n = slices.Grow(j.b[:0], int(n))[:n], slices.Grow(j.mask[:0], int(n))[:n], 0
	clear(j.mask)
}

// put adds bytes; false: others were there.
func (j *rsJoin) put(at int64, b []byte) bool {
	for len(b) > 0 {
		m := j.mask[at : at+int64(len(b))]
		k := len(b)
		if i := bytes.IndexByte(m, 1-m[0]); i >= 0 {
			k = i
		}
		if m[0] == 0 {
			copy(j.b[at:], b[:k])
			for i := range m[:k] {
				m[i] = 1
			}
			j.n += int64(k)
		} else if !bytes.Equal(j.b[at:at+int64(k)], b[:k]) {
			return false
		}
		b, at = b[k:], at+int64(k)
	}
	return true
}

// join reads the places and reports whether they make up the chunk.
func (c *rsChunk) join(j *rsJoin, places []rsPlace) bool {
	j.reset(c.n)
	for i := range places {
		p := &places[i]
		f, err := os.Open(p.path)
		if err != nil {
			return false
		}
		ok := true
		err = p.read(f, func(at int64, b []byte) bool { ok = j.put(at, b); return ok })
		f.Close()
		if err != nil || !ok {
			return false
		}
	}
	return j.n == c.n && sha256.Sum256(j.b) == c.sum
}

// find looks for the chunk in its places and credits the wanted files' own with the bytes that proved right.
func (t *treeRestore) find(c *rsChunk, j *rsJoin) {
	var parts []rsPlace
search:
	for _, g := range c.places {
		parts = parts[:0]
		for i := range g {
			if !g[i].whole() {
				parts = append(parts, g[i])
			} else if c.join(j, g[i:i+1]) {
				c.from = g[i : i+1]
				break search
			} else if g[i].file >= 0 {
				atomic.AddInt64(&t.dirs[g[i].dir].credit[g[i].file], rsWrong)
			}
		}
		if len(parts) > 0 && c.join(j, parts) {
			c.from = slices.Clone(parts)
			break
		}
	}
	if c.from == nil {
		return
	}
	t.creditAll(c, j.b)
}

const rsWrong = -1 << 60

// creditAll compares what the wanted files' own places have of a chunk with its bytes, which are proved.
func (t *treeRestore) creditAll(c *rsChunk, data []byte) {
	for _, g := range c.places {
		for i := range g {
			p := &g[i]
			if p.file < 0 || atomic.LoadInt64(&t.dirs[p.dir].credit[p.file]) < 0 {
				continue
			}
			n, ok := int64(0), true
			if len(c.from) == 1 && c.from[0].path == p.path && c.from[0].e == p.e {
				n = p.e.n
			} else if f, err := os.Open(p.path); err != nil {
				continue
			} else {
				err = p.read(f, func(at int64, b []byte) bool {
					ok = bytes.Equal(b, data[at:at+int64(len(b))])
					n += int64(len(b))
					return ok
				})
				ok = ok && err == nil
				f.Close()
			}
			if !ok {
				n = rsWrong
			}
			atomic.AddInt64(&t.dirs[p.dir].credit[p.file], n)
		}
	}
}

func (t *treeRestore) findAll(cs []*rsChunk) {
	parallelForState(len(cs), maintWorkers(), 1, func() *rsJoin { return &rsJoin{} }, func(*rsJoin) {}, func(j *rsJoin, i int) {
		if t.ctx.Err() == nil {
			t.find(cs[i], j)
		}
	})
}

func (t *treeRestore) lost() (out []*rsChunk) {
	for _, c := range t.order {
		if c.from == nil && !c.trust {
			out = append(out, c)
		}
	}
	return out
}

// place adds the parts of wanted chunks that an extent at path has.
func (t *treeRestore) place(group int, p rsPlace) {
	add := func(sum [32]byte, src int) {
		if c := t.chunks[sum]; c != nil {
			for len(c.places) <= group {
				c.places = append(c.places, nil)
			}
			p.src = src
			c.places[group] = append(c.places[group], p)
		}
	}
	if p.woven() {
		for i := range p.e.weave.src {
			add(p.e.weave.src[i].sum, i)
		}
	} else if p.e.flags != ftInline {
		add(p.e.sum, -1)
	}
}

// addDir makes the files of a directory places, as the generations say that it may be: the wanted one, and one it is named for.
func (t *treeRestore) addDir(h TreeHave, link bool) error {
	d := &rsDir{dir: h.Dir, link: link, files: map[string]fs.FileInfo{}, credit: make([]int64, len(t.l.files))}
	k := len(t.dirs)
	if err := filepath.WalkDir(h.Dir, func(p string, e fs.DirEntry, err error) error {
		if err != nil || !e.Type().IsRegular() {
			return err
		}
		i, err := e.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(h.Dir, p)
		d.files[rel] = i
		return err
	}); err != nil {
		return err
	}
	t.dirs = append(t.dirs, d)
	for f := range t.l.files {
		if i := d.files[t.l.files[f].Path]; i != nil {
			for x := range t.ext[f] {
				if e := &t.ext[f][x]; e.end <= i.Size() {
					t.place(t.groups, rsPlace{filepath.Join(h.Dir, t.l.files[f].Path), e, -1, f, k})
				}
			}
		}
	}
	t.groups++
	hint := h.Tree == ""
	if hint {
		b := make([]byte, 128)
		n, _ := syscall.Getxattr(h.Dir, rsOrigin, b)
		if h.Tree, h.Gen, _ = ckGeneration(string(b[:max(n, 0)])); !validSnapshotUUID(h.Tree) || h.Gen == 0 {
			return nil
		}
	}
	if h.Tree == t.r.root.Tree && h.Gen == t.r.root.Gen {
		return nil
	}
	r, err := t.cfg.Source.load(h.Tree, h.Gen, true)
	if hint && err != nil {
		return nil
	}
	if err != nil {
		return fmt.Errorf("%s: %w", volKeyOf(h.Tree, h.Gen), err)
	}
	err = r.Walk("", func(i FileTreeInfo) error {
		have := d.files[i.Path]
		if have == nil || i.Type != 0 {
			return nil
		}
		ext, err := r.st.view.extents(i.Ino, 0, i.Size)
		for x := range ext {
			if ext[x].end <= have.Size() {
				t.place(t.groups, rsPlace{filepath.Join(h.Dir, i.Path), &ext[x], -1, -1, k})
			}
		}
		return err
	})
	t.groups++
	return err
}

// rsOrigin is an attribute of a restored directory: the generation it is. It is a hint for the next restore, which proves
// what it finds; without it only equal files and equal chunks are found.
const rsOrigin = "user.zeros3.generation"

// Bounds of the search by content.
const (
	rsScanPart   = 8 << 20
	rsScanSample = 8 // one part of so many is looked at first
)

// scan looks for the chunks still lost in all files, cut as a store cuts them. A file whose sample has none is left.
func (t *treeRestore) scan(lost []*rsChunk) {
	if len(lost) == 0 {
		return
	}
	want := make(map[[32]byte]*rsChunk, len(lost))
	for _, c := range lost {
		want[c.sum] = c
	}
	type part struct {
		path string
		at   int64
		size int64
		hits *atomic.Int64
	}
	var first, rest []part
	for k, d := range t.dirs {
		known := map[string]bool{}
		for f := range t.l.files {
			known[t.l.files[f].Path] = t.same(f, k)
		}
		for name, i := range d.files {
			if known[name] {
				continue
			}
			hits := new(atomic.Int64)
			for n, at := 0, int64(0); at < i.Size(); n, at = n+1, at+rsScanPart {
				if p := (part{filepath.Join(d.dir, name), at, i.Size(), hits}); n%rsScanSample == 0 {
					first = append(first, p)
				} else {
					rest = append(rest, p)
				}
			}
		}
	}
	var mu sync.Mutex
	look := func(ps []part) {
		parallelForState(len(ps), maintWorkers(), 1, func() []byte { return make([]byte, rsScanPart+cdcMaxChunkSize) }, func([]byte) {}, func(buf []byte, i int) {
			p := ps[i]
			f, err := os.Open(p.path)
			if err != nil || t.ctx.Err() != nil {
				return
			}
			defer f.Close()
			n, _ := f.ReadAt(buf[:min(int64(len(buf)), p.size-p.at)], p.at)
			for b, at := buf[:n], p.at; len(b) > 0 && at < p.at+rsScanPart; {
				x := b[:min(len(b), cdcMaxChunkSize)]
				if k, _, _ := cdcCut(x, 0, 0); k > 0 {
					x = x[:k]
				}
				if sum := sha256.Sum256(x); want[sum] != nil {
					p.hits.Add(1)
					m := int64(len(x))
					mu.Lock()
					if c := want[sum]; c.from == nil {
						c.from = []rsPlace{{p.path, &ftExt{end: at + m, n: m, flags: ftChunk, sum: sum, clen: m}, -1, -1, -1}}
					}
					mu.Unlock()
				}
				b, at = b[len(x):], at+int64(len(x))
			}
		})
	}
	look(first)
	look(slices.DeleteFunc(rest, func(p part) bool { return p.hits.Load() == 0 }))
}

// same reports whether file f was found whole in directory k: every extent proved, holes empty, and as long as it should be.
func (t *treeRestore) same(f, k int) bool {
	i, d := &t.l.files[f], t.dirs[k]
	have := d.files[i.Path]
	if have == nil || have.Size() != i.Size {
		return false
	}
	n, gaps := int64(0), int64(0)
	at := int64(0)
	for x := range t.ext[f] {
		e := &t.ext[f][x]
		if gaps += e.start() - at; e.flags != ftInline {
			n += e.n
		}
		at = e.end
	}
	if gaps += i.Size - at; d.credit[f] != n {
		return false
	}
	if gaps == 0 && n == i.Size {
		return true
	}
	h, err := os.Open(filepath.Join(d.dir, i.Path))
	if err != nil {
		return false
	}
	defer h.Close()
	buf := make([]byte, min(256<<10, i.Size))
	zero := func(at, end int64) bool {
		for ; at < end; at += int64(len(buf)) {
			b := buf[:min(int64(len(buf)), end-at)]
			if k, _ := h.ReadAt(b, at); k < len(b) || !volIsZero(b) {
				return false
			}
		}
		return true
	}
	at = 0
	for x := range t.ext[f] {
		e := &t.ext[f][x]
		if !zero(at, e.start()) {
			return false
		}
		if at = e.end; e.flags == ftInline {
			b := make([]byte, e.n)
			if k, _ := h.ReadAt(b, e.start()); k < len(b) || !bytes.Equal(b, e.data) {
				return false
			}
		}
	}
	return zero(at, i.Size)
}

// ranges asks for woven extents as ranges of their files where that is much less than the chunks they need. All of a group are
// extents that share chunks. lost chunks that the ranges and the host's files make up are proved; if they cannot be made
// up at all, because the other ranks are neither here nor wanted, the ranges are taken as they come.
func (t *treeRestore) ranges(lost []*rsChunk) error {
	is := map[*rsChunk]bool{}
	for _, c := range lost {
		is[c] = true
	}
	type ext struct {
		use rsUse
		cs  []*rsChunk // the lost ones it needs
	}
	var exts []ext
	parent := map[*rsChunk]*rsChunk{}
	root := func(c *rsChunk) *rsChunk {
		for parent[c] != nil && parent[c] != c {
			c = parent[c]
		}
		return c
	}
	for f := range t.ext {
	next:
		for x := range t.ext[f] {
			e := &t.ext[f][x]
			if e.flags != ftWoven {
				continue
			}
			for _, d := range t.dirs {
				if i := d.files[t.l.files[f].Path]; i != nil && i.Size() >= e.end {
					continue next // its bytes, right or wrong, are here
				}
			}
			v := ext{use: rsUse{int32(f), int32(x), 0}}
			for i := range e.weave.src {
				if c := t.chunks[e.weave.src[i].sum]; is[c] && !slices.Contains(v.cs, c) {
					v.cs = append(v.cs, c)
					if a, b := root(v.cs[0]), root(c); a != b {
						parent[b] = a
					}
				}
			}
			if len(v.cs) > 0 {
				exts = append(exts, v)
			}
		}
	}
	type group struct {
		exts                 []ext
		cs                   map[*rsChunk]bool
		ranges, chunks, rest int64 // bytes: of the ranges, of the chunks, of chunks the ranges leave open
	}
	groups := map[*rsChunk]*group{}
	var order []*group
	for _, v := range exts {
		g := groups[root(v.cs[0])]
		if g == nil {
			g = &group{cs: map[*rsChunk]bool{}}
			groups[root(v.cs[0])] = g
			order = append(order, g)
		}
		g.exts = append(g.exts, v)
		g.ranges += t.ext[v.use.file][v.use.ext].n
		for _, c := range v.cs {
			g.cs[c] = true
		}
	}
	var todo []rsUse
	var again []*rsChunk
	j := &rsJoin{}
	for _, g := range order {
		var open []*rsChunk
		for c := range g.cs {
			g.chunks += c.n
		}
		if g.ranges*10 >= g.chunks*7 {
			continue
		}
		for c := range g.cs {
			if !t.covered(c, j) {
				g.rest += c.n
				open = append(open, c)
			}
		}
		switch {
		case (g.ranges+g.rest)*10 < g.chunks*7:
		case g.ranges*2 < g.chunks:
			for _, c := range open {
				// The chunk is not fetched if ranges have every byte of it that is wanted.
				c.trust = !slices.ContainsFunc(c.uses, func(u rsUse) bool {
					return !slices.ContainsFunc(g.exts, func(v ext) bool { return v.use.file == u.file && v.use.ext == u.ext })
				})
			}
		default:
			continue
		}
		for _, v := range g.exts {
			todo = append(todo, v.use)
		}
		for c := range g.cs {
			if !c.trust {
				again = append(again, c)
			}
		}
	}
	if len(todo) == 0 {
		return nil
	}
	errs := make([]error, len(todo))
	parallelFor(len(todo), defaultTransferWorkers, 1, func(i int) {
		u := todo[i]
		e := &t.ext[u.file][u.ext]
		p, err := t.out[u.file].weave(e)
		if err == nil {
			err = t.cfg.Source.render(t.ctx, t.r.root, t.l.files[u.file].Path, e.start(), p)
		}
		errs[i] = err
	})
	if err := errors.Join(errs...); err != nil {
		if t.ctx.Err() != nil {
			return err
		}
		for _, c := range lost { // a server that has no such names: the chunks do it
			c.trust = false
		}
		return nil
	}
	for _, u := range todo {
		e := &t.ext[u.file][u.ext]
		t.ranged[u] = true
		t.res.Ranges += e.n
		t.written.Add(e.n)
		for i := range e.weave.src {
			c := t.chunks[e.weave.src[i].sum]
			if c.trust {
				x := &e.weave.src[i]
				e.weave.runs(e.off, e.off+e.n, e.weave.ends[i]-x.n, x.n, func(_, _, k int64) { t.res.Unproven += k })
				continue
			}
			for len(c.places) == 0 {
				c.places = append(c.places, nil)
			}
			for g := range c.places {
				c.places[g] = append(c.places[g], rsPlace{t.out[u.file].path, e, i, -1, -1})
			}
		}
	}
	t.findAll(again)
	for _, c := range again {
		c.ranged = c.from != nil
	}
	return nil
}

// covered reports whether the wanted files and those of the host have all bytes of the chunk among them, by their maps.
func (t *treeRestore) covered(c *rsChunk, j *rsJoin) bool {
	j.reset(c.n)
	mark := func(e *ftExt, src int) {
		if src < 0 {
			for i := e.off; i < e.off+e.n; i++ {
				j.mask[i] = 1
			}
			return
		}
		w := e.weave
		x := &w.src[src]
		w.runs(e.off, e.off+e.n, w.ends[src]-x.n, x.n, func(_, from, k int64) {
			for i := x.off + from; i < x.off+from+k; i++ {
				j.mask[i] = 1
			}
		})
	}
	for _, u := range c.uses {
		mark(&t.ext[u.file][u.ext], int(u.src))
	}
	for _, g := range c.places {
		for i := range g {
			mark(g[i].e, g[i].src)
		}
	}
	return bytes.IndexByte(j.mask, 0) < 0
}

// rsOut is a file being written. One with woven extents is mapped: its chunks arrive in any order, each with many short runs.
type rsOut struct {
	path string
	size int64
	ext  []ftExt
	once sync.Once
	err  error
	mem  []byte
	heap bool // mem is no mapping: the file system has none
}

var rsMap = func(f *os.File, n int64) ([]byte, error) { // a variable for tests
	return syscall.Mmap(int(f.Fd()), 0, int(n), syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
}

// open creates the file with its inline content.
func (o *rsOut) open() error {
	o.once.Do(func() {
		f, err := os.OpenFile(o.path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o600)
		if err != nil {
			o.err = err
			return
		}
		defer func() { o.err = errors.Join(o.err, f.Close()) }()
		if o.err = f.Truncate(o.size); o.err != nil {
			return
		}
		woven := false
		for i := range o.ext {
			e := &o.ext[i]
			if e.flags == ftInline {
				_, o.err = f.WriteAt(e.data, e.start())
			} else if e.flags == ftWoven {
				// Space first: a mapping has no way to say that there is none.
				woven = true
				if o.err = syscall.Fallocate(int(f.Fd()), 0, e.start(), e.n); errors.Is(o.err, syscall.EOPNOTSUPP) {
					_, o.err = io.Copy(io.NewOffsetWriter(f, e.start()), io.LimitReader(zeroReader{}, e.n))
				}
			}
			if o.err != nil {
				return
			}
		}
		if woven && o.size <= math.MaxInt {
			if o.mem, err = rsMap(f, o.size); err != nil {
				o.mem, o.heap = make([]byte, o.size), true
			}
		}
	})
	return o.err
}

// weave returns where the bytes of a woven extent go.
func (o *rsOut) weave(e *ftExt) ([]byte, error) {
	if err := o.open(); err != nil {
		return nil, err
	}
	return o.mem[e.start():e.end], nil
}

// put writes what extent e takes from a chunk, its source src.
func (o *rsOut) put(e *ftExt, src int, data []byte) (int64, error) {
	if err := o.open(); err != nil {
		return 0, err
	}
	if src < 0 {
		f, err := os.OpenFile(o.path, os.O_WRONLY, 0)
		if err != nil {
			return 0, err
		}
		_, err = f.WriteAt(data[e.off:e.off+e.n], e.start())
		return e.n, errors.Join(err, f.Close())
	}
	n, w, p := int64(0), e.weave, o.mem[e.start():e.end]
	x := &w.src[src]
	w.runs(e.off, e.off+e.n, w.ends[src]-x.n, x.n, func(to, from, k int64) {
		copy(p[to:to+k], data[x.off+from:])
		n += k
	})
	return n, nil
}

// drop takes back a file that was begun, as one turned out to be on the host.
func (o *rsOut) drop() error {
	begun := true
	o.once.Do(func() { begun = false })
	if !begun {
		return nil
	}
	return errors.Join(o.close(), os.Remove(o.path))
}

func (o *rsOut) close() (err error) {
	if o.mem == nil {
		return nil
	}
	if o.heap {
		f, err := os.OpenFile(o.path, os.O_WRONLY, 0)
		if err != nil {
			return err
		}
		for i := range o.ext {
			if e := &o.ext[i]; e.flags == ftWoven && err == nil {
				_, err = f.WriteAt(o.mem[e.start():e.end], e.start())
			}
		}
		o.mem = nil
		return errors.Join(err, f.Close())
	}
	err = syscall.Munmap(o.mem)
	o.mem = nil
	return err
}

// maybe reports whether file f may still turn out to be whole in some directory.
func (t *treeRestore) maybe(f int32) bool {
	return slices.ContainsFunc(t.dirs, func(d *rsDir) bool {
		i := d.files[t.l.files[f].Path]
		return i != nil && i.Size() == t.l.files[f].Size && atomic.LoadInt64(&d.credit[f]) >= 0
	})
}

// done reports whether a use needs no more: its extent came as a range, and the chunk proved it or cannot be had.
func (t *treeRestore) done(c *rsChunk, u rsUse) bool {
	return (c.trust || c.ranged) && t.ranged[rsUse{u.file, u.ext, 0}]
}

func (t *treeRestore) put(c *rsChunk, uses []rsUse, data []byte) error {
	for _, u := range uses {
		n, err := t.out[u.file].put(&t.ext[u.file][u.ext], int(u.src), data)
		if t.written.Add(n); err != nil {
			return err
		}
	}
	return nil
}

const rsHeldMax = 64 << 20

// rsHeld is a fetched chunk for files that may turn out to be here.
type rsHeld struct {
	c    *rsChunk
	uses []rsUse
	data []byte
}

// fetch gets the chunks that are not here. They also settle whether files are whole whose chunks reach beyond them: those at
// the ends of a tensor hold bytes of other tensors' files. What such files need of them is kept until that is known.
func (t *treeRestore) fetch(lost []*rsChunk) (held []rsHeld, err error) {
	want := make([]chunkSum, 0, len(lost))
	cs := lost[:0:0]
	for _, c := range lost {
		if slices.ContainsFunc(c.uses, func(u rsUse) bool { return !t.done(c, u) }) {
			cs, want = append(cs, c), append(want, c.chunkSum)
		}
	}
	var mu sync.Mutex
	size := 0
	err = t.cfg.Source.fetch(t.ctx, want, func(i int, data []byte) error {
		c := cs[i]
		atomic.AddInt64(&t.res.Fetched, int64(len(data)))
		t.creditAll(c, data)
		var now, later []rsUse
		for _, u := range c.uses {
			if t.maybe(u.file) {
				later = append(later, u)
			} else {
				now = append(now, u)
			}
		}
		if len(later) > 0 {
			mu.Lock()
			if size += len(data); size <= rsHeldMax {
				held = append(held, rsHeld{c, later, bytes.Clone(data)})
				later = nil
			}
			mu.Unlock()
		}
		return t.put(c, append(now, later...), data)
	})
	return held, err
}

// write fills every file that was not found whole.
func (t *treeRestore) write(whole []bool, held []rsHeld) error {
	need := func(c *rsChunk, uses []rsUse) []rsUse {
		return slices.DeleteFunc(slices.Clone(uses), func(u rsUse) bool { return whole[u.file] || t.done(c, u) })
	}
	for _, h := range held {
		if err := t.put(h.c, need(h.c, h.uses), h.data); err != nil {
			return err
		}
	}
	ctx, cancel := context.WithCancelCause(t.ctx)
	defer cancel(nil)
	parallelForState(len(t.order), maintWorkers(), 1, func() *rsJoin { return &rsJoin{} }, func(*rsJoin) {}, func(j *rsJoin, i int) {
		c := t.order[i]
		if c.from == nil || ctx.Err() != nil {
			return
		}
		uses := need(c, c.uses)
		if len(uses) == 0 {
			return
		}
		if !c.join(j, c.from) {
			cancel(fmt.Errorf("%s changed while it was read", c.from[0].path))
			return
		}
		atomic.AddInt64(&t.res.Local, c.n)
		if err := t.put(c, uses, j.b); err != nil {
			cancel(err)
		}
	})
	return context.Cause(ctx)
}

// copyFile makes to a copy of from: by reference where the file system can, else in the kernel.
func (t *treeRestore) copyFile(from string, was fs.FileInfo, o *rsOut) error {
	src, err := os.Open(from)
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.OpenFile(o.path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	const ficlone = 0x40049409
	if _, _, no := syscall.Syscall(syscall.SYS_IOCTL, dst.Fd(), ficlone, src.Fd()); no != 0 {
		err = dst.Truncate(o.size)
		for i := 0; i < len(o.ext) && err == nil; { // holes stay holes
			at, end := o.ext[i].start(), o.ext[i].end
			for i++; i < len(o.ext) && o.ext[i].start() == end; i++ {
				end = o.ext[i].end
			}
			_, err1 := src.Seek(at, io.SeekStart)
			_, err2 := dst.Seek(at, io.SeekStart)
			if err = cmp.Or(err1, err2); err == nil {
				_, err = io.CopyN(dst, src, end-at)
			}
		}
	}
	now, serr := src.Stat()
	if err == nil && serr == nil && (now.Size() != was.Size() || !now.ModTime().Equal(was.ModTime())) {
		serr = fmt.Errorf("%s changed while it was read", from)
	}
	return errors.Join(err, serr, dst.Close())
}

const rsStagePrefix = ".zeros3-restore-"

// rsStages finds what interrupted restores of out left. A live one holds the lock of its directory.
func rsStages(out string) (dirs []string, locks []*os.File, err error) {
	parent, prefix := filepath.Dir(out), rsStagePrefix+filepath.Base(out)+"-"
	in, err := os.ReadDir(parent)
	if err != nil {
		return nil, nil, err
	}
	for _, e := range in {
		n, ok := strings.CutPrefix(e.Name(), prefix)
		if _, perr := strconv.ParseUint(n, 10, 64); !ok || perr != nil || !e.IsDir() {
			continue
		}
		if f, err := rsLock(filepath.Join(parent, e.Name())); err == nil {
			dirs, locks = append(dirs, f.Name()), append(locks, f)
		}
	}
	return dirs, locks, nil
}

func rsLock(dir string) (*os.File, error) {
	f, err := os.Open(dir)
	if err == nil {
		if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
			f.Close()
		}
	}
	return f, err
}

var errRestoreExtra = errors.New("restore: the directory has files that the generation lacks")

// restoreTree makes cfg.Out the directory that the generation describes.
func restoreTree(ctx context.Context, cfg treeRestoreConfig) (res TreeRestoreResult, err error) {
	out, err := filepath.Abs(cfg.Out)
	if err != nil {
		return res, err
	}
	old, err := os.Lstat(out)
	switch {
	case err == nil && !cfg.Update:
		return res, ftErr("restore", out, fs.ErrExist)
	case err == nil && !old.IsDir():
		return res, ftErr("restore", out, syscall.ENOTDIR)
	case err != nil && !errors.Is(err, fs.ErrNotExist):
		return res, err
	}
	t := &treeRestore{cfg: &cfg, ctx: ctx, chunks: map[[32]byte]*rsChunk{}, ranged: map[rsUse]bool{}}
	t0 := time.Now()
	lap := func() int64 { d := time.Since(t0); t0 = time.Now(); return d.Milliseconds() }
	if t.r, err = cfg.Source.load(cfg.Tree, cfg.Gen, true); err != nil {
		return res, err
	}
	left, locks, err := rsStages(out)
	if err != nil {
		return res, err
	}
	defer func() {
		for _, f := range locks {
			f.Close()
		}
	}()
	if t.stage, err = os.MkdirTemp(filepath.Dir(out), rsStagePrefix+filepath.Base(out)+"-"); err != nil {
		return res, err
	}
	lock, err := rsLock(t.stage)
	if err != nil {
		return res, errors.Join(err, os.Remove(t.stage))
	}
	defer lock.Close()
	defer func() {
		for _, o := range t.out {
			err = errors.Join(err, o.close())
		}
		if err != nil && t.res.Fetched+t.res.Ranges < 256<<10 { // what cost nothing helps nobody
			ftRemoveStage(t.stage)
		}
	}()
	if t.l, err = t.r.layOut("", t.stage, cfg.Owners, cfg.Files); err != nil {
		return res, err
	}
	if old != nil && !cfg.Delete {
		if err := t.extra(out); err != nil {
			return res, err
		}
	}
	for f := range t.l.files {
		i := &t.l.files[f]
		ext, err := t.r.st.view.extents(i.Ino, 0, i.Size)
		if err != nil {
			return res, err
		}
		t.ext = append(t.ext, ext)
		t.out = append(t.out, &rsOut{path: filepath.Join(t.stage, i.Path), size: i.Size, ext: ext})
		use := func(sum [32]byte, n int64, x, src int) {
			c := t.chunks[sum]
			if c == nil {
				c = &rsChunk{chunkSum: chunkSum{sum, n}}
				t.chunks[sum] = c
				t.order = append(t.order, c)
			}
			c.uses = append(c.uses, rsUse{int32(f), int32(x), int32(src)})
		}
		for x := range ext {
			if e := &ext[x]; e.flags == ftWoven {
				for k := range e.weave.src {
					use(e.weave.src[k].sum, e.weave.src[k].clen, x, k)
				}
			} else if e.flags != ftInline {
				use(e.sum, e.clen, x, -1)
			}
		}
	}
	t.res.Millis.Index = lap()

	for _, d := range left {
		if err := t.addDir(TreeHave{Dir: d}, true); err != nil {
			return res, err
		}
	}
	replaced := -1 // the directory that will be, as one of t.dirs
	if old != nil {
		replaced = len(t.dirs)
		if err := t.addDir(TreeHave{Dir: out}, true); err != nil {
			return res, err
		}
	}
	for _, h := range cfg.Have {
		same := func(x *rsDir) bool { return x.dir == h.Dir }
		if h.Dir, err = filepath.Abs(h.Dir); err != nil {
			return res, err
		}
		if slices.ContainsFunc(t.dirs, same) && h.Tree == "" {
			continue
		}
		if err := t.addDir(h, false); err != nil {
			return res, err
		}
	}
	t.findAll(t.order)
	t.scan(t.lost())
	t.res.Millis.Host = lap()
	if err := t.ranges(t.lost()); err != nil {
		return res, err
	}
	held, err := t.fetch(t.lost())
	if err != nil {
		return res, err
	}
	t.res.Millis.Fetch = lap()

	// Files found whole: linked, or copied. An inode may go on if all its names are in directories that go away, and as
	// one file: names it had in common may be files of their own now.
	names, inUse := map[uint64]uint64{}, map[uint64]bool{}
	node := func(i fs.FileInfo) *syscall.Stat_t { st, _ := i.Sys().(*syscall.Stat_t); return st }
	for k, d := range t.dirs {
		for _, i := range d.files {
			if st := node(i); d.link && st != nil {
				names[st.Ino]++
				inUse[st.Ino] = inUse[st.Ino] || k == replaced
			}
		}
	}
	whole, shared := make([]bool, len(t.l.files)), make([]bool, len(t.l.files))
	errs := make([]error, len(whole))
	from := make([]int, len(whole)) // a directory with the file, less one
	parallelFor(len(whole), maintWorkers(), 1, func(f int) {
		for k := range t.dirs {
			if t.same(f, k) {
				from[f] = k + 1
				errs[f] = t.out[f].drop()
				return
			}
		}
	})
	if err := errors.Join(errs...); err != nil {
		return res, err
	}
	taken := map[uint64]bool{}
	link := make([]bool, len(whole))
	for f, k := range from {
		if k > 0 && t.dirs[k-1].link {
			if st := node(t.dirs[k-1].files[t.l.files[f].Path]); st != nil && uint64(st.Nlink) == names[st.Ino] && !taken[st.Ino] {
				taken[st.Ino], link[f], shared[f] = true, true, inUse[st.Ino]
			}
		}
	}
	parallelFor(len(whole), maintWorkers(), 1, func(f int) {
		if from[f] == 0 {
			return
		}
		d, i := t.dirs[from[f]-1], &t.l.files[f]
		if p := filepath.Join(d.dir, i.Path); !link[f] || os.Link(p, t.out[f].path) != nil {
			shared[f] = false
			if errs[f] = t.copyFile(p, d.files[i.Path], t.out[f]); errs[f] != nil {
				return
			}
			t.written.Add(i.Size)
		}
		whole[f] = true
		atomic.AddInt64(&t.res.Unchanged, 1)
		atomic.AddInt64(&t.res.UnchangedBytes, i.Size)
	})
	if err := errors.Join(errs...); err != nil {
		return res, err
	}
	if err := t.write(whole, held); err != nil {
		return res, err
	}
	parallelFor(len(whole), maintWorkers(), 1, func(f int) {
		if !whole[f] {
			errs[f] = errors.Join(t.out[f].open(), t.out[f].close())
		}
		if errs[f] == nil && !shared[f] {
			errs[f] = t.l.settle(&t.l.files[f])
		}
	})
	if err := errors.Join(errs...); err != nil {
		return res, err
	}
	if cfg.Check != nil {
		if err := cfg.Check(t.stage); err != nil {
			return res, err
		}
	}
	syscall.Setxattr(t.stage, rsOrigin, []byte(volKeyOf(t.r.root.Tree, t.r.root.Gen)), 0)
	if err := t.l.finish(shared); err != nil {
		return res, err
	}
	if err := ctx.Err(); err != nil {
		return res, err
	}
	fireTestHook(hookRestoreReady)
	gone := ""
	if old == nil {
		err = os.Rename(t.stage, out)
	} else {
		gone, err = exchangeDirs(t.stage, out)
	}
	if err != nil {
		return res, err
	}
	fireTestHook(hookRestorePublished)
	// Shared files take their attributes now: before, the directory that was replaced had them too.
	for f := range shared {
		if shared[f] {
			p := filepath.Join(out, t.l.files[f].Path)
			if err = errors.Join(err, t.l.attrs(out, &t.l.files[f])); t.l.files[f].Mode&0o400 != 0 {
				err = errors.Join(err, syncDir(p))
			}
		}
	}
	err = errors.Join(err, syncDir(filepath.Dir(out)))
	if gone != "" {
		err = errors.Join(err, ftRemoveStage(gone))
	}
	for _, d := range left {
		err = errors.Join(err, ftRemoveStage(d))
	}
	t.res.Millis.Write = lap()
	t.res.Tree, t.res.Generation, t.res.Commitment = t.r.root.Tree, t.r.root.Gen, hex.EncodeToString(t.r.root.commit[:])
	t.res.FileTreeExportResult = t.l.res
	t.res.Written = t.written.Load()
	t.res.Wire, t.res.Index = cfg.Source.counts()
	t.res.Resumed = len(left) > 0
	return t.res, err
}

const (
	hookRestoreReady     = "restore-ready"
	hookRestorePublished = "restore-published"
)

// extra refuses to replace a directory that has more than the generation.
func (t *treeRestore) extra(out string) error {
	want := map[string]bool{}
	for _, l := range [][]FileTreeInfo{t.l.files, t.l.dirs, t.l.again} {
		for i := range l {
			want[l[i].Path] = true
		}
	}
	var more []string
	n := 0
	err := filepath.WalkDir(out, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(out, p)
		if err != nil || rel == "." || want[rel] {
			return err
		}
		if _, err := os.Lstat(filepath.Join(t.stage, rel)); err == nil {
			return nil // a symbolic link
		}
		if n++; len(more) < 5 {
			more = append(more, rel)
		}
		if d.IsDir() {
			return filepath.SkipDir
		}
		return nil
	})
	if err == nil && n > 0 {
		err = fmt.Errorf("%w: %d, as %s", errRestoreExtra, n, strings.Join(more, ", "))
	}
	return err
}

// exchangeDirs puts a in b's place at once and returns where b then is. A file system that cannot exchange has a moment
// without either.
func exchangeDirs(a, b string) (string, error) {
	nr := map[string]uintptr{"amd64": 316, "arm64": 276, "riscv64": 276, "loong64": 276}[runtime.GOARCH]
	if nr != 0 {
		p, err := syscall.BytePtrFromString(a)
		q, err2 := syscall.BytePtrFromString(b)
		if err := cmp.Or(err, err2); err != nil {
			return "", err
		}
		const cwd = ^uintptr(99)                                                                                     // AT_FDCWD
		_, _, no := syscall.Syscall6(nr, cwd, reflect.ValueOf(p).Pointer(), cwd, reflect.ValueOf(q).Pointer(), 2, 0) // RENAME_EXCHANGE
		runtime.KeepAlive(p)
		runtime.KeepAlive(q)
		switch no {
		case 0:
			return a, nil
		case syscall.ENOSYS, syscall.EINVAL:
		default:
			return "", &os.LinkError{Op: "exchange", Old: a, New: b, Err: no}
		}
	}
	gone := a + ".old"
	if err := os.Rename(b, gone); err != nil {
		return "", err
	}
	if err := os.Rename(a, b); err != nil {
		return "", errors.Join(err, os.Rename(gone, b))
	}
	return gone, nil
}
