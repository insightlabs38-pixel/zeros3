package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// =============================================================================
// 16zf2. Action caches: results of build actions with the blobs they name (`zeros3 actions`, DF221)
//
// Bazel's remote cache, and the remote execution API (REAPI) it comes from, keep two things apart. The content store
// (CAS) holds blobs under the SHA-256 and length of their bytes: a digest proves the bytes. The action cache (AC) maps
// the digest of an action, a claim by whoever ran it, to an ActionResult: a protocol buffer that names output files,
// output directories, standard output and error by their digests, with an exit code and the execution's metadata.
// A directory is a Tree blob, itself named by its digest, that lists its files the same way. So a result is a small
// graph whose leaves are blobs, and it is worth something only if every blob it names is there: Bazel takes a hit,
// then fails to download, or (without the bytes) fails later when it needs one.
//
// Here a cache is a file tree (section 16za) in the sharded layout of Bazel's disk cache:
//
//	ac/xx/<action>   the ActionResult exactly as the client sent it
//	cas/xx/<sha256>  the blob
//
// A generation keeps an invariant: every result in ac/ has every blob it names, through its trees too, in cas/ in the
// size the digest states, and every blob in cas/ has the digest of its name. The server checks both when it publishes
// and the reader checks them again when it answers, so neither a pruning nor a crash nor a client can leave a result
// that leads to a missing blob. Bundles, archives, transfer, protection and maintenance treat the cache as any tree.
//
//	GET  /_zeros3/v1/actions?tree=&generation=&action=...&blob=...   results whose closure is whole, with their blobs
//	GET  /_zeros3/v1/actions?tree=&generation=&verify=1              every blob read and compared, every closure walked
//	POST /_zeros3/v1/actions?tree=&trim=&max=&keep=                  blobs, results and uses merged into the head
//	POST /_zeros3/v1/actions?create=1                                a new, empty cache
//
// Both directions use one message (actSet); its blobs are an ociSet (section 16zt): content given inline or as stored
// chunks, each blob read back and compared with its digest before anything is published. A commit merges: concurrent
// writers never need to start again, and a repeated commit changes nothing.
//
// Results are immutable. A second result for an action that has one is compared without its execution metadata
// (worker, times): if the outputs are the same it is "same", otherwise the first one stays and the second is reported
// as "kept". A result whose blobs are not all in the head or in the same commit is not published ("incomplete").
//
// Age is a result's modification time, brought up to date at most once a day when it is used (as DF175 does). trim
// drops results unused for that long, then blobs that no remaining result names and that are as old; max then drops
// the least recently used results until what the rest name fits, and blobs that nothing names after an hour. A blob is
// never dropped while a result names it.
//
// `zeros3 actions serve` is the cache for Bazel's HTTP protocol (--remote_cache=http://ADDRESS): GET, HEAD and PUT
// of /ac/HASH and /cas/HASH below any prefix. It runs beside the server or on the host that builds, where it keeps
// the chunks it has seen. A blob that is put is checked against its digest, cut where its content says, and archives
// (ar, as static libraries are) at their members, so that a library shares its chunks with the object files in it;
// its chunks are on the server before the put is answered. A result is answered once the generation that has it and
// its blobs is published. Puts that arrive together share a commit. A blob that is read leaves only once all of it has
// its digest; the last 32 KiB are held back until then.
//
// Trust. Any client that may put can publish a wrong result under an action, as in every shared build cache: digests
// prove bytes and closures, not how the bytes were made. serve has no users: it belongs on a loopback address or
// behind a proxy that has them. Nothing in a blob is ever run.
// =============================================================================

const (
	zeros3ActionsPath = "/_zeros3/v1/actions"
	actionsVersion    = 1

	actSetMagic    = "ZSAC0001"
	actMaxMessage  = 64 << 20
	actMaxResult   = 4 << 20  // bytes of one ActionResult
	actMaxTree     = 64 << 20 // ... of a Tree or Directory blob that is read to find a closure
	actMaxNames    = 4096     // actions or blobs in one request
	actMaxClosure  = 1 << 20  // blobs that one result may name
	actMaxDepth    = 512      // of a directory graph
	actACDir       = "ac/"
	actCASDir      = "cas/"
	actInlineBlobs = 2 << 10 // a blob up to this size is sent in the commit itself (ftInlineMax)

	actAbsent = byte(iota) // statuses of actions in answers
	actHit
	actBroken
)

var (
	errActSet   = fmt.Errorf("%w: malformed action cache message", errVolumeArgument)
	errActProto = fmt.Errorf("%w: malformed protocol buffer", errVolumeArgument)
	actEmpty    = sha256.Sum256(nil)
)

// actDigest is a REAPI Digest: the SHA-256 of a blob and its length.
type actDigest struct {
	sum  [32]byte
	size int64
}

func (d actDigest) hex() string { return hex.EncodeToString(d.sum[:]) }

// empty: a client never needs to store the empty blob.
func (d actDigest) empty() bool { return d.size == 0 }

func actPath(dir string, sum [32]byte) string {
	h := hex.EncodeToString(sum[:])
	return dir + h[:2] + "/" + h
}

// actSumOf parses a lower-case hexadecimal SHA-256, as the HTTP protocol and REAPI write them.
func actSumOf(s string) (sum [32]byte, ok bool) {
	if len(s) != 64 {
		return sum, false
	}
	if _, err := hex.Decode(sum[:], []byte(s)); err != nil {
		return sum, false
	}
	return sum, hex.EncodeToString(sum[:]) == s
}

// ---- protocol buffers -------------------------------------------------------

// pbField is one field of an encoded message: varints in v, length-delimited fields in data, the whole field in raw.
type pbField struct {
	num  uint64
	typ  byte
	v    uint64
	data []byte
	raw  []byte
}

func pbEach(b []byte, fn func(f pbField) error) error {
	for len(b) > 0 {
		start := b
		key, n := binary.Uvarint(b)
		if n <= 0 || key>>3 == 0 || key>>3 > 1<<29 {
			return errActProto
		}
		b = b[n:]
		f := pbField{num: key >> 3, typ: byte(key & 7)}
		switch f.typ {
		case 0:
			if f.v, n = binary.Uvarint(b); n <= 0 {
				return errActProto
			}
			b = b[n:]
		case 1:
			if len(b) < 8 {
				return errActProto
			}
			f.v, b = binary.LittleEndian.Uint64(b), b[8:]
		case 2:
			l, n := binary.Uvarint(b)
			if n <= 0 || l > uint64(len(b)-n) {
				return errActProto
			}
			f.data, b = b[n:n+int(l)], b[n+int(l):]
		case 5:
			if len(b) < 4 {
				return errActProto
			}
			f.v, b = uint64(binary.LittleEndian.Uint32(b)), b[4:]
		default:
			return errActProto
		}
		f.raw = start[:len(start)-len(b)]
		if err := fn(f); err != nil {
			return err
		}
	}
	return nil
}

func parseActDigest(b []byte) (d actDigest, err error) {
	var hash []byte
	err = pbEach(b, func(f pbField) error {
		switch {
		case f.num == 1 && f.typ == 2:
			hash = f.data
		case f.num == 2 && f.typ == 0:
			if d.size = int64(f.v); d.size < 0 {
				return errActProto
			}
		case f.num <= 2:
			return errActProto
		}
		return nil
	})
	if err != nil {
		return d, err
	}
	var ok bool
	if d.sum, ok = actSumOf(string(hash)); !ok || d.size == 0 && d.sum != actEmpty {
		return d, fmt.Errorf("%w: digest %q of %d bytes", errActProto, hash, d.size)
	}
	return d, nil
}

// actOutDir is an output directory: a Tree blob, a root Directory blob, or both, which must then agree.
type actOutDir struct {
	tree, root       actDigest
	hasTree, hasRoot bool
}

// actResult is what the cache needs to know of an ActionResult.
type actResult struct {
	files []actDigest // output files, standard output and error
	dirs  []actOutDir
	exit  int64
	same  []byte // the encoding without execution metadata: two results with the same are equivalent
}

// parseActionResult reads an ActionResult. Fields it does not know are kept in same; they cannot name blobs.
func parseActionResult(b []byte) (*actResult, error) {
	if len(b) > actMaxResult {
		return nil, fmt.Errorf("%w: a result of %d bytes", errVolumeArgument, len(b))
	}
	res := &actResult{}
	digest := func(data []byte) (actDigest, error) { return parseActDigest(data) }
	err := pbEach(b, func(f pbField) error {
		if f.num != 9 { // ExecutedActionMetadata: who ran it, and when
			res.same = append(res.same, f.raw...)
		}
		switch {
		case f.num == 2 && f.typ == 2: // OutputFile
			found := false
			if err := pbEach(f.data, func(g pbField) error {
				if g.num == 2 && g.typ == 2 {
					d, err := digest(g.data)
					found, res.files = true, append(res.files, d)
					return err
				}
				return nil
			}); err != nil {
				return err
			}
			if !found {
				return fmt.Errorf("%w: an output file without a digest", errActProto)
			}
		case f.num == 3 && f.typ == 2: // OutputDirectory
			var o actOutDir
			if err := pbEach(f.data, func(g pbField) error {
				var err error
				switch {
				case g.num == 3 && g.typ == 2:
					o.tree, err = digest(g.data)
					o.hasTree = true
				case g.num == 5 && g.typ == 2:
					o.root, err = digest(g.data)
					o.hasRoot = true
				}
				return err
			}); err != nil {
				return err
			}
			if !o.hasTree && !o.hasRoot {
				return fmt.Errorf("%w: an output directory without a digest", errActProto)
			}
			res.dirs = append(res.dirs, o)
		case (f.num == 6 || f.num == 8) && f.typ == 2: // stdout_digest, stderr_digest
			d, err := digest(f.data)
			res.files = append(res.files, d)
			return err
		case f.num == 4:
			if f.typ != 0 {
				return errActProto
			}
			res.exit = int64(int32(f.v))
		case f.num >= 2 && f.num <= 12 && f.typ != 2:
			return errActProto
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return res, nil
}

// actDir is what a Directory names: its files, and the digests of the directories below it.
type actDir struct {
	files, dirs []actDigest
}

func parseActDirectory(b []byte) (d actDir, err error) {
	node := func(data []byte, to *[]actDigest, what string) error {
		found := false
		if err := pbEach(data, func(g pbField) error {
			if g.num == 2 && g.typ == 2 {
				x, err := parseActDigest(g.data)
				found, *to = true, append(*to, x)
				return err
			}
			return nil
		}); err != nil {
			return err
		}
		if !found {
			return fmt.Errorf("%w: a %s without a digest", errActProto, what)
		}
		return nil
	}
	err = pbEach(b, func(f pbField) error {
		switch {
		case f.num == 1 && f.typ == 2:
			return node(f.data, &d.files, "file")
		case f.num == 2 && f.typ == 2:
			return node(f.data, &d.dirs, "directory")
		}
		return nil
	})
	return d, err
}

// parseActTree reads a Tree: the files of all its directories, and the digest of its root. Every directory that a
// directory names must be in the tree.
func parseActTree(b []byte) (files []actDigest, root actDigest, err error) {
	var dirs [][]byte
	var rootRaw []byte
	if err = pbEach(b, func(f pbField) error {
		switch {
		case f.num == 1 && f.typ == 2:
			rootRaw = f.data
		case f.num == 2 && f.typ == 2:
			dirs = append(dirs, f.data)
		}
		return nil
	}); err != nil {
		return nil, root, err
	}
	have := map[actDigest]bool{}
	for _, d := range dirs {
		have[actDigest{sha256.Sum256(d), int64(len(d))}] = true
	}
	root = actDigest{sha256.Sum256(rootRaw), int64(len(rootRaw))}
	for _, raw := range append(dirs, rootRaw) {
		d, err := parseActDirectory(raw)
		if err != nil {
			return nil, root, err
		}
		for _, x := range d.dirs {
			if !have[x] {
				return nil, root, fmt.Errorf("%w: a tree that lacks its directory %s", errActProto, x.hex())
			}
		}
		files = append(files, d.files...)
	}
	return files, root, nil
}

// actSource answers for the blobs of a cache: whether one is there in its size, and the bytes of a small one.
type actSource interface {
	has(d actDigest) (bool, error)
	read(d actDigest) ([]byte, error)
}

// actClosure lists the blobs a result needs, and those of them that src does not have. A tree or directory that is
// missing hides what it would name; it is missing itself, so the result is incomplete either way.
func actClosure(res *actResult, src actSource) (need, missing []actDigest, err error) {
	seen := map[actDigest]bool{}
	add := func(d actDigest) (bool, error) {
		if d.empty() {
			return true, nil
		}
		if seen[d] {
			return !slices.Contains(missing, d), nil
		}
		if seen[d] = true; len(seen) > actMaxClosure {
			return false, fmt.Errorf("%w: a result that names more than %d blobs", errVolumeArgument, actMaxClosure)
		}
		need = append(need, d)
		ok, err := src.has(d)
		if err == nil && !ok {
			missing = append(missing, d)
		}
		return ok, err
	}
	contents := func(d actDigest) ([]byte, bool, error) {
		if d.size > actMaxTree {
			return nil, false, fmt.Errorf("%w: a directory blob of %d bytes", errVolumeArgument, d.size)
		}
		if ok, err := add(d); err != nil || !ok {
			return nil, false, err
		}
		if d.empty() {
			return nil, true, nil
		}
		b, err := src.read(d)
		return b, err == nil, err
	}
	for _, d := range res.files {
		if _, err := add(d); err != nil {
			return nil, nil, err
		}
	}
	walked := map[actDigest]bool{}
	var walk func(d actDigest, depth int) error
	walk = func(d actDigest, depth int) error {
		if depth > actMaxDepth {
			return fmt.Errorf("%w: directories nested more than %d deep", errVolumeArgument, actMaxDepth)
		}
		if walked[d] {
			return nil
		}
		walked[d] = true
		b, ok, err := contents(d)
		if err != nil || !ok {
			return err
		}
		dir, err := parseActDirectory(b)
		if err != nil {
			return err
		}
		for _, f := range dir.files {
			if _, err := add(f); err != nil {
				return err
			}
		}
		for _, x := range dir.dirs {
			if err := walk(x, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	for _, o := range res.dirs {
		if !o.hasTree {
			if err := walk(o.root, 0); err != nil {
				return nil, nil, err
			}
			continue
		}
		b, ok, err := contents(o.tree)
		if err != nil {
			return nil, nil, err
		}
		if !ok {
			continue
		}
		files, root, err := parseActTree(b)
		if err != nil {
			return nil, nil, err
		}
		if o.hasRoot && root != o.root {
			return nil, nil, fmt.Errorf("%w: an output directory whose root is not the root of its tree", errActProto)
		}
		for _, f := range files {
			if _, err := add(f); err != nil {
				return nil, nil, err
			}
		}
	}
	return need, missing, nil
}

// ---- messages ---------------------------------------------------------------

// actEntry is an action with its result. In answers, how says whether the cache offers it.
type actEntry struct {
	key    [32]byte
	how    byte
	result []byte
}

// actSet is a commit or an answer. blobs.files are under cas/; in a commit each states its SHA-256, in an answer
// none does (the path says it). blobs.gen and blobs.commit name the generation an answer is from.
type actSet struct {
	blobs   ociSet
	actions []actEntry
	used    [][32]byte // actions that a client was given: their age starts again
}

func (m *actSet) encode() []byte {
	inner := m.blobs.encode()
	out := binary.AppendUvarint([]byte(actSetMagic), uint64(len(inner)))
	out = append(out, inner...)
	out = binary.AppendUvarint(out, uint64(len(m.actions)))
	for _, a := range m.actions {
		out = append(append(out, a.key[:]...), a.how)
		out = append(binary.AppendUvarint(out, uint64(len(a.result))), a.result...)
	}
	out = binary.AppendUvarint(out, uint64(len(m.used)))
	for _, k := range m.used {
		out = append(out, k[:]...)
	}
	sum := sha256.Sum256(out)
	return append(out, sum[:]...)
}

func parseActSet(b []byte) (*actSet, error) {
	n := len(b) - 32
	if n < len(actSetMagic) || string(b[:len(actSetMagic)]) != actSetMagic || sha256.Sum256(b[:n]) != [32]byte(b[n:]) {
		return nil, errActSet
	}
	r := ftReader{b: b[len(actSetMagic):n]}
	inner, err := parseOCISet(r.take(int(r.uint(uint64(len(r.b))))))
	if r.bad || err != nil {
		return nil, errActSet
	}
	m := &actSet{blobs: *inner}
	if m.actions = make([]actEntry, r.uint(uint64(len(r.b)/34))); len(m.actions) > actMaxNames {
		return nil, errActSet
	}
	for i := range m.actions {
		a := &m.actions[i]
		copy(a.key[:], r.take(32))
		if h := r.take(1); h != nil {
			a.how = h[0]
		}
		a.result = r.take(int(r.uint(actMaxResult)))
	}
	if m.used = make([][32]byte, r.uint(uint64(len(r.b)/32))); len(m.used) > 16*actMaxNames {
		return nil, errActSet
	}
	for i := range m.used {
		copy(m.used[i][:], r.take(32))
	}
	if r.bad || len(r.b) != 0 {
		return nil, errActSet
	}
	return m, nil
}

// ActionsCommit is the answer to a commit.
type ActionsCommit struct {
	Status         string                `json:"status"` // missing, committed, or unchanged
	Tree           string                `json:"tree"`
	Generation     uint64                `json:"generation,omitempty"`
	Commitment     string                `json:"commitment,omitempty"`
	Missing        []syncChunkDescriptor `json:"missing,omitempty"` // chunks to send
	Results        []ActionsResult       `json:"results,omitempty"` // one for each action of the commit, in order
	Blobs          int                   `json:"blobs_added,omitempty"`
	Added          int                   `json:"actions_added,omitempty"`
	Same           int                   `json:"actions_same,omitempty"`
	Kept           int                   `json:"actions_kept,omitempty"` // another result was there and stays
	Incomplete     int                   `json:"actions_incomplete,omitempty"`
	Touched        int                   `json:"actions_touched,omitempty"`
	TrimmedActions int                   `json:"actions_trimmed,omitempty"`
	TrimmedBlobs   int                   `json:"blobs_trimmed,omitempty"`
	TrimmedBytes   int64                 `json:"blob_bytes_trimmed,omitempty"`
	Dropped        int                   `json:"generations_deleted,omitempty"`
}

// ActionsResult says what became of one result of a commit: added, same, kept, or incomplete with the blobs it lacks.
type ActionsResult struct {
	Action  string   `json:"action"`
	Status  string   `json:"status"`
	Missing []string `json:"missing,omitempty"`
}

// ActionsVerify reports a check of a whole generation.
type ActionsVerify struct {
	Tree       string   `json:"tree"`
	Generation uint64   `json:"generation"`
	Actions    int      `json:"actions"`
	Blobs      int      `json:"blobs"`
	BlobBytes  int64    `json:"blob_bytes"`
	Named      int      `json:"blobs_named"`          // by a result
	Bad        []string `json:"bad,omitempty"`        // paths whose content or name is wrong
	Broken     []string `json:"incomplete,omitempty"` // results that name a blob the generation lacks
	OK         bool     `json:"ok"`
}

// ---- server -----------------------------------------------------------------

// actView reads the blobs of one state of a cache: a generation, or a writer's working state (with st).
type actView struct {
	st   *ftState
	more map[actDigest][]byte // content of the commit under way, for trees it names
	in   map[actDigest]bool   // ... and what else it brings
}

func (v *actView) stat(p string) (FileTreeInfo, bool, error) {
	info, err := v.st.stat(p)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		return info, false, nil
	}
	return info, err == nil && info.Type == 0, err
}

func (v *actView) has(d actDigest) (bool, error) {
	if v.in[d] {
		return true, nil
	}
	info, ok, err := v.stat(actPath(actCASDir, d.sum))
	return ok && info.Size == d.size, err
}

func (v *actView) read(d actDigest) ([]byte, error) {
	if b, ok := v.more[d]; ok {
		return b, nil
	}
	info, ok, err := v.stat(actPath(actCASDir, d.sum))
	if err != nil || !ok || info.Size != d.size {
		return nil, cmp.Or(err, fs.ErrNotExist)
	}
	return v.file(info, actMaxTree)
}

// file reads a whole file of at most most bytes.
func (v *actView) file(info FileTreeInfo, most int64) ([]byte, error) {
	if info.Size > most {
		return nil, fmt.Errorf("%w: %s has %d bytes", errVolumeArgument, info.Path, info.Size)
	}
	b := make([]byte, info.Size)
	if len(b) == 0 {
		return b, nil
	}
	return b, v.st.view.readAt(info.Ino, b, 0)
}

// result reads and parses the result of an action; nil if there is none.
func (v *actView) result(key [32]byte) ([]byte, *actResult, error) {
	info, ok, err := v.stat(actPath(actACDir, key))
	if err != nil || !ok {
		return nil, nil, err
	}
	b, err := v.file(info, actMaxResult)
	if err != nil {
		return nil, nil, err
	}
	res, err := parseActionResult(b)
	if err != nil {
		return b, nil, nil // not one we can offer
	}
	return b, res, nil
}

// actLookup answers for actions and blobs in a generation. The blobs of every hit are described too, so that the
// client needs no second request to read them.
func (s *Store) actLookup(rd *FileTreeReader, keys [][32]byte, blobs [][32]byte) (*actSet, error) {
	defer s.beginRead()()
	v := &actView{st: &rd.st}
	out := &actSet{}
	var paths []string
	named := map[[32]byte]bool{}
	name := func(sum [32]byte) {
		if !named[sum] {
			named[sum] = true
			paths = append(paths, actPath(actCASDir, sum))
		}
	}
	for _, key := range keys {
		e := actEntry{key: key}
		b, res, err := v.result(key)
		if err != nil {
			return nil, err
		}
		if b != nil {
			e.how = actBroken
		}
		if res != nil {
			need, missing, err := actClosure(res, v)
			if err != nil && !errors.Is(err, errVolumeArgument) {
				return nil, err
			}
			if err == nil && len(missing) == 0 {
				e.how, e.result = actHit, b
				for _, d := range need {
					name(d.sum)
				}
			}
		}
		out.actions = append(out.actions, e)
	}
	for _, sum := range blobs {
		name(sum)
	}
	m, err := rd.ociDescribe(paths, 0)
	if err != nil {
		return nil, err
	}
	out.blobs = *m
	return out, nil
}

// actCommit merges blobs, results and uses into the head of a cache.
func (s *Store) actCommit(tree string, set *actSet, trim time.Duration, most int64, keep int) (res ActionsCommit, err error) {
	res = ActionsCommit{Status: "missing", Tree: tree}
	defer s.beginOp()()
	defer s.maintTouch()
	blobs := &set.blobs
	names, seen := map[string]bool{}, map[[32]byte]bool{}
	for i := range blobs.files {
		f := &blobs.files[i]
		if f.path != actPath(actCASDir, f.sum) || names[f.path] || f.how != ociInline && f.how != ociChunks || int64(len(f.data)) > ociMaxInline {
			return res, fmt.Errorf("%w: blob %q", errVolumeArgument, f.path)
		}
		names[f.path] = true
		for _, c := range f.chunks {
			if !seen[c.sum] {
				if seen[c.sum] = true; !s.knownPresent(c.sum, int(c.n)) { // pins it
					res.Missing = append(res.Missing, syncChunkDescriptor{hex.EncodeToString(c.sum[:]), c.n})
				}
			}
		}
	}
	keys := map[[32]byte]bool{}
	parsed := make([]*actResult, len(set.actions))
	for i, a := range set.actions {
		if keys[a.key] {
			return res, fmt.Errorf("%w: action %x twice", errVolumeArgument, a.key)
		}
		keys[a.key] = true
		if parsed[i], err = parseActionResult(a.result); err != nil {
			return res, fmt.Errorf("action %x: %w", a.key, err)
		}
	}
	if len(res.Missing) > 0 {
		return res, nil
	}
	// Blobs that the head already has are not read again; the others are proven before the tree is locked.
	have := map[string]bool{}
	if _, rd, err := s.fileTreeAt(tree, 0); err != nil {
		return res, err
	} else {
		for i := range blobs.files {
			f := &blobs.files[i]
			if info, err := rd.Stat(f.path); err == nil && info.Type == 0 && info.Size == f.size {
				have[f.path] = true
			}
		}
		rd.Close()
	}
	exts, errs := make([][]ftExt, len(blobs.files)), make([]error, len(blobs.files))
	verified := make([]bool, len(blobs.files))
	prove := func(h *packHandles, i int) {
		if !have[blobs.files[i].path] {
			exts[i], errs[i] = s.ociVerify(&blobs.files[i], h)
			verified[i] = errs[i] == nil
		}
	}
	parallelForState(len(blobs.files), maintWorkers(), 1, func() *packHandles { return &packHandles{fds: &s.fds} }, (*packHandles).close, prove)
	if err := errors.Join(errs...); err != nil {
		return res, err
	}
	// The content of trees and directories in the commit, as the closures read them.
	more, in := map[actDigest][]byte{}, map[actDigest]bool{}
	for i := range blobs.files {
		f := &blobs.files[i]
		d := actDigest{f.sum, f.size}
		in[d] = true
		if f.size <= actMaxTree && actMaybeDir(f) {
			if b, err := s.actContent(f); err == nil {
				more[d] = b
			}
		}
	}
	var t *FileTree
	for end := time.Now().Add(buildWriterWait); ; time.Sleep(10 * time.Millisecond) { // another commit is short
		if t, err = s.FileTreeOpen(tree, 0); err == nil {
			break
		} else if !errors.Is(err, errVolumeBusy) || time.Now().After(end) {
			return res, err
		}
	}
	defer t.Close()
	head := t.Head()
	err = t.write(func() error { return t.actMerge(set, parsed, more, in, exts, verified, trim, most, &res) })
	if err != nil {
		return res, err
	}
	r, err := t.Commit()
	if err != nil {
		return res, err
	}
	if res.Status = "committed"; r.Gen == head.Gen {
		res.Status = "unchanged"
	}
	res.Generation, res.Commitment = r.Gen, hex.EncodeToString(r.commit[:])
	if keep > 0 {
		res.Dropped, err = s.FileTreeRetain(tree, keep)
	}
	return res, err
}

// actMaybeDir: a blob that may be a Tree or a Directory, which a closure reads. Small ones are cheap to keep.
func actMaybeDir(f *ociFile) bool { return f.size <= 1<<20 }

// actContent returns the bytes of a blob of a commit.
func (s *Store) actContent(f *ociFile) ([]byte, error) {
	if f.how == ociInline {
		return f.data, nil
	}
	h := &packHandles{fds: &s.fds}
	defer h.close()
	out := make([]byte, 0, f.size)
	for _, p := range f.pieces {
		if p.chunk < 0 {
			out = append(out, make([]byte, p.n)...)
			continue
		}
		c := f.chunks[p.chunk]
		data, err := s.casReadH(c.sum, nil, h)
		if err != nil {
			return nil, err
		}
		if int64(len(data)) != c.n {
			return nil, fmt.Errorf("%w: a chunk has another size", errFileTreeNode)
		}
		out = append(out, data[p.off:p.off+p.n]...)
	}
	return out, nil
}

// actMerge applies a commit to the working state.
func (t *FileTree) actMerge(set *actSet, parsed []*actResult, more map[actDigest][]byte, in map[actDigest]bool, exts [][]ftExt,
	verified []bool, trim time.Duration, most int64, res *ActionsCommit) error {
	v := &actView{st: &t.st, more: more, in: in}
	add := &ociSet{}
	var addExt [][]ftExt
	dirs := map[string]bool{}
	for i := range set.blobs.files {
		f := &set.blobs.files[i]
		info, ok, err := v.stat(f.path)
		if err != nil {
			return err
		}
		if ok && info.Size == f.size {
			continue // the head has it, perhaps since another commit
		}
		if !verified[i] { // it was there when the commit came, and went before the lock
			h := &packHandles{fds: &t.st.s.fds}
			exts[i], err = t.st.s.ociVerify(f, h)
			h.close()
			if err != nil {
				return err
			}
		}
		add.files, addExt = append(add.files, *f), append(addExt, exts[i])
		dirs[path.Dir(f.path)] = true
		res.Blobs++
	}
	now := ftNow()
	res.Results = make([]ActionsResult, len(set.actions))
	for i, a := range set.actions {
		r := &res.Results[i]
		r.Action, r.Status = hex.EncodeToString(a.key[:]), "added"
		_, missing, err := actClosure(parsed[i], v)
		if err != nil {
			return err
		}
		if len(missing) > 0 {
			r.Status = "incomplete"
			for _, d := range missing {
				r.Missing = append(r.Missing, d.hex())
			}
			res.Incomplete++
			continue
		}
		old, oldRes, err := v.result(a.key)
		if err != nil {
			return err
		}
		if oldRes != nil {
			if _, gone, err := actClosure(oldRes, v); err != nil && !errors.Is(err, errVolumeArgument) {
				return err
			} else if err == nil && len(gone) == 0 { // a whole result stays
				if r.Status = "kept"; bytes.Equal(oldRes.same, parsed[i].same) {
					r.Status = "same"
				}
				continue
			}
		}
		_ = old
		p := actPath(actACDir, a.key)
		add.files, addExt = append(add.files, ociFile{path: p, how: ociInline, size: int64(len(a.result)), data: a.result}), append(addExt, nil)
		dirs[path.Dir(p)] = true
	}
	for _, r := range res.Results {
		switch r.Status {
		case "added":
			res.Added++
		case "same":
			res.Same++
		case "kept":
			res.Kept++
		}
	}
	for _, d := range slices.Sorted(maps.Keys(dirs)) {
		if err := t.mkdirAllLocked(d); err != nil {
			return err
		}
	}
	if err := t.ociApply(add, addExt); err != nil {
		return err
	}
	for _, key := range set.used {
		info, ok, err := v.stat(actPath(actACDir, key))
		if err != nil {
			return err
		}
		if ok && now.Unix()-info.Mtime.Unix() >= int64(buildTouchEvery/time.Second) {
			at := time.Unix(now.Unix(), 0)
			if err := t.setAttr(info.Ino, FileTreeAttr{Mtime: &at}); err != nil {
				return err
			}
			res.Touched++
		}
	}
	if trim > 0 || most > 0 {
		return t.actTrim(v, now, trim, most, res)
	}
	return nil
}

// actTrim drops results that nobody used for trim, then the least recently used until what the rest name is at most
// most bytes, then blobs that no result names and that are older than trim (with most alone: than an hour).
func (t *FileTree) actTrim(v *actView, now time.Time, trim time.Duration, most int64, res *ActionsCommit) error {
	type result struct {
		key  [32]byte
		ino  uint64
		used int64
		need []actDigest
	}
	var results []result
	err := actWalk(v.st, actACDir, func(name string, info FileTreeInfo) error {
		key, ok := actSumOf(name)
		if !ok {
			return nil
		}
		b, err := v.file(info, actMaxResult)
		if err != nil {
			return err
		}
		x := result{key: key, ino: info.Ino, used: info.Mtime.Unix()}
		if r, err := parseActionResult(b); err == nil {
			if need, missing, err := actClosure(r, v); err == nil && len(missing) == 0 {
				x.need = need
			} else if err != nil && !errors.Is(err, errVolumeArgument) {
				return err
			}
		}
		results = append(results, x)
		return nil
	})
	if err != nil {
		return err
	}
	cutoff := int64(math.MinInt64)
	if trim > 0 {
		cutoff = now.Add(-trim).Unix()
	}
	slices.SortFunc(results, func(a, b result) int { return cmp.Or(cmp.Compare(a.used, b.used), bytes.Compare(a.key[:], b.key[:])) })
	refs := map[actDigest]int{}
	total := int64(0)
	for _, x := range results {
		for _, d := range x.need {
			if refs[d]++; refs[d] == 1 {
				total += d.size
			}
		}
	}
	drop := func(dir, name string) error {
		dirIno, _, err := t.st.lookup("unlink", strings.TrimSuffix(dir, "/"))
		if err != nil {
			return err
		}
		_, ino, ok, err := t.st.entry(dirIno, name)
		if err != nil || !ok {
			return err
		}
		return t.unlink(dirIno, name, ino)
	}
	for _, x := range results {
		if x.used >= cutoff && (most <= 0 || total <= most) && x.need != nil {
			continue
		}
		h := hex.EncodeToString(x.key[:])
		if err := drop(actACDir+h[:2], h); err != nil {
			return err
		}
		res.TrimmedActions++
		for _, d := range x.need {
			if refs[d]--; refs[d] == 0 {
				total -= d.size
			}
		}
	}
	if trim <= 0 {
		cutoff = now.Add(-actGrace).Unix() // max alone: a blob put for a result that is still to come stays a while
	}
	var gone []FileTreeInfo
	if err := actWalk(v.st, actCASDir, func(name string, info FileTreeInfo) error {
		sum, ok := actSumOf(name)
		if ok && refs[actDigest{sum, info.Size}] == 0 && info.Mtime.Unix() < cutoff {
			gone = append(gone, info)
		}
		return nil
	}); err != nil {
		return err
	}
	for _, info := range gone {
		if err := drop(path.Dir(info.Path), path.Base(info.Path)); err != nil {
			return err
		}
		res.TrimmedBlobs++
		res.TrimmedBytes += info.Size
	}
	return nil
}

// actWalk calls fn for each file below dir/xx/ in name order.
func actWalk(st *ftState, dir string, fn func(name string, info FileTreeInfo) error) error {
	var subs []string
	err := st.readDir(strings.TrimSuffix(dir, "/"), "", func(name string, typ uint8, _ uint64) error {
		if typ == ftDir && len(name) == 2 {
			subs = append(subs, name)
		}
		return nil
	})
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	for _, sub := range subs {
		var files []string
		if err := st.readDir(dir+sub, "", func(name string, typ uint8, _ uint64) error {
			if typ == ftFile && strings.HasPrefix(name, sub) {
				files = append(files, name)
			}
			return nil
		}); err != nil {
			return err
		}
		for _, name := range files {
			info, err := st.stat(dir + sub + "/" + name)
			if err != nil {
				return err
			}
			if err := fn(name, info); err != nil {
				return err
			}
		}
	}
	return nil
}

// actVerify reads every blob of a generation and walks every closure.
func (s *Store) actVerify(rd *FileTreeReader) (out ActionsVerify, err error) {
	defer s.beginRead()()
	v := &actView{st: &rd.st}
	out.Tree, out.Generation = rd.root.Tree, rd.root.Gen
	named := map[actDigest]bool{}
	err = actWalk(v.st, actCASDir, func(name string, info FileTreeInfo) error {
		out.Blobs++
		out.BlobBytes += info.Size
		sum, ok := actSumOf(name)
		h := sha256.New()
		if _, err := io.Copy(h, io.NewSectionReader(&FileTreeFileReader{r: rd, Info: info}, 0, info.Size)); err != nil {
			return err
		}
		if !ok || [32]byte(h.Sum(nil)) != sum || info.Path != actPath(actCASDir, sum) {
			out.Bad = append(out.Bad, info.Path)
		}
		return nil
	})
	if err != nil {
		return out, err
	}
	err = actWalk(v.st, actACDir, func(name string, info FileTreeInfo) error {
		out.Actions++
		key, ok := actSumOf(name)
		if !ok || info.Path != actPath(actACDir, key) {
			out.Bad = append(out.Bad, info.Path)
			return nil
		}
		_, r, err := v.result(key)
		if err != nil {
			return err
		}
		if r == nil {
			out.Bad = append(out.Bad, info.Path)
			return nil
		}
		need, missing, err := actClosure(r, v)
		if err != nil && !errors.Is(err, errVolumeArgument) {
			return err
		}
		if err != nil || len(missing) > 0 {
			out.Broken = append(out.Broken, name)
		}
		for _, d := range need {
			named[d] = true
		}
		return nil
	})
	out.Named = len(named)
	out.OK = err == nil && len(out.Bad) == 0 && len(out.Broken) == 0
	return out, err
}

// handleActions serves zeros3ActionsPath.
func (srv *Server) handleActions(w http.ResponseWriter, r *http.Request, rawQuery string, check payloadCheck) {
	s := srv.store
	body, ok := readBufferedBodyLimit(w, r, zeros3ActionsPath, check, actMaxMessage)
	if !ok {
		return
	}
	var keys, blobs [][32]byte
	var err error
	if all, perr := url.ParseQuery(rawQuery); perr == nil && r.Method == http.MethodGet { // the parameters that repeat
		for _, x := range []struct {
			name string
			to   *[][32]byte
		}{{"action", &keys}, {"blob", &blobs}} {
			for _, h := range all[x.name] {
				sum, ok := actSumOf(h)
				if !ok {
					err = fmt.Errorf("%w: %s %q", errVolumeArgument, x.name, h)
				}
				*x.to = append(*x.to, sum)
			}
			all.Del(x.name)
		}
		rawQuery = all.Encode()
	}
	q := parseVolQuery(rawQuery, "tree", "generation", "hold", "trim", "max", "keep", "create", "verify")
	gen, trim, most, keep, create, verify := uint64(q.num("generation", false)), q.num("trim", false), q.num("max", false), q.num("keep", false), q.flag("create"), q.flag("verify")
	tree := q.q.Get("tree")
	err = cmp.Or(err, q.err)
	if err == nil && (len(keys) > actMaxNames || len(blobs) > actMaxNames || trim > 1<<31 || keep > 1<<31) {
		err = fmt.Errorf("%w: action, blob, trim or keep", errVolumeArgument)
	}
	switch {
	case err != nil:
	case r.Method == http.MethodPost && create:
		var root *FileTreeRoot
		if root, err = s.FileTreeCreate(); err == nil {
			writeSyncJSON(w, http.StatusOK, ActionsCommit{Status: "committed", Tree: root.Tree, Generation: root.Gen, Commitment: hex.EncodeToString(root.commit[:])})
			return
		}
	case r.Method == http.MethodGet:
		root, rd, rerr := s.fileTreeAt(tree, gen)
		if err = rerr; err != nil {
			break
		}
		defer rd.Close()
		if token := q.q.Get("hold"); token != "" {
			if err = s.holdRoot(root, token); err != nil {
				break
			}
		}
		if verify {
			var out ActionsVerify
			if out, err = s.actVerify(rd); err == nil {
				writeSyncJSON(w, http.StatusOK, out)
				return
			}
			break
		}
		var m *actSet
		if m, err = s.actLookup(rd, keys, blobs); err == nil {
			out := m.encode()
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Length", strconv.Itoa(len(out)))
			w.Write(out)
			return
		}
	case r.Method == http.MethodPost:
		var set *actSet
		if set, err = parseActSet(body); err != nil {
			break
		}
		var res ActionsCommit
		if res, err = s.actCommit(tree, set, time.Duration(trim)*time.Second, most, int(keep)); err == nil {
			writeSyncJSON(w, http.StatusOK, res)
			return
		}
	default:
		writeSyncError(w, http.StatusNotFound, "UnknownOperation", "unknown action cache operation or method")
		return
	}
	writeVolumeError(w, err)
}

// mkdirAllLocked is MkdirAll for a caller that holds the writer.
func (t *FileTree) mkdirAllLocked(p string) error {
	names, err := ftSplit("mkdir", p)
	if err != nil {
		return err
	}
	at := uint64(ftRootIno)
	for _, n := range names {
		typ, ino, ok, err := t.st.entry(at, n)
		if err != nil {
			return err
		}
		if ok && typ != ftDir {
			return ftErr("mkdir", p, syscall.ENOTDIR)
		}
		if !ok {
			if ino, err = t.add(at, n, ftNew(ftDir, 0o755)); err != nil {
				return err
			}
		}
		at = ino
	}
	return nil
}

// ---- cuts -------------------------------------------------------------------

// actCut describes a blob that is a local file, and says where its chunks are. An ar archive (a static library) is cut
// at its members, each by its content from its first byte, as the same bytes are cut when they are a blob of their
// own: a library shares its chunks with its object files.
func actCut(f *os.File, size int64, sum [32]byte) (ociFile, map[[32]byte]ociSrc, error) {
	out := ociFile{path: actPath(actCASDir, sum), sum: sum, size: size, how: ociChunks}
	c := &ociCutter{f: f, file: &out, src: map[[32]byte]ociSrc{}, index: map[[32]byte]int{}}
	if size <= actInlineBlobs {
		b, err := c.load(0, size)
		out.how, out.data = ociInline, bytes.Clone(b)
		return out, nil, err
	}
	head, err := c.load(0, min(size, 8))
	if err != nil {
		return out, nil, err
	}
	if string(head) == "!<arch>\n" {
		err = c.arMembers(size)
	} else {
		err = c.region(0, size)
	}
	if err != nil {
		return out, nil, err
	}
	c.flush(true)
	out.pieces = c.ordered()
	return out, c.src, nil
}

// arMembers cuts an ar archive. What does not read as one is cut by its content.
func (c *ociCutter) arMembers(size int64) error {
	at, prev := int64(8), int64(0)
	for at+60 <= size {
		h, err := c.load(at, 60)
		if err != nil {
			return err
		}
		if h[58] != '`' || h[59] != '\n' {
			break
		}
		name := strings.TrimSpace(string(h[:16]))
		n, err := strconv.ParseInt(strings.TrimSpace(string(h[48:58])), 10, 64)
		if err != nil || n < 0 || n > size-at-60 {
			break
		}
		pos, skip := at+60, int64(0)
		if long, ok := strings.CutPrefix(name, "#1/"); ok { // BSD: the name follows the header
			if skip, err = strconv.ParseInt(long, 10, 64); err != nil || skip < 0 || skip > n {
				break
			}
		}
		if n-skip >= ociWithHeads {
			if err := c.between(prev, pos+skip); err != nil {
				return err
			}
			if err := c.region(pos+skip, pos+n); err != nil {
				return err
			}
			prev = pos + n
		}
		at = pos + n + n&1
	}
	return c.between(prev, size)
}

// ---- client -----------------------------------------------------------------

// actionsConfig configures `zeros3 actions serve`.
type actionsConfig struct {
	Peer       syncClientConfig
	Tree       string
	Gen        uint64 // not 0: exactly this generation, read-only
	ReadOnly   bool
	Dir        string // puts on their way, and below chunks/ content seen before
	CacheBytes int64
	Mbit       int
	Keep       int           // generations that a commit leaves; 0: all
	Trim       time.Duration // with Max: what an hourly trim drops
	Max        int64
	MaxBlob    int64
	Log        io.Writer
	Verbose    bool
}

// ActionsStats counts what one front end did.
type ActionsStats struct {
	ResultGets   int64      `json:"ac_gets"`
	ResultHits   int64      `json:"ac_hits"`
	ResultPuts   int64      `json:"ac_puts"`
	Refused      int64      `json:"ac_refused,omitempty"` // incomplete or malformed
	Kept         int64      `json:"ac_kept,omitempty"`    // another result stays
	BlobGets     int64      `json:"cas_gets"`
	BlobHits     int64      `json:"cas_hits"`
	BlobPuts     int64      `json:"cas_puts"`
	BlobPutBytes int64      `json:"cas_put_bytes"`
	BlobGetBytes int64      `json:"cas_get_bytes"`
	Lookups      int64      `json:"lookups"`
	LookupMicros int64      `json:"lookup_us"`
	Commits      int64      `json:"commits"`
	CommitMicros int64      `json:"commit_us"`
	Published    uint64     `json:"generation,omitempty"`
	Chunks       ImageStats `json:"chunks"`
}

type actStaged struct {
	file ociFile
	src  map[[32]byte]ociSrc
	tmp  string
}

type actPending struct {
	key    [32]byte
	result []byte
	done   chan struct{}
	out    ActionsResult
	err    error
}

// actFront answers Bazel's HTTP protocol from a cache on a server.
type actFront struct {
	cfg  actionsConfig
	c    *ociClient
	ctx  context.Context
	hold string

	mu      sync.Mutex
	staged  map[[32]byte]*actStaged // put, its chunks on the server, not yet in a generation
	known   map[[32]byte]*ociFile   // described by the server
	pending []*actPending
	used    map[[32]byte]bool
	wake    chan struct{}
	stats   ActionsStats // atomically
	quit    chan struct{}
	stopped chan struct{}
}

const (
	actKnownMax  = 1 << 16 // blobs described that a front end remembers
	actFlushIdle = time.Second
	actGrace     = time.Hour // a blob that no result names yet is not trimmed by size before this
	actUsedEvery = time.Minute
)

func newActFront(ctx context.Context, cfg actionsConfig) (*actFront, error) {
	if cfg.Dir == "" {
		return nil, errors.New("a directory for puts is needed")
	}
	c, err := newOCIClient(ociConfig{Peer: cfg.Peer, Tree: cfg.Tree, Dir: cfg.Dir, CacheBytes: cfg.CacheBytes, Mbit: cfg.Mbit, Keep: cfg.Keep, Log: cfg.Log})
	if err != nil {
		return nil, errors.New("-tree must be the ID that `zeros3 actions create` printed")
	}
	if err := os.MkdirAll(c.cfg.Dir+"/staging", 0o755); err != nil {
		return nil, err
	}
	cfg.Dir = c.cfg.Dir
	f := &actFront{cfg: cfg, c: c, ctx: ctx, hold: newUUIDv7(), staged: map[[32]byte]*actStaged{}, known: map[[32]byte]*ociFile{},
		used: map[[32]byte]bool{}, wake: make(chan struct{}, 1), quit: make(chan struct{}), stopped: make(chan struct{})}
	if cfg.ReadOnly || cfg.Gen != 0 {
		f.cfg.ReadOnly = true
		close(f.stopped)
	} else {
		go f.committer()
	}
	return f, nil
}

func (f *actFront) warn(format string, args ...any) {
	if f.cfg.Verbose {
		fmt.Fprintf(f.cfg.Log, "zeros3 actions: "+format+"\n", args...)
	}
}

func (f *actFront) query(kv ...string) string {
	q := url.Values{"tree": {f.cfg.Tree}}
	for i := 0; i < len(kv); i += 2 {
		q.Add(kv[i], kv[i+1])
	}
	return zeros3ActionsPath + "?" + q.Encode()
}

// lookup asks the server about actions and blobs of the generation the front end reads.
func (f *actFront) lookup(ctx context.Context, keys, blobs [][32]byte) (*actSet, error) {
	t0 := time.Now()
	kv := []string{"generation", strconv.FormatUint(f.cfg.Gen, 10)}
	for _, k := range keys {
		kv = append(kv, "action", hex.EncodeToString(k[:]))
	}
	for _, b := range blobs {
		kv = append(kv, "blob", hex.EncodeToString(b[:]))
	}
	resp, data, err := f.cfg.Peer.signAndDoLimit(ctx, http.MethodGet, f.query(kv...), nil, nil, actMaxMessage+1<<20)
	if err == nil && resp.StatusCode != http.StatusOK {
		err = nativeError(resp, data)
	}
	var m *actSet
	if err == nil {
		m, err = parseActSet(data)
	}
	if err == nil && len(m.actions) != len(keys) {
		err = errActSet
	}
	atomic.AddInt64(&f.stats.Lookups, 1)
	atomic.AddInt64(&f.stats.LookupMicros, time.Since(t0).Microseconds())
	if err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.known)+len(m.blobs.files) > actKnownMax {
		clear(f.known)
	}
	for i := range m.blobs.files {
		b := &m.blobs.files[i]
		sum, ok := actSumOf(path.Base(b.path))
		if ok && b.path == actPath(actCASDir, sum) && b.how != ociAbsent {
			b.sum = sum
			f.known[sum] = b
		}
	}
	return m, nil
}

// blob finds a blob: put here and not yet published, described before, or on the server.
func (f *actFront) blob(ctx context.Context, sum [32]byte, fresh bool) (*ociFile, string, error) {
	f.mu.Lock()
	st, known := f.staged[sum], f.known[sum]
	if fresh {
		delete(f.known, sum)
		known = nil
	}
	f.mu.Unlock()
	if st != nil {
		return &st.file, st.tmp, nil
	}
	if known != nil {
		return known, "", nil
	}
	m, err := f.lookup(ctx, nil, [][32]byte{sum})
	if err != nil {
		return nil, "", err
	}
	for i := range m.blobs.files {
		if b := &m.blobs.files[i]; b.how != ociAbsent && b.path == actPath(actCASDir, sum) {
			b.sum = sum
			return b, "", nil
		}
	}
	return nil, "", fs.ErrNotExist
}

func (f *actFront) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/_zeros3/stats" {
		st := f.snapshot()
		writeSyncJSON(w, http.StatusOK, st)
		return
	}
	dir, name := path.Split(r.URL.Path)
	kind := path.Base(dir)
	sum, ok := actSumOf(name)
	if !ok || kind != "ac" && kind != "cas" {
		http.Error(w, "not an action or a blob", http.StatusNotFound)
		return
	}
	switch {
	case r.Method == http.MethodGet && kind == "ac":
		f.getResult(w, r, sum)
	case (r.Method == http.MethodGet || r.Method == http.MethodHead) && kind == "cas":
		f.getBlob(w, r, sum)
	case r.Method == http.MethodPut && f.cfg.ReadOnly:
		http.Error(w, "this cache is read-only", http.StatusForbidden)
	case r.Method == http.MethodPut && kind == "ac":
		f.putResult(w, r, sum)
	case r.Method == http.MethodPut && kind == "cas":
		f.putBlob(w, r, sum)
	case r.Method == http.MethodHead && kind == "ac":
		http.Error(w, "use GET", http.StatusMethodNotAllowed)
	default:
		http.Error(w, "no such operation", http.StatusMethodNotAllowed)
	}
}

func (f *actFront) snapshot() ActionsStats {
	var st ActionsStats
	for _, x := range []struct{ to, from *int64 }{{&st.ResultGets, &f.stats.ResultGets}, {&st.ResultHits, &f.stats.ResultHits},
		{&st.ResultPuts, &f.stats.ResultPuts}, {&st.Refused, &f.stats.Refused}, {&st.Kept, &f.stats.Kept}, {&st.BlobGets, &f.stats.BlobGets},
		{&st.BlobHits, &f.stats.BlobHits}, {&st.BlobPuts, &f.stats.BlobPuts}, {&st.BlobPutBytes, &f.stats.BlobPutBytes},
		{&st.BlobGetBytes, &f.stats.BlobGetBytes}, {&st.Lookups, &f.stats.Lookups}, {&st.LookupMicros, &f.stats.LookupMicros},
		{&st.Commits, &f.stats.Commits}, {&st.CommitMicros, &f.stats.CommitMicros}, {&st.Chunks.SentBytes, &f.c.stats.SentBytes},
		{&st.Chunks.SentWire, &f.c.stats.SentWire}, {&st.Chunks.SentChunks, &f.c.stats.SentChunks}, {&st.Chunks.FetchedBytes, &f.c.stats.FetchedBytes},
		{&st.Chunks.FetchedWire, &f.c.stats.FetchedWire}, {&st.Chunks.CachedBytes, &f.c.stats.CachedBytes}, {&st.Chunks.MessageBytes, &f.c.stats.MessageBytes}} {
		*x.to = atomic.LoadInt64(x.from)
	}
	st.Published = atomic.LoadUint64(&f.stats.Published)
	return st
}

func (f *actFront) getResult(w http.ResponseWriter, r *http.Request, key [32]byte) {
	atomic.AddInt64(&f.stats.ResultGets, 1)
	m, err := f.lookup(r.Context(), [][32]byte{key}, nil)
	if err != nil {
		f.warn("lookup: %v", err)
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	a := m.actions[0]
	if a.how != actHit {
		http.Error(w, "no result", http.StatusNotFound)
		return
	}
	atomic.AddInt64(&f.stats.ResultHits, 1)
	if !f.cfg.ReadOnly {
		f.mu.Lock()
		f.used[key] = true
		f.mu.Unlock()
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.Itoa(len(a.result)))
	w.Write(a.result)
}

func (f *actFront) getBlob(w http.ResponseWriter, r *http.Request, sum [32]byte) {
	atomic.AddInt64(&f.stats.BlobGets, 1)
	if sum == actEmpty {
		atomic.AddInt64(&f.stats.BlobHits, 1)
		w.Header().Set("Content-Length", "0")
		return
	}
	b, tmp, err := f.blob(r.Context(), sum, false)
	if errors.Is(err, fs.ErrNotExist) {
		http.Error(w, "no such blob", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	atomic.AddInt64(&f.stats.BlobHits, 1)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.FormatInt(b.size, 10))
	if r.Method == http.MethodHead {
		return
	}
	p := &ociProof{w: w, h: sha256.New()}
	if tmp != "" { // not yet published: the local file, which was checked when it came
		in, err := os.Open(tmp)
		if err == nil {
			_, err = io.Copy(p, io.LimitReader(in, b.size))
			in.Close()
		}
		if err == nil {
			err = p.finish(sum)
		}
		if err != nil {
			f.warn("blob %x: %v", sum, err)
		}
		atomic.AddInt64(&f.stats.BlobGetBytes, b.size)
		return
	}
	out := &actCounted{w: w}
	p.w = out
	err = f.c.stream(r.Context(), b, 0, b.size, p)
	if err != nil && out.n == 0 { // nothing has left: once more, as the head describes it now
		if b, _, err = f.blob(r.Context(), sum, true); err == nil { // same digest, same size
			p = &ociProof{w: out, h: sha256.New()}
			err = f.c.stream(r.Context(), b, 0, b.size, p)
		}
	}
	if err == nil {
		err = p.finish(sum)
	}
	if err != nil {
		f.warn("blob %x: %v", sum, err) // the client sees a short answer
		return
	}
	atomic.AddInt64(&f.stats.BlobGetBytes, b.size)
}

// actCounted counts what was written to a client.
type actCounted struct {
	w http.ResponseWriter
	n int64
}

func (c *actCounted) Write(b []byte) (int, error) {
	n, err := c.w.Write(b)
	c.n += int64(n)
	return n, err
}

func (f *actFront) putBlob(w http.ResponseWriter, r *http.Request, sum [32]byte) {
	atomic.AddInt64(&f.stats.BlobPuts, 1)
	if r.ContentLength > f.cfg.MaxBlob {
		http.Error(w, "blob too large", http.StatusRequestEntityTooLarge)
		return
	}
	tmp, err := os.CreateTemp(f.cfg.Dir+"/staging", "blob-*")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	keep := false
	defer func() {
		if !keep {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), io.LimitReader(r.Body, f.cfg.MaxBlob+1))
	if err != nil || n > f.cfg.MaxBlob || r.ContentLength >= 0 && n != r.ContentLength {
		http.Error(w, "the blob did not arrive whole", http.StatusBadRequest)
		return
	}
	if [32]byte(h.Sum(nil)) != sum {
		http.Error(w, "the bytes do not have this digest", http.StatusBadRequest)
		return
	}
	atomic.AddInt64(&f.stats.BlobPutBytes, n)
	if n == 0 {
		return
	}
	f.mu.Lock()
	st, known := f.staged[sum], f.known[sum]
	f.mu.Unlock()
	if st != nil || known != nil && known.size == n { // a repeated put
		return
	}
	file, src, err := actCut(tmp, n, sum)
	if err == nil && len(src) > 0 {
		err = f.c.send(r.Context(), src, slices.Collect(maps.Keys(src)), true)
	}
	if err != nil {
		f.warn("put %x: %v", sum, err)
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	keep = true
	tmp.Close()
	f.mu.Lock()
	if old := f.staged[sum]; old != nil {
		os.Remove(tmp.Name())
	} else {
		f.staged[sum] = &actStaged{file: file, src: src, tmp: tmp.Name()}
	}
	f.mu.Unlock()
	f.poke()
}

func (f *actFront) poke() {
	select {
	case f.wake <- struct{}{}:
	default:
	}
}

func (f *actFront) putResult(w http.ResponseWriter, r *http.Request, key [32]byte) {
	atomic.AddInt64(&f.stats.ResultPuts, 1)
	body, err := io.ReadAll(io.LimitReader(r.Body, actMaxResult+1))
	if err != nil || len(body) > actMaxResult {
		http.Error(w, "result too large or cut short", http.StatusBadRequest)
		return
	}
	if _, err := parseActionResult(body); err != nil {
		atomic.AddInt64(&f.stats.Refused, 1)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	p := &actPending{key: key, result: body, done: make(chan struct{})}
	f.mu.Lock()
	f.pending = append(f.pending, p)
	f.mu.Unlock()
	f.poke()
	select {
	case <-p.done:
	case <-r.Context().Done():
		return
	}
	switch {
	case p.err != nil:
		http.Error(w, p.err.Error(), http.StatusServiceUnavailable)
	case p.out.Status == "incomplete":
		atomic.AddInt64(&f.stats.Refused, 1)
		http.Error(w, "the result names blobs that the cache does not have: "+strings.Join(p.out.Missing, " "), http.StatusBadRequest)
	case p.out.Status == "kept":
		atomic.AddInt64(&f.stats.Kept, 1)
	}
}

// committer publishes what was put: every commit takes all results and blobs that wait.
func (f *actFront) committer() {
	defer close(f.stopped)
	usedAt := time.Now()
	for {
		f.mu.Lock()
		waiting, staged, used := len(f.pending), len(f.staged), len(f.used)
		f.mu.Unlock()
		if waiting == 0 {
			var timer <-chan time.Time
			switch {
			case staged > 0:
				timer = time.After(actFlushIdle)
			case used > 0:
				timer = time.After(max(time.Until(usedAt.Add(actUsedEvery)), time.Millisecond))
			}
			select {
			case <-f.quit:
				f.commitNow(true)
				return
			case <-f.wake:
				continue
			case <-timer:
				if staged == 0 {
					usedAt = time.Now()
				}
			}
		}
		f.commitNow(false)
	}
}

// commitNow makes one commit of what waits.
func (f *actFront) commitNow(final bool) {
	f.mu.Lock()
	pending := f.pending
	if len(pending) > actMaxNames {
		pending = pending[:actMaxNames]
	}
	f.pending = f.pending[len(pending):]
	set := &actSet{}
	src := map[[32]byte]ociSrc{}
	var blobs [][32]byte
	inline := int64(0)
	for sum, st := range f.staged {
		if len(blobs) >= 8*actMaxNames || inline+int64(len(st.file.data)) > ociInlineSum {
			break
		}
		blobs, inline = append(blobs, sum), inline+int64(len(st.file.data))
		set.blobs.files = append(set.blobs.files, st.file)
		maps.Copy(src, st.src)
	}
	for _, p := range pending {
		set.actions = append(set.actions, actEntry{key: p.key, result: p.result})
	}
	if len(f.used) <= 16*actMaxNames {
		for k := range f.used {
			set.used = append(set.used, k)
		}
		clear(f.used)
	}
	f.mu.Unlock()
	if len(set.blobs.files)+len(set.actions)+len(set.used) == 0 {
		return
	}
	t0 := time.Now()
	res, err := f.commit(set, src, 0, 0)
	atomic.AddInt64(&f.stats.Commits, 1)
	atomic.AddInt64(&f.stats.CommitMicros, time.Since(t0).Microseconds())
	if err == nil && len(res.Results) != len(pending) {
		err = errors.New("the server answered for other results")
	}
	f.mu.Lock()
	if err != nil {
		f.warn("commit: %v", err)
		for _, k := range set.used {
			f.used[k] = true
		}
	} else {
		atomic.StoreUint64(&f.stats.Published, res.Generation)
		for i, sum := range blobs {
			st := f.staged[sum]
			delete(f.staged, sum)
			os.Remove(st.tmp)
			if len(f.known) < actKnownMax {
				x := set.blobs.files[i]
				f.known[sum] = &x
			}
		}
	}
	f.mu.Unlock()
	for i, p := range pending {
		if p.err = err; err == nil {
			p.out = res.Results[i]
		}
		close(p.done)
	}
	if !final && len(pending) > 0 {
		f.poke() // more may have come meanwhile
	}
}

// commit sends one commit, and the chunks the server asks for again.
func (f *actFront) commit(set *actSet, src map[[32]byte]ociSrc, trim time.Duration, most int64) (res ActionsCommit, err error) {
	body := set.encode()
	if len(body) > actMaxMessage {
		return res, errors.New("too much for one commit")
	}
	q := []string{"keep", strconv.Itoa(f.cfg.Keep)}
	if trim > 0 {
		q = append(q, "trim", strconv.FormatInt(int64(trim/time.Second), 10))
	}
	if most > 0 {
		q = append(q, "max", strconv.FormatInt(most, 10))
	}
	for round := 0; ; round++ {
		resp, data, err := f.cfg.Peer.signAndDo(f.ctx, http.MethodPost, f.query(q...), body, map[string]string{"Content-Type": "application/octet-stream"})
		if err != nil {
			return res, err
		}
		atomic.AddInt64(&f.c.stats.MessageBytes, int64(len(body)))
		if resp.StatusCode != http.StatusOK {
			return res, nativeError(resp, data)
		}
		res = ActionsCommit{}
		if err := json.Unmarshal(data, &res); err != nil {
			return res, err
		}
		if res.Status != "missing" {
			return res, nil
		}
		if round == 5 {
			return res, fmt.Errorf("the server still lacks %d chunks", len(res.Missing))
		}
		var again [][32]byte
		for _, d := range res.Missing {
			sum, err := decodeHexSHA256(d.SHA256)
			if x, ok := src[sum]; err != nil || !ok || x.n != d.Length {
				return res, errors.New("the server asks for a chunk that was not offered")
			}
			again = append(again, sum)
		}
		if err := f.c.send(f.ctx, src, again, false); err != nil {
			return res, err
		}
	}
}

// close publishes what waits and stops the committer.
func (f *actFront) close() {
	select {
	case <-f.quit:
	default:
		close(f.quit)
	}
	<-f.stopped
}

// serve answers on listen until ctx ends.
func (f *actFront) serve(ctx context.Context, listen string, public bool) error {
	host, _, err := net.SplitHostPort(listen)
	if err != nil {
		return err
	}
	if ip := net.ParseIP(host); !public && host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return fmt.Errorf("%s can be reached from elsewhere and the cache has no users; -public allows it", listen)
	}
	if _, err := f.lookup(ctx, nil, nil); err != nil {
		return err
	}
	l, err := net.Listen("tcp", listen)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "zeros3 actions: cache on http://%s\n", l.Addr())
	if !f.cfg.ReadOnly && (f.cfg.Trim > 0 || f.cfg.Max > 0) {
		go func() {
			for tick := time.NewTicker(time.Hour); ; {
				if res, err := f.commit(&actSet{}, nil, f.cfg.Trim, f.cfg.Max); err != nil {
					f.warn("trim: %v", err)
				} else {
					f.warn("trim: %d results, %d blobs", res.TrimmedActions, res.TrimmedBlobs)
				}
				select {
				case <-ctx.Done():
					tick.Stop()
					return
				case <-tick.C:
				}
			}
		}()
	}
	srv := &http.Server{Handler: f, ReadHeaderTimeout: 30 * time.Second, IdleTimeout: 2 * time.Minute}
	go func() {
		<-ctx.Done()
		end, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(end)
	}()
	if err := srv.Serve(l); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

const actionsUsage = `usage: zeros3 actions COMMAND [flags]
A cache of build actions' results and the blobs they name (Bazel's remote cache), kept as generations of a file tree
on a running server. A result is offered only while every blob it names is there.
  create                  a new, empty cache; prints the ID of its tree
  serve -tree ID          Bazel's HTTP cache protocol on -listen: bazel build --remote_cache=http://ADDRESS
  status -tree ID         the head generation, as JSON
  verify -tree ID         read every blob, walk every result's closure; exit 1 if anything is wrong
  trim -tree ID           drop results unused for -trim-days, and what then fits under -max-mib
Every generation is laid out as Bazel's sharded disk cache: ac/xx/HASH, cas/xx/HASH.
`

func runActions(args []string) {
	if len(args) == 0 || !slices.Contains([]string{"create", "serve", "status", "verify", "trim"}, args[0]) {
		fmt.Fprint(os.Stderr, actionsUsage)
		os.Exit(2)
	}
	cmd := args[0]
	f := flag.NewFlagSet("actions "+cmd, flag.ExitOnError)
	endpoint := f.String("endpoint", "http://127.0.0.1:9000", "ZeroS3 endpoint base URL")
	accessKey := f.String("access-key", defaultAccessKeyID, "access key ID (default: AWS_ACCESS_KEY_ID)")
	secretKey := f.String("secret-key", defaultSecretAccessKey, "secret access key (default: AWS_SECRET_ACCESS_KEY)")
	region := f.String("region", defaultRegion, "SigV4 region (default: AWS_REGION)")
	cfg := actionsConfig{Log: os.Stderr, MaxBlob: 4 << 30}
	listen, public, cacheMiB, days, maxMiB := "127.0.0.1:9092", false, int64(1024), 0.0, int64(0)
	if cmd != "create" {
		f.StringVar(&cfg.Tree, "tree", "", "the cache: ID of its file tree")
		f.Uint64Var(&cfg.Gen, "gen", 0, "read exactly this generation and accept no puts (0: the head)")
	}
	if cmd == "serve" || cmd == "trim" {
		f.Float64Var(&days, "trim-days", days, "drop results that no build used for this long (0: never); serve trims every hour")
		f.Int64Var(&maxMiB, "max-mib", maxMiB, "then drop the least recently used results until what the rest name fits (0: no bound)")
		f.IntVar(&cfg.Keep, "keep", 16, "after a commit, keep only this many newest generations (0: all)")
	}
	if cmd == "serve" {
		f.StringVar(&listen, "listen", listen, "address of the cache")
		f.BoolVar(&public, "public", false, "allow an address other hosts can reach")
		f.StringVar(&cfg.Dir, "dir", "", "local directory for puts and chunks seen before (default: zeros3-actions/ID in the user's cache directory)")
		f.Int64Var(&cacheMiB, "cache-mib", cacheMiB, "chunks kept in -dir (0: none)")
		f.BoolVar(&cfg.ReadOnly, "readonly", false, "accept no puts")
		f.IntVar(&cfg.Mbit, "wire-link-mbit", -1, "rate of the link, which decides whether transfers are compressed (-1: measure; 0: never)")
		f.BoolVar(&cfg.Verbose, "v", false, "report on standard error")
	}
	f.Parse(args[1:])
	applyCredentialEnvFallback(f, accessKey, secretKey, region)
	cfg.Peer = syncClientConfig{Endpoint: *endpoint, Creds: Credentials{AccessKeyID: *accessKey, SecretAccessKey: *secretKey}, Region: *region}
	fail := func(err error) {
		fmt.Fprintf(os.Stderr, "zeros3: actions %s: %v\n", cmd, err)
		os.Exit(1)
	}
	if f.NArg() != 0 || cmd != "create" && cfg.Tree == "" || days < 0 || days > 1e4 || maxMiB < 0 || cfg.Keep < 0 || cacheMiB < 0 {
		fmt.Fprint(os.Stderr, actionsUsage)
		os.Exit(2)
	}
	cfg.Trim, cfg.Max, cfg.CacheBytes = time.Duration(days*24*float64(time.Hour)), maxMiB<<20, cacheMiB<<20
	do := func(method, q string, body []byte) []byte {
		resp, data, err := cfg.Peer.signAndDoLimit(context.Background(), method, q, body, nil, actMaxMessage+1<<20)
		if err == nil && resp.StatusCode != http.StatusOK {
			err = nativeError(resp, data)
		}
		if err != nil {
			fail(err)
		}
		return data
	}
	switch cmd {
	case "create":
		var res ActionsCommit
		if err := json.Unmarshal(do(http.MethodPost, zeros3ActionsPath+"?create=1", nil), &res); err != nil {
			fail(err)
		}
		fmt.Println(res.Tree)
	case "status":
		fr := &actFront{cfg: cfg}
		m, err := parseActSet(do(http.MethodGet, fr.query("generation", strconv.FormatUint(cfg.Gen, 10)), nil))
		if err != nil {
			fail(err)
		}
		volPrint(map[string]any{"tree": cfg.Tree, "generation": m.blobs.gen, "commitment": hex.EncodeToString(m.blobs.commit[:])})
	case "verify":
		fr := &actFront{cfg: cfg}
		var out ActionsVerify
		if err := json.Unmarshal(do(http.MethodGet, fr.query("generation", strconv.FormatUint(cfg.Gen, 10), "verify", "1"), nil), &out); err != nil {
			fail(err)
		}
		volPrint(out)
		if !out.OK {
			os.Exit(1)
		}
	case "trim":
		if cfg.Trim == 0 && cfg.Max == 0 {
			fail(errors.New("give -trim-days or -max-mib"))
		}
		fr := &actFront{cfg: cfg}
		q := []string{"keep", strconv.Itoa(cfg.Keep)}
		if cfg.Trim > 0 {
			q = append(q, "trim", strconv.FormatInt(int64(cfg.Trim/time.Second), 10))
		}
		if cfg.Max > 0 {
			q = append(q, "max", strconv.FormatInt(cfg.Max, 10))
		}
		var res ActionsCommit
		if err := json.Unmarshal(do(http.MethodPost, fr.query(q...), (&actSet{}).encode()), &res); err != nil {
			fail(err)
		}
		volPrint(res)
	case "serve":
		if cfg.Dir == "" {
			base, err := os.UserCacheDir()
			if err != nil {
				fail(err)
			}
			cfg.Dir = base + "/zeros3-actions/" + path.Base(cfg.Tree)
		}
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		fr, err := newActFront(ctx, cfg)
		if err != nil {
			fail(err)
		}
		err = fr.serve(ctx, listen, public)
		fr.close()
		if cfg.Verbose {
			b, _ := json.Marshal(fr.snapshot())
			fmt.Fprintf(os.Stderr, "zeros3 actions: %s\n", b)
		}
		if err != nil {
			fail(err)
		}
	}
}
