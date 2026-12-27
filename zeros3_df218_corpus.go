package main

// =============================================================================
// 16zj5. Training corpora: generations of samples with identities, orders and lineage (`zeros3 corpus`, DF218)
//
// A training job does not want files. It wants samples, the same ones in the same order when it starts again, a part of them
// for each of several workers, another order in each epoch, and to know which data a model saw. Files of a dataset are stored
// exactly already; what nobody holds is which samples a generation has, which bytes each one is, and how a reader goes through them.
//
// Root. A corpus is a file tree (section 16za), and a generation of the corpus one generation of the tree:
//
//	corpus.json                   head: the pages in order, the splits, the sources and the parents
//	pages/<SHA-256>.jsonl         samples in their canonical order, a page a few thousand of them
//	data/<path>                   the items the samples lie in, byte for byte: shards, files, lines; taken by reference, not copied
//
// So retention, transfer, captures, owners, archives and collection need nothing new: a generation holds its data as any tree does,
// and outlives the dataset, capture or tree it was made from. No store feature, root kind or journal record is new.
//
// Identity. A sample is a set of named parts (WebDataset's convention: 000123.jpg and 000123.json are the parts jpg and json of the
// sample 000123). Its ID is the SHA-256 of
//
//	"zeros3-sample 1\n" then, for each part in byte order of names: name "\n" decimal length "\n" bytes
//
// so it is the same wherever the bytes lie, in which shard, under which key: two samples with one ID are the same data. A record says
// where the parts lie: [name, item, offset, length], the item by its place in the page's list of items with their SHA-256 and size.
//
// Membership. The root of a generation is the SHA-256 of
//
//	"zeros3-corpus 1\n" "split " canonical JSON of the splits "\n" and, for each page in order, "page " SHA-256 " " samples "\n"
//
// A reader that trusts a root proves that a sample is in that generation, at that place, with the head and one page, and the bytes
// against the ID: code/verify.py does so without this program. Lineage (sources, parents, a declared derivation) is in the head
// beside the root, not in it: the same samples built by two histories have the same root.
//
// Order. Records are in the order of their items' paths, and of their place in an item. Pages end after a sample whose ID, read as a
// number, is divisible by cpPageTarget, or after cpPageMax samples since the last end. An end depends on nothing before the last one,
// so a change rewrites the pages it falls in and stops at the next end both orders share. A build with a base reads only those pages
// and the head, and indexes only items that are new: those that a change of its source names, by a comparison of the two catalogs
// or trees that leaves out what both share, or else by version.
//
// Reading. A plan is a split, a shuffle (none; global: by a keyed hash of the ID; window: pages by a keyed hash of their first ID,
// then the samples of window consecutive pages by the hash), a seed, an epoch, and a rank of a world: rank r takes positions r,
// r+world, ... The same plan of the same generation is the same sequence anywhere, and a sample keeps its place relative to the
// others when samples come and go (global), or keeps its page (window). A split by hash puts a sample where its ID says, so a
// generation that adds samples moves none from one split to another, and two copies of the same data are always in the same split.
// The stream is a tar of WebDataset's form; a key that would repeat the one before it gets ~POSITION.
//
//	POST /_zeros3/v1/corpus                                       CorpusBuild
//	GET  /_zeros3/v1/corpus?tree=[&generation=]&...plan...&format=tar|index[&from=][&count=][&meta=1]
//	GET  /_zeros3/v1/corpus/show | verify | diff | sample?tree=[&generation=]...
//
// Prior art: WebDataset (tar shards, keys by name, shuffle buffers that a seed fixes only with one worker); Hugging Face's datasets and Xet
// (content-defined chunks below files, which find equal bytes, not equal samples); Seneca (FAST'26), which serves cached samples in place of
// missing ones and keeps each epoch's membership but not its order. Here the order is a function of the generation and the plan.
// =============================================================================

import (
	"archive/tar"
	"bufio"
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
	"net/http"
	"net/url"
	"os"
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	zeros3CorpusPath = "/_zeros3/v1/corpus"
	corpusAPI        = 1
	corpusFormat     = "zeros3-corpus"
	corpusHead       = "corpus.json"
	corpusPages      = "pages/"
	corpusData       = "data/"
	corpusSampleV    = "zeros3-sample 1\n"
	corpusRootV      = "zeros3-corpus 1\n"
	corpusOrderV     = "zeros3-order 1"
	corpusPartsMax   = 256
	corpusKeyMax     = 4096
	corpusSourcesMax = 64
	corpusLineMax    = 64 << 20 // bytes of one line sample
	corpusWindowMax  = 4096
)

// Bounds; variables so that tests can move them.
var (
	cpPageTarget = uint64(2048) // a page ends after a sample whose ID is divisible by this
	cpPageMax    = 8192         // ... or after so many samples since the last end
)

var errCorpus = errors.New("corpus")

func cpErr(format string, a ...any) error {
	return fmt.Errorf("%w: corpus: "+format, append([]any{errVolumeArgument}, a...)...)
}

// ---- generations ------------------------------------------------------------------------

// CorpusHeadFile is corpus.json.
type CorpusHeadFile struct {
	Format     string            `json:"format"`
	Version    int               `json:"version"`
	Root       string            `json:"root"`
	Samples    int64             `json:"samples"`
	Bytes      int64             `json:"bytes"` // of the samples' parts
	Items      int64             `json:"items"`
	ItemBytes  int64             `json:"item_bytes"`
	Mode       string            `json:"samples_from"` // tar, lines, files or auto
	Split      CorpusSplit       `json:"split"`
	Pages      []CorpusPage      `json:"pages"`
	Sources    []CorpusSourceRef `json:"sources"`
	Parents    []CorpusRef       `json:"parents,omitempty"`
	Derivation map[string]string `json:"derivation,omitempty"`
}

// CorpusPage is one page as the head lists it.
type CorpusPage struct {
	SHA256  string `json:"sha256"`
	Samples int    `json:"samples"`
	Bytes   int64  `json:"bytes"`
	First   string `json:"first"`    // the path of the item of its first sample
	FirstID string `json:"first_id"` // and its ID
}

func (p *CorpusPage) path() string { return corpusPages + p.SHA256 + ".jsonl" }

// CorpusSplit says which split a sample is in. By hash: the first eight bytes of SHA-256("zeros3-split\x00" seed "\x00" ID) as a
// number modulo the sum of the weights; by dir: the first directory of the item's path below its source.
type CorpusSplit struct {
	By    string        `json:"by,omitempty"` // hash, dir, or nothing: one split, all
	Seed  string        `json:"seed,omitempty"`
	Parts []CorpusShare `json:"parts,omitempty"`
}

type CorpusShare struct {
	Name   string `json:"name"`
	Weight uint64 `json:"weight"`
}

// CorpusRef names a generation of a corpus and what it was to this one.
type CorpusRef struct {
	Tree       string `json:"tree"`
	Generation uint64 `json:"generation"`
	Root       string `json:"root,omitempty"`
	Relation   string `json:"relation,omitempty"` // base (an earlier generation), derived (samples were taken from it), declared
}

// CorpusSource is where samples are taken from: one immutable root.
type CorpusSource struct {
	Name     string   `json:"name,omitempty"`     // data/NAME/... when there are several
	Snapshot string   `json:"snapshot,omitempty"` // a snapshot ID
	Capture  string   `json:"capture,omitempty"`  // SERIES@N: its member with objects (a dataset's version)
	Member   string   `json:"member,omitempty"`
	Tree     string   `json:"tree,omitempty"`
	Corpus   string   `json:"corpus,omitempty"` // a corpus: its samples, in its order, by reference
	Gen      uint64   `json:"generation,omitempty"`
	Prefix   string   `json:"prefix,omitempty"` // below a snapshot's keys, or a tree's directory
	Splits   []string `json:"splits,omitempty"` // of a corpus: only these
}

// CorpusSourceRef is a source as it was resolved.
type CorpusSourceRef struct {
	CorpusSource
	Bucket     string `json:"bucket,omitempty"`
	SnapshotID string `json:"snapshot_id,omitempty"`
	Commitment string `json:"commitment,omitempty"`
	Root       string `json:"root,omitempty"` // of a corpus
	Items      int64  `json:"items"`
}

// CorpusBuild asks for a generation.
type CorpusBuild struct {
	Version    int               `json:"corpus_version"`
	Tree       string            `json:"tree"`
	Create     bool              `json:"create,omitempty"`
	Expect     uint64            `json:"expect,omitempty"` // the head it must follow
	Sources    []CorpusSource    `json:"sources"`
	Samples    string            `json:"samples,omitempty"` // auto (default), tar, lines, files
	Split      *CorpusSplit      `json:"split,omitempty"`   // none: the base's, or one split
	Parents    []CorpusRef       `json:"parents,omitempty"` // declared besides base and sources
	Derivation map[string]string `json:"derivation,omitempty"`
	Fresh      bool              `json:"fresh,omitempty"` // no base: index everything
	DryRun     bool              `json:"dry_run,omitempty"`
}

// CorpusBuilt is the answer.
type CorpusBuilt struct {
	Status       string `json:"status"` // committed, unchanged, planned
	Tree         string `json:"tree"`
	Generation   uint64 `json:"generation"`
	Commitment   string `json:"commitment,omitempty"`
	Root         string `json:"root"`
	Samples      int64  `json:"samples"`
	Items        int64  `json:"items"`
	Base         uint64 `json:"base,omitempty"`
	Compared     string `json:"compared,omitempty"` // how the sources were compared with the base's: catalog, tree, versions, none
	ItemsIndexed int    `json:"items_indexed"`
	BytesIndexed int64  `json:"bytes_indexed"`
	ItemsGone    int    `json:"items_removed"`
	ItemsMoved   int    `json:"items_moved,omitempty"` // their samples taken from the base: the same bytes elsewhere
	PagesRead    int    `json:"pages_read"`
	PagesWritten int    `json:"pages_written"`
	PagesKept    int    `json:"pages_kept"`
	SamplesAdded int64  `json:"samples_added"`
	SamplesGone  int64  `json:"samples_removed"`
	Pages        int    `json:"pages"`
	IndexBytes   int64  `json:"index_bytes"` // head and pages
	Millis       int64  `json:"ms"`
}

// ---- records and pages ------------------------------------------------------------------

// cpItem is a file that samples lie in.
type cpItem struct {
	Path    string `json:"path"` // below data/
	SHA256  string `json:"sha256"`
	Size    int64  `json:"size"`
}

// cpRec is a sample. Its parts name items by pointer while it is in memory, by place in a page's list in the file.
type cpRec struct {
	id    [32]byte
	key   string
	parts []cpPart
	at    string // canonical: the least path of its items
	page  int    // of a generation that was read: its page
}

type cpPart struct {
	name   string
	item   *cpItem
	off, n int64
}

func (r *cpRec) bytes() (n int64) {
	for _, p := range r.parts {
		n += p.n
	}
	return n
}

// cpSampleID hashes the parts, given in byte order of their names.
func cpSampleID(names []string, data [][]byte) (id [32]byte) {
	h := sha256.New()
	h.Write([]byte(corpusSampleV))
	for i := range names {
		fmt.Fprintf(h, "%s\n%d\n", names[i], len(data[i]))
		h.Write(data[i])
	}
	h.Sum(id[:0])
	return id
}

// cpEnds reports whether a page ends after a sample.
func cpEnds(id [32]byte) bool { return binary.BigEndian.Uint64(id[:8])%cpPageTarget == 0 }

type cpPageHeadJSON struct {
	Items []cpItem `json:"items"`
}

// cpEncodePage writes records as a page: the line of items, then a line a sample.
func cpEncodePage(recs []*cpRec) []byte {
	var items []cpItem
	at := map[*cpItem]int{}
	for _, r := range recs {
		for _, p := range r.parts {
			if _, ok := at[p.item]; !ok {
				at[p.item] = len(items)
				items = append(items, *p.item)
			}
		}
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.Encode(cpPageHeadJSON{items})
	for _, r := range recs {
		b.WriteString(`{"id":"`)
		b.WriteString(hex.EncodeToString(r.id[:]))
		b.WriteString(`","key":`)
		k, _ := json.Marshal(r.key)
		b.Write(bytes.ReplaceAll(k, []byte(`\u0026`), []byte("&")))
		b.WriteString(`,"parts":[`)
		for i, p := range r.parts {
			if i > 0 {
				b.WriteByte(',')
			}
			n, _ := json.Marshal(p.name)
			fmt.Fprintf(&b, "[%s,%d,%d,%d]", n, at[p.item], p.off, p.n)
		}
		b.WriteString("]}\n")
	}
	return b.Bytes()
}

// cpDecodePage reads a page. Items that several pages share are the same pointer through known, keyed by path and digest.
func cpDecodePage(b []byte, known map[cpItem]*cpItem) ([]*cpRec, error) {
	bad := func(why string, a ...any) ([]*cpRec, error) {
		return nil, fmt.Errorf("%w: a page is damaged: "+why, append([]any{errCorpus}, a...)...)
	}
	line, rest, _ := bytes.Cut(b, []byte("\n"))
	var h cpPageHeadJSON
	if err := json.Unmarshal(line, &h); err != nil {
		return bad("items: %v", err)
	}
	items := make([]*cpItem, len(h.Items))
	for i, x := range h.Items {
		if x.Path == "" || len(x.SHA256) != 64 || x.Size < 0 {
			return bad("item %d", i)
		}
		if p := known[x]; p != nil {
			items[i] = p
		} else {
			p = &cpItem{}
			*p = x
			known[x], items[i] = p, p
		}
	}
	var out []*cpRec
	for len(rest) > 0 {
		line, rest, _ = bytes.Cut(rest, []byte("\n"))
		var x struct {
			ID    string            `json:"id"`
			Key   string            `json:"key"`
			Parts [][]json.Number   `json:"-"`
			Raw   []json.RawMessage `json:"parts"`
		}
		if err := json.Unmarshal(line, &x); err != nil {
			return bad("%v", err)
		}
		r := &cpRec{key: x.Key}
		if s, err := hex.DecodeString(x.ID); err != nil || len(s) != 32 {
			return bad("ID %q", x.ID)
		} else {
			copy(r.id[:], s)
		}
		for _, raw := range x.Raw {
			var p []any
			d := json.NewDecoder(bytes.NewReader(raw))
			d.UseNumber()
			if err := d.Decode(&p); err != nil || len(p) != 4 {
				return bad("part of %s", x.ID)
			}
			name, ok := p[0].(string)
			var n [3]int64
			for k := range n {
				num, isNum := p[k+1].(json.Number)
				v, err := num.Int64()
				if !isNum || err != nil || v < 0 {
					ok = false
				}
				n[k] = v
			}
			if !ok || n[0] >= int64(len(items)) || n[1]+n[2] > items[n[0]].Size {
				return bad("part of %s", x.ID)
			}
			r.parts = append(r.parts, cpPart{name, items[n[0]], n[1], n[2]})
		}
		if len(r.parts) == 0 {
			return bad("%s has no parts", x.ID)
		}
		r.at = r.parts[0].item.Path
		for _, p := range r.parts[1:] {
			r.at = min(r.at, p.item.Path)
		}
		out = append(out, r)
	}
	return out, nil
}

// cpRoot computes a generation's root.
func cpRoot(split CorpusSplit, pages []CorpusPage) string {
	h := sha256.New()
	h.Write([]byte(corpusRootV))
	var sp bytes.Buffer
	enc := json.NewEncoder(&sp) // with < > & as they are
	enc.SetEscapeHTML(false)
	enc.Encode(split)
	fmt.Fprintf(h, "split %s", sp.Bytes()) // the encoder ends the line
	for _, p := range pages {
		fmt.Fprintf(h, "page %s %d\n", p.SHA256, p.Samples)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// cpCutter makes pages of records in canonical order.
type cpCutter struct {
	pend  []*cpRec
	pages []CorpusPage
	data  map[string][]byte // new pages by digest
}

func (c *cpCutter) add(r *cpRec) {
	if c.pend = append(c.pend, r); cpEnds(r.id) || len(c.pend) >= cpPageMax {
		c.cut()
	}
}

func (c *cpCutter) cut() {
	if len(c.pend) == 0 {
		return
	}
	b := cpEncodePage(c.pend)
	sum := sha256.Sum256(b)
	p := CorpusPage{SHA256: hex.EncodeToString(sum[:]), Samples: len(c.pend), Bytes: int64(len(b)), First: c.pend[0].at, FirstID: hex.EncodeToString(c.pend[0].id[:])}
	c.pages = append(c.pages, p)
	if c.data == nil {
		c.data = map[string][]byte{}
	}
	c.data[p.SHA256] = b
	c.pend = nil
}

// ---- splits -----------------------------------------------------------------------------

func (sp *CorpusSplit) check() error {
	switch sp.By {
	case "":
		if sp.Seed != "" || len(sp.Parts) > 0 {
			return cpErr("a split without by has neither seed nor parts")
		}
	case "dir":
		if sp.Seed != "" || len(sp.Parts) > 0 {
			return cpErr("a split by directory has neither seed nor parts")
		}
	case "hash":
		total := uint64(0)
		seen := map[string]bool{}
		for _, p := range sp.Parts {
			if p.Name == "" || seen[p.Name] || p.Weight == 0 || total+p.Weight < total || len(p.Name) > 256 {
				return cpErr("split %q: names are distinct and weights more than 0", p.Name)
			}
			seen[p.Name], total = true, total+p.Weight
		}
		if len(sp.Parts) < 1 {
			return cpErr("a split by hash has parts: NAME=WEIGHT,...")
		}
	default:
		return cpErr("a split is by hash or by dir, not %q", sp.By)
	}
	return nil
}

// of names the split of a record, given the head's sources.
func (sp *CorpusSplit) of(r *cpRec, names []string) string {
	switch sp.By {
	case "hash":
		total := uint64(0)
		for _, p := range sp.Parts {
			total += p.Weight
		}
		h := sha256.Sum256([]byte("zeros3-split\x00" + sp.Seed + "\x00" + hex.EncodeToString(r.id[:])))
		u := binary.BigEndian.Uint64(h[:8]) % total
		for _, p := range sp.Parts {
			if u < p.Weight {
				return p.Name
			}
			u -= p.Weight
		}
	case "dir":
		p := r.at
		for _, n := range names {
			if n != "" && strings.HasPrefix(p, n+"/") {
				p = p[len(n)+1:]
				break
			}
		}
		if dir, _, ok := strings.Cut(p, "/"); ok {
			return dir
		}
	}
	return ""
}

// parseCorpusSplit reads by=hash:NAME=W,NAME=W[:SEED] or dir.
func parseCorpusSplit(x string) (*CorpusSplit, error) {
	switch {
	case x == "":
		return nil, nil
	case x == "none":
		return &CorpusSplit{}, nil
	case x == "dir":
		return &CorpusSplit{By: "dir"}, nil
	}
	sp := &CorpusSplit{By: "hash"}
	parts, seed, _ := strings.Cut(x, ":")
	sp.Seed = seed
	for _, p := range strings.Split(parts, ",") {
		name, w, ok := strings.Cut(p, "=")
		n, err := strconv.ParseUint(w, 10, 64)
		if !ok || err != nil {
			return nil, cpErr("split %q is NAME=WEIGHT,...[:SEED], dir, or none", x)
		}
		sp.Parts = append(sp.Parts, CorpusShare{name, n})
	}
	return sp, sp.check()
}

// ---- samples out of items ---------------------------------------------------------------

var cpMetaName = regexp.MustCompile(`__[^/]*__($|/)`)

// cpKey splits a name as WebDataset does: the key is everything before the first dot of the last element.
func cpKey(p string) (key, ext string, ok bool) {
	dir, base := path.Split(p)
	i := strings.IndexByte(base, '.')
	if i <= 0 || i == len(base)-1 {
		return "", "", false
	}
	return dir + base[:i], strings.ToLower(base[i+1:]), true
}

func cpModeOf(mode, p string) string {
	if mode != "auto" {
		return mode
	}
	switch strings.ToLower(path.Ext(p)) {
	case ".tar":
		return "tar"
	case ".jsonl", ".ndjson":
		return "lines"
	}
	return "files"
}

// cpIndexTar reads the members of a tar item and groups them into samples. A part's bytes are hashed as they pass.
func cpIndexTar(it *cpItem, r io.Reader) ([]*cpRec, error) {
	cr := &countReader{r: r}
	tr := tar.NewReader(cr)
	var out []*cpRec
	var cur *cpRec
	var names []string
	var datas [][]byte
	flush := func() error {
		if cur == nil {
			return nil
		}
		order := make([]int, len(names))
		for i := range order {
			order[i] = i
		}
		slices.SortFunc(order, func(a, b int) int { return strings.Compare(names[a], names[b]) })
		var sn []string
		var sd [][]byte
		parts := make([]cpPart, len(order))
		for i, k := range order {
			if i > 0 && names[k] == sn[i-1] {
				return cpErr("%s: sample %q has part %q twice", it.Path, cur.key, names[k])
			}
			sn, sd = append(sn, names[k]), append(sd, datas[k])
			parts[i] = cur.parts[k]
		}
		cur.parts, cur.id = parts, cpSampleID(sn, sd)
		out = append(out, cur)
		cur, names, datas = nil, nil, nil
		return nil
	}
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, cpErr("%s is no tar: %v", it.Path, err)
		}
		if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeRegA || cpMetaName.MatchString(h.Name) {
			continue
		}
		key, ext, ok := cpKey(h.Name)
		if !ok {
			continue // WebDataset passes over names without an extension
		}
		at := cr.n
		data := make([]byte, h.Size)
		if _, err := io.ReadFull(tr, data); err != nil {
			return nil, cpErr("%s: %s: %v", it.Path, h.Name, err)
		}
		if cur != nil && cur.key != key {
			if err := flush(); err != nil {
				return nil, err
			}
		}
		if cur == nil {
			cur = &cpRec{key: key, at: it.Path}
		}
		if len(cur.parts) >= corpusPartsMax {
			return nil, cpErr("%s: sample %q has more than %d parts", it.Path, key, corpusPartsMax)
		}
		cur.parts, names, datas = append(cur.parts, cpPart{ext, it, at, h.Size}), append(names, ext), append(datas, data)
	}
	if err := flush(); err != nil {
		return nil, err
	}
	return out, nil
}

// cpIndexLines makes a sample of each line that is not empty: the part json (.jsonl, .ndjson) or txt, without its line end.
func cpIndexLines(it *cpItem, r io.Reader) ([]*cpRec, error) {
	name := "txt"
	if e := strings.ToLower(path.Ext(it.Path)); e == ".jsonl" || e == ".ndjson" {
		name = "json"
	}
	base := strings.TrimSuffix(it.Path, path.Ext(it.Path))
	br := bufio.NewReaderSize(r, 1<<20)
	var out []*cpRec
	at := int64(0)
	for n := 1; ; n++ {
		line, err := br.ReadSlice('\n')
		for err == bufio.ErrBufferFull {
			var more []byte
			more, err = br.ReadSlice('\n')
			line = append(slices.Clone(line), more...)
			if len(line) > corpusLineMax {
				return nil, cpErr("%s: line %d is longer than %d bytes", it.Path, n, corpusLineMax)
			}
		}
		if err != nil && err != io.EOF {
			return nil, err
		}
		body := bytes.TrimSuffix(bytes.TrimSuffix(line, []byte("\n")), []byte("\r"))
		if len(body) > 0 {
			r := &cpRec{key: fmt.Sprintf("%s/%d", base, n), at: it.Path, parts: []cpPart{{name, it, at, int64(len(body))}}}
			r.id = cpSampleID([]string{name}, [][]byte{body})
			out = append(out, r)
		}
		at += int64(len(line))
		if err == io.EOF {
			return out, nil
		}
	}
}

// ---- sources ------------------------------------------------------------------------------

// cpSrcItem is an item of a source: where it is to go, and where its bytes are.
type cpSrcItem struct {
	path    string // below data/
	from    ComposeSource
	size    int64
	version string // of a snapshot entry: the manifest; nothing for a tree's file
	e       *snapshotEntryV1
	rd      *FileTreeReader // of a tree's or corpus' file
	rpath   string
	gone    bool // in a change set: no longer there
}

// cpSource is a source opened for a build.
type cpSource struct {
	ref     CorpusSourceRef
	at      string // its name, with a slash, or nothing
	snap    *SnapshotView
	cat     *snapCatalog
	tree    *FileTreeReader
	corpus  *cpGen
	entries []snapshotEntryV1 // a snapshot's below the prefix, all, if read
}

func (x *cpSource) close() {
	if x.snap != nil {
		x.snap.Close()
	}
	if x.tree != nil {
		x.tree.Close()
	}
	if x.corpus != nil {
		x.corpus.close()
	}
}

func (s *Store) cpOpenSource(src CorpusSource, several bool) (_ *cpSource, err error) {
	x := &cpSource{ref: CorpusSourceRef{CorpusSource: src}}
	defer func() {
		if err != nil {
			x.close()
		}
	}()
	if several {
		if src.Name == "" || strings.ContainsAny(src.Name, "/\\") || src.Name == "." || src.Name == ".." || !utf8.ValidString(src.Name) {
			return nil, cpErr("each of several sources has a name without slashes")
		}
		x.at = src.Name + "/"
	} else if src.Name != "" {
		x.at = src.Name + "/"
	}
	kinds := 0
	for _, k := range []string{src.Snapshot, src.Capture, src.Tree, src.Corpus} {
		if k != "" {
			kinds++
		}
	}
	if kinds != 1 {
		return nil, cpErr("a source is one of a snapshot, a capture, a tree and a corpus")
	}
	if src.Prefix != "" && (src.Capture != "" || src.Corpus != "") || len(src.Splits) > 0 && src.Corpus == "" || src.Member != "" && src.Capture == "" ||
		src.Gen != 0 && src.Tree == "" && src.Corpus == "" {
		return nil, cpErr("a source has a field of another kind")
	}
	id := src.Snapshot
	if src.Capture != "" {
		series, gen, err := captureArg(src.Capture)
		if err != nil {
			return nil, cpErr("capture %q: %v", src.Capture, err)
		}
		v, err := s.datasetAtLight(series, gen, src.Member)
		if err != nil {
			return nil, err
		}
		x.ref.Capture, x.ref.Commitment = v.name, v.c.Commitment
		id, x.ref.Prefix = v.m.ID, v.m.listPrefix()
		x.ref.Bucket = v.m.Bucket
		v.side.hold.close() // the snapshot's own pin holds it from here
	}
	switch {
	case id != "":
		v := &SnapshotView{s: s, unpin: s.snapPin(id)}
		x.snap, x.ref.SnapshotID = v, id
		if x.cat, err = s.snapCatalogAt(id); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		} else if err != nil {
			return nil, fmt.Errorf("%w: snapshot %s", errNoSuchSnapshot, id)
		}
		if x.cat != nil {
			x.ref.Bucket = x.cat.bucket
			if !strings.HasPrefix(src.Prefix, x.cat.prefix) && src.Capture == "" {
				// keys below the prefix only; the catalog covers more
			}
		}
	case src.Tree != "":
		if x.tree, err = s.FileTreeOpenReader(src.Tree, src.Gen); err != nil {
			return nil, err
		}
		x.ref.Gen, x.ref.Commitment = x.tree.root.Gen, hex.EncodeToString(x.tree.root.commit[:])
		x.ref.Prefix = strings.Trim(src.Prefix, "/")
	default:
		if x.corpus, err = s.cpOpen(src.Corpus, src.Gen); err != nil {
			return nil, err
		}
		x.ref.Gen, x.ref.Root, x.ref.Commitment = x.corpus.root.Gen, x.corpus.head.Root, hex.EncodeToString(x.corpus.root.commit[:])
	}
	return x, nil
}

// all lists every item of a snapshot or tree source in path order.
func (x *cpSource) all(s *Store) ([]cpSrcItem, error) {
	var out []cpSrcItem
	switch {
	case x.snap != nil:
		d, err := s.readSnapshot(x.ref.SnapshotID)
		if err != nil {
			return nil, err
		}
		x.ref.Bucket = d.SourceBucket
		for i := range d.Entries {
			e := &d.Entries[i]
			if !strings.HasPrefix(e.Key, x.ref.Prefix) || dsHidden(e.Key[len(x.ref.Prefix):]) {
				continue
			}
			out = append(out, x.snapItem(e))
		}
	case x.tree != nil:
		err := x.tree.Walk(x.ref.Prefix, func(i FileTreeInfo) error {
			if i.Type == 0 && !i.special() && !dsHidden(i.Path) {
				out = append(out, x.treeItem(i.Path, i.Size))
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		slices.SortFunc(out, func(a, b cpSrcItem) int { return strings.Compare(a.path, b.path) })
	}
	return out, nil
}

func (x *cpSource) snapItem(e *snapshotEntryV1) cpSrcItem {
	return cpSrcItem{path: x.at + e.Key[len(x.ref.Prefix):], from: ComposeSource{Snapshot: x.ref.SnapshotID, Key: e.Key}, size: e.Size, version: e.ManifestUUID, e: e}
}

func (x *cpSource) treeItem(rel string, size int64) cpSrcItem {
	full := treeJoin(x.ref.Prefix, rel)
	return cpSrcItem{path: x.at + rel, from: ComposeSource{Tree: x.ref.Tree, Generation: x.tree.root.Gen, Path: full}, size: size, rd: x.tree, rpath: full}
}

// open gives an item's bytes and, when the store knows it, its SHA-256.
func (s *Store) cpItemOpen(v *SnapshotView, it *cpSrcItem) (io.ReaderAt, string, error) {
	if it.e != nil {
		f, err := v.open(it.e)
		if err != nil {
			return nil, "", err
		}
		return f, f.sm.man.ObjectSHA256, nil
	}
	f, err := it.rd.Open(it.rpath)
	if err != nil {
		return nil, "", err
	}
	return f, "", nil
}

// ---- opened generations ------------------------------------------------------------------

// cpGen is a generation of a corpus, held while it is open.
type cpGen struct {
	s     *Store
	rd    *FileTreeReader
	root  *FileTreeRoot
	head  CorpusHeadFile
	raw   []byte // corpus.json
	known map[cpItem]*cpItem
	mu    sync.Mutex
	files map[string]*FileTreeFileReader
	spans map[cpSpanKey]*cpSpan
	held  int64        // bytes of spans
	flush func() error // see flushed
}

func (g *cpGen) close() { g.rd.Close() }

var errNoSuchCorpus = fmt.Errorf("%w: no such corpus", errNoSuchFileTree)

func (s *Store) cpOpen(tree string, gen uint64) (*cpGen, error) {
	rd, err := s.FileTreeOpenReader(tree, gen)
	if err != nil {
		return nil, err
	}
	g := &cpGen{s: s, rd: rd, root: rd.root, known: map[cpItem]*cpItem{}, files: map[string]*FileTreeFileReader{}}
	if g.raw, err = treeReadAll(rd, corpusHead, 64<<20); errors.Is(err, fs.ErrNotExist) {
		err = fmt.Errorf("%w: %s@%d has no %s", errNoSuchCorpus, tree, rd.root.Gen, corpusHead)
	}
	if err == nil {
		err = json.Unmarshal(g.raw, &g.head)
	}
	if err == nil && (g.head.Format != corpusFormat || g.head.Version != 1) {
		err = fmt.Errorf("%w: %s@%d: %s is no corpus of version 1", errCorpus, tree, rd.root.Gen, corpusHead)
	}
	if err == nil && cpRoot(g.head.Split, g.head.Pages) != g.head.Root {
		err = fmt.Errorf("%w: %s@%d: the head's pages do not give its root", errCorpus, tree, rd.root.Gen)
	}
	if err != nil {
		rd.Close()
		return nil, err
	}
	return g, nil
}

// treeReadAll reads a whole file of a generation, of at most max bytes.
func treeReadAll(rd *FileTreeReader, p string, max int64) ([]byte, error) {
	f, err := rd.Open(p)
	if err != nil {
		return nil, err
	}
	if f.Info.Size > max {
		return nil, fmt.Errorf("%w: %s has %d bytes", errCorpus, p, f.Info.Size)
	}
	b := make([]byte, f.Info.Size)
	if _, err := f.ReadAt(b, 0); err != nil && err != io.EOF {
		return nil, err
	}
	return b, nil
}

// page reads and checks page i.
func (g *cpGen) page(i int) ([]*cpRec, error) {
	p := &g.head.Pages[i]
	b, err := treeReadAll(g.rd, p.path(), 1<<30)
	if err != nil {
		return nil, err
	}
	if sum := sha256.Sum256(b); hex.EncodeToString(sum[:]) != p.SHA256 {
		return nil, fmt.Errorf("%w: page %s has other bytes", errCorpus, p.SHA256)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	l, err := cpDecodePage(b, g.known)
	if err == nil && len(l) != p.Samples {
		err = fmt.Errorf("%w: page %s has %d samples, the head says %d", errCorpus, p.SHA256, len(l), p.Samples)
	}
	for _, r := range l {
		r.page = i
	}
	return l, err
}

// ---- reading bytes ----------------------------------------------------------------------------

// A read of a few bytes of an item costs a whole chunk, whose digest is proven. So the parts of a sample that lie together are read
// as one range, and a reader that goes through a page reads the page's range of each item once (cpSpan): the samples of a page lie
// together in canonical order.

const (
	cpSpanMax   = 64 << 20  // of one range of a page that is read at once
	cpSpansHeld = 256 << 20 // of the ranges that are held
)

type cpSpanKey struct {
	page int
	item *cpItem
}

type cpSpan struct {
	lo, hi int64
	data    []byte // nil: not read yet
	once    sync.Once
	err     error
	counted bool // in held
}

// spansOf notes where the samples of a page lie, item by item, for reads in that page's order.
func (g *cpGen) spansOf(page int, l []*cpRec) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.spans == nil {
		g.spans = map[cpSpanKey]*cpSpan{}
	}
	for _, r := range l {
		for _, p := range r.parts {
			k := cpSpanKey{page, p.item}
			x := g.spans[k]
			if x == nil {
				x = &cpSpan{lo: p.off, hi: p.off + p.n}
				g.spans[k] = x
			}
			x.lo, x.hi = min(x.lo, p.off), max(x.hi, p.off+p.n)
		}
	}
}

// dropSpans forgets the ranges of a page that was read.
func (g *cpGen) dropSpans(page int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	for k, x := range g.spans {
		if k.page == page {
			if x.counted {
				g.held -= x.hi - x.lo
			}
			delete(g.spans, k)
		}
	}
}

// sample reads the parts of a record: out of the range of its page if that was noted and fits, else each run of parts that lie close as one read.
func (g *cpGen) sample(r *cpRec) ([][]byte, error) {
	out := make([][]byte, len(r.parts))
	for i := 0; i < len(r.parts); {
		p := r.parts[i]
		g.mu.Lock()
		x := g.spans[cpSpanKey{r.page, p.item}]
		if x != nil && (x.hi-x.lo > cpSpanMax || x.data == nil && g.held+(x.hi-x.lo) > cpSpansHeld) {
			x = nil
		}
		if x != nil && !x.counted {
			g.held, x.counted = g.held+x.hi-x.lo, true // counted before it is read, so that readers together stay below the bound
		}
		g.mu.Unlock()
		if x != nil {
			x.once.Do(func() { x.data, x.err = g.read(cpPart{"", p.item, x.lo, x.hi - x.lo}) })
			if x.err != nil {
				return nil, x.err
			}
			if p.off >= x.lo && p.off+p.n <= x.hi {
				out[i] = x.data[p.off-x.lo:][:p.n]
				i++
				continue
			}
		}
		// The parts after it in the same item that lie close come with it.
		j, lo, hi, n := i+1, p.off, p.off+p.n, p.n
		for ; j < len(r.parts); j++ {
			q := r.parts[j]
			nlo, nhi := min(lo, q.off), max(hi, q.off+q.n)
			if q.item != p.item || nhi-nlo > 2*(n+q.n)+64<<10 {
				break
			}
			lo, hi, n = nlo, nhi, n+q.n
		}
		b, err := g.read(cpPart{"", p.item, lo, hi - lo})
		if err != nil {
			return nil, err
		}
		for k := i; k < j; k++ {
			out[k] = b[r.parts[k].off-lo:][:r.parts[k].n]
		}
		i = j
	}
	return out, nil
}

// read returns the bytes of a part.
func (g *cpGen) read(p cpPart) ([]byte, error) {
	g.mu.Lock()
	f := g.files[p.item.Path]
	g.mu.Unlock()
	if f == nil {
		var err error
		if f, err = g.rd.Open(corpusData + p.item.Path); err != nil {
			return nil, err
		}
		if f.Info.Size != p.item.Size {
			return nil, fmt.Errorf("%w: %s has %d bytes, its page says %d", errCorpus, p.item.Path, f.Info.Size, p.item.Size)
		}
		g.mu.Lock()
		g.files[p.item.Path] = f
		g.mu.Unlock()
	}
	b := make([]byte, p.n)
	if _, err := f.ReadAt(b, p.off); err != nil && err != io.EOF {
		return nil, err
	}
	return b, nil
}

func (g *cpGen) sourceNames() []string {
	var l []string
	for _, x := range g.head.Sources {
		l = append(l, x.Name)
	}
	return l
}

// unused keeps imports that a later part needs.
var _ = []any{context.Background, http.MethodGet, sort.Ints, time.Now, cmp.Compare[int]}

// datasetAtLight finds the member with objects of a capture, as datasetAt does, without reading its snapshot's entries.
func (s *Store) datasetAtLight(series string, gen uint64, member string) (*dsVersion, error) {
	c, err := s.CaptureAt(series, gen, false)
	if gen > 0 && errors.Is(err, errNoSuchFileTree) {
		if gens, gerr := s.FileTreeGenerations(series); gerr == nil {
			return nil, fmt.Errorf("%w: %s@%d was pruned or never made (there: %s)", errDatasetExpired, series, gen, dsRanges(gens))
		}
	}
	if err != nil {
		return nil, err
	}
	at := -1
	for i := range c.Members {
		if m := &c.Members[i]; m.Kind != "snapshot" || member != "" && m.Name != member {
			continue
		} else if at >= 0 {
			return nil, dsErr("capture %s has several members with objects: name one (-member)", volKey(c.Series, c.Generation))
		}
		at = i
	}
	if at < 0 {
		return nil, dsErr("capture %s has no member %s with objects", volKey(c.Series, c.Generation), member)
	}
	v := &dsVersion{name: fmt.Sprintf("%s@%d", c.Series, c.Generation), c: c, m: &c.Members[at]}
	if err := s.captureHas(v.m); err != nil {
		return nil, fmt.Errorf("%w: %s: member %s: %v", errDatasetExpired, v.name, v.m.Name, err)
	}
	v.side = &captureSide{hold: newArchivePinned()}
	return v, nil
}

// ---- catalogs compared ------------------------------------------------------------------

// snapCatalogDiff returns the rows that differ between two catalogs, in key order, below prefix: was is nil for a key that came,
// now for one that went. Subtrees with the same digest on both sides are not read, so the cost is that of the leaves that differ
// and the nodes above them, not of the scopes (section 16zm: equal scopes have equal trees).
func (s *Store) snapCatalogDiff(a, b *snapCatalog, prefix string) (out []snapDiffRow, err error) {
	level := [2][]volRef{}
	for i, c := range []*snapCatalog{a, b} {
		if c.tree.n > 0 {
			level[i] = []volRef{c.tree}
		}
	}
	var leaves [2][]volRef
	for len(level[0])+len(level[1]) > 0 {
		top := uint8(0)
		for _, l := range level {
			for _, ref := range l {
				top = max(top, ref.level)
			}
		}
		in := [2]map[[32]byte]bool{{}, {}}
		for i := range level {
			for _, ref := range level[i] {
				in[i][ref.sum] = true
			}
		}
		for i := range level {
			var next []volRef
			for _, ref := range level[i] {
				switch {
				case in[1-i][ref.sum] && ref.level == top:
					// both have it
				case ref.level < top:
					next = append(next, ref)
				case ref.level == 0:
					leaves[i] = append(leaves[i], ref)
				default:
					n, err := s.mapNode(snapMap, ref)
					if err != nil {
						return nil, err
					}
					for k, kid := range n.kids {
						if prefix == "" || cpRangeMeets(n.keys, k, prefix) {
							next = append(next, kid)
						}
					}
				}
			}
			level[i] = next
		}
		if top == 0 {
			break
		}
	}
	var rows [2][]snapDiffEnt
	for i := range leaves {
		for _, ref := range leaves[i] {
			if slices.ContainsFunc(leaves[1-i], func(o volRef) bool { return o.sum == ref.sum }) {
				continue
			}
			n, err := s.mapNode(snapMap, ref)
			if err != nil {
				return nil, err
			}
			for k, key := range n.keys {
				if !strings.HasPrefix(key, prefix) {
					continue
				}
				r, err := snapDecodeRow(n.vals[k])
				if err != nil {
					return nil, err
				}
				rows[i] = append(rows[i], snapDiffEnt{key, r})
			}
		}
		slices.SortFunc(rows[i], func(x, y snapDiffEnt) int { return strings.Compare(x.key, y.key) })
	}
	x, y := rows[0], rows[1]
	for len(x)+len(y) > 0 {
		switch {
		case len(y) == 0 || len(x) > 0 && x[0].key < y[0].key:
			e := x[0].r.entry(x[0].key)
			out, x = append(out, snapDiffRow{was: &e}), x[1:]
		case len(x) == 0 || y[0].key < x[0].key:
			e := y[0].r.entry(y[0].key)
			out, y = append(out, snapDiffRow{now: &e}), y[1:]
		default:
			if x[0].r.man != y[0].r.man || x[0].r.sha != y[0].r.sha {
				e, f := x[0].r.entry(x[0].key), y[0].r.entry(y[0].key)
				out = append(out, snapDiffRow{was: &e, now: &f})
			}
			x, y = x[1:], y[1:]
		}
	}
	return out, nil
}

type snapDiffEnt struct {
	key string
	r   snapRow
}

type snapDiffRow struct{ was, now *snapshotEntryV1 }

// cpRangeMeets reports whether the child k of a node, whose keys begin at keys[k] and end before keys[k+1], can hold a key with prefix.
func cpRangeMeets(keys []string, k int, prefix string) bool {
	if k+1 < len(keys) && keys[k+1] <= prefix {
		return false
	}
	return keys[k] < prefix || strings.HasPrefix(keys[k], prefix)
}

// ---- building -----------------------------------------------------------------------------

// cpVersion identifies the content of a tree's file by its extents: chunks and holes, not bytes read.
func cpTreeVersion(rd *FileTreeReader, i FileTreeInfo) (string, error) {
	defer rd.st.s.beginRead()()
	ext, err := rd.st.view.extents(i.Ino, 0, i.Size)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	for _, e := range ext {
		fmt.Fprintf(h, "%d %d %d %d %x %x|", e.end, e.n, e.flags, e.off, e.sum, e.data)
		if e.weave != nil {
			for _, w := range e.weave.src {
				fmt.Fprintf(h, "w%x %d %d %d|", w.sum, w.clen, w.off, w.n)
			}
		}
	}
	return "t" + hex.EncodeToString(h.Sum(nil))[:40], nil
}

// cpChange is what a build knows of one path of the new sources: an item that is new or other (it), or one that went (gone).
type cpChange struct {
	path string
	it   *cpSrcItem
	gone bool
}

// cpBuild is the state of one build.
type cpBuild struct {
	s        *Store
	q        CorpusBuild
	base     *cpGen
	srcs     []*cpSource
	mode     string
	split    CorpusSplit
	changes  []cpChange // in path order
	full     bool       // the changes are all items: no base pages are kept
	byPath   map[string]*cpChange
	res      CorpusBuilt
	newItems map[string]*cpItem
	mu       sync.Mutex
	read     map[int][]*cpRec // pages of the base read so far
}

func (b *cpBuild) page(i int) ([]*cpRec, error) {
	if l, ok := b.read[i]; ok {
		return l, nil
	}
	l, err := b.base.page(i)
	if err == nil {
		b.read[i] = l
		b.res.PagesRead++
	}
	return l, err
}

// CorpusBuild makes the next generation of a corpus.
func (s *Store) CorpusBuild(ctx context.Context, q CorpusBuild) (res *CorpusBuilt, err error) {
	start := time.Now()
	if q.Version != corpusAPI {
		return nil, cpErr("corpus_version %d is not %d", q.Version, corpusAPI)
	}
	if len(q.Sources) == 0 || len(q.Sources) > corpusSourcesMax {
		return nil, cpErr("a build has 1 to %d sources", corpusSourcesMax)
	}
	b := &cpBuild{s: s, q: q, mode: cmp.Or(q.Samples, "auto"), byPath: map[string]*cpChange{}, newItems: map[string]*cpItem{}, read: map[int][]*cpRec{}}
	if !slices.Contains([]string{"auto", "tar", "lines", "files"}, b.mode) {
		return nil, cpErr("samples come from tar, lines, files, or auto, not %q", b.mode)
	}
	defer func() {
		for _, x := range b.srcs {
			x.close()
		}
		if b.base != nil {
			b.base.close()
		}
	}()
	if !q.Create {
		if b.base, err = s.cpOpen(q.Tree, 0); err != nil && !errors.Is(err, errNoSuchCorpus) {
			return nil, err
		} else if err != nil {
			b.base = nil // a tree that is no corpus yet
		}
		if b.base != nil && q.Expect != 0 && b.base.root.Gen != q.Expect {
			return nil, fmt.Errorf("%w: corpus %s is at %d, not %d", errVolumeConflict, q.Tree, b.base.root.Gen, q.Expect)
		}
	} else if !validSnapshotUUID(q.Tree) {
		return nil, cpErr("%q is no ID of a new tree", q.Tree)
	}
	switch {
	case q.Split != nil:
		b.split = *q.Split
	case b.base != nil:
		b.split = b.base.head.Split
	}
	if err := b.split.check(); err != nil {
		return nil, err
	}
	names := map[string]bool{}
	for _, src := range q.Sources {
		x, err := s.cpOpenSource(src, len(q.Sources) > 1)
		if err != nil {
			return nil, err
		}
		b.srcs = append(b.srcs, x)
		if names[x.at] {
			return nil, cpErr("two sources are named %q", src.Name)
		}
		names[x.at] = true
	}
	if b.base != nil && !q.Fresh && b.base.head.Mode == b.mode {
		err = b.compare()
	} else {
		err = b.everything()
	}
	if err != nil {
		return nil, err
	}
	if err := b.make(ctx); err != nil {
		return nil, err
	}
	b.res.Millis = time.Since(start).Milliseconds()
	return &b.res, nil
}

// everything takes all items of the sources as changes.
func (b *cpBuild) everything() error {
	b.full, b.res.Compared = true, "none"
	for _, x := range b.srcs {
		if x.corpus != nil {
			continue
		}
		l, err := x.all(b.s)
		if err != nil {
			return err
		}
		x.ref.Items = int64(len(l))
		for i := range l {
			b.changes = append(b.changes, cpChange{path: l[i].path, it: &l[i]})
		}
	}
	return b.sortChanges()
}

func (b *cpBuild) sortChanges() error {
	slices.SortFunc(b.changes, func(x, y cpChange) int { return strings.Compare(x.path, y.path) })
	for i := range b.changes {
		c := &b.changes[i]
		if i > 0 && b.changes[i-1].path == c.path {
			return cpErr("two sources have %s", c.path)
		}
		b.byPath[c.path] = c
	}
	return nil
}

// compare finds what changed since the base, source by source: by catalog, by tree, or else by versions against the base's items.
func (b *cpBuild) compare() error {
	old := b.base.head.Sources
	same := len(old) == len(b.srcs)
	for i := 0; same && i < len(old); i++ {
		o, x := &old[i], &b.srcs[i].ref
		same = o.Name == x.Name && (o.Snapshot != "" || o.Capture != "") == (x.SnapshotID != "") && o.Tree == x.Tree && o.Corpus == x.Corpus &&
			o.Prefix == x.Prefix && o.Bucket == x.Bucket && b.srcs[i].corpus == nil
	}
	if !same {
		return b.everything()
	}
	var baseItems map[string]*cpItem // read from all pages, only if needed
	how := map[string]bool{}
	for i, x := range b.srcs {
		o := &old[i]
		switch {
		case x.snap != nil && o.SnapshotID == x.ref.SnapshotID:
			how["catalog"] = true
		case x.tree != nil && o.Gen == x.ref.Gen:
			how["tree"] = true
		case x.cat != nil && o.SnapshotID != "":
			oc, err := b.s.snapCatalogAt(o.SnapshotID)
			if err != nil || oc == nil || oc.bucket != x.cat.bucket {
				goto versions
			}
			unpin := b.s.snapPin(o.SnapshotID)
			if oc, err = b.s.snapCatalogAt(o.SnapshotID); err != nil || oc == nil {
				unpin()
				goto versions
			}
			rows, err := b.s.snapCatalogDiff(oc, x.cat, x.ref.Prefix)
			unpin()
			if err != nil {
				return err
			}
			for _, r := range rows {
				var k string
				if r.now != nil {
					k = r.now.Key
				} else {
					k = r.was.Key
				}
				if dsHidden(k[len(x.ref.Prefix):]) {
					continue
				}
				if r.now == nil {
					b.changes = append(b.changes, cpChange{path: x.at + k[len(x.ref.Prefix):], gone: true})
				} else {
					it := x.snapItem(r.now)
					b.changes = append(b.changes, cpChange{path: it.path, it: &it})
				}
			}
			x.ref.Items = o.Items + int64(cpCountDelta(rows))
			how["catalog"] = true
			continue
		}
		if x.snap != nil && o.SnapshotID == x.ref.SnapshotID || x.tree != nil && o.Gen == x.ref.Gen {
			x.ref.Items = o.Items
			continue
		}
	versions:
		how["versions"] = true
		if baseItems == nil {
			baseItems = map[string]*cpItem{}
			for k := range b.base.head.Pages {
				l, err := b.page(k)
				if err != nil {
					return err
				}
				for _, r := range l {
					for _, p := range r.parts {
						baseItems[p.item.Path] = p.item
					}
				}
			}
		}
		l, err := x.all(b.s)
		if err != nil {
			return err
		}
		x.ref.Items = int64(len(l))
		here := map[string]bool{}
		for k := range l {
			it := &l[k]
			here[it.path] = true
			if o := baseItems[it.path]; o == nil || o.Size != it.size {
				b.changes = append(b.changes, cpChange{path: it.path, it: it})
			} else if same, err := b.same(it, o); err != nil {
				return err
			} else if !same {
				b.changes = append(b.changes, cpChange{path: it.path, it: it})
			}
		}
		for p := range baseItems {
			if strings.HasPrefix(p, x.at) && !here[p] {
				b.changes = append(b.changes, cpChange{path: p, gone: true})
			}
		}
	}
	l := maps2Keys(how)
	slices.Sort(l)
	b.res.Compared = strings.Join(l, "+")
	return b.sortChanges()
}

func cpCountDelta(rows []snapDiffRow) (n int) {
	for _, r := range rows {
		if r.was == nil {
			n++
		} else if r.now == nil {
			n--
		}
	}
	return n
}

func maps2Keys(m map[string]bool) []string {
	var l []string
	for k := range m {
		l = append(l, k)
	}
	return l
}

// cpFilesKey is the key and part name of a file that is a part by itself.
func cpFilesKey(p string) (key, name string) {
	if k, ext, ok := cpKey(p); ok {
		return k, ext
	}
	return p, "bin"
}

// index reads a changed item of tar or lines and makes its samples; the item's SHA-256 is computed on the way and compared with the store's.
func (b *cpBuild) index(c *cpChange, mode string) (*cpItem, []*cpRec, error) {
	it := &cpItem{Path: c.path, Size: c.it.size}
	v := b.snapView(c.it)
	rd, known, err := b.s.cpItemOpen(v, c.it)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", c.path, err)
	}
	h := sha256.New()
	src := io.TeeReader(io.NewSectionReader(rd, 0, it.Size), h)
	var recs []*cpRec
	if mode == "tar" {
		recs, err = cpIndexTar(it, src)
	} else {
		recs, err = cpIndexLines(it, src)
	}
	if err == nil {
		_, err = io.Copy(io.Discard, src)
	}
	if err != nil {
		return nil, nil, err
	}
	if it.SHA256 = hex.EncodeToString(h.Sum(nil)); known != "" && known != it.SHA256 {
		return nil, nil, fmt.Errorf("%w: %s: its bytes are not those that the store has the SHA-256 of", errCorpus, c.path)
	}
	return it, recs, nil
}

func (b *cpBuild) snapView(it *cpSrcItem) *SnapshotView {
	for _, x := range b.srcs {
		if x.snap != nil && it.from.Snapshot == x.ref.SnapshotID {
			return x.snap
		}
	}
	return nil
}

// cpPartIn is a part of a sample of files being made: a new item, or one of the base that did not change.
type cpPartIn struct {
	name string
	item *cpItem
	ch   *cpChange // new: where its bytes are
}

// files makes the sample of files with one key out of its parts, reading each once for the sample's ID and the item's SHA-256.
func (b *cpBuild) files(key string, parts []cpPartIn) (*cpRec, error) {
	slices.SortFunc(parts, func(x, y cpPartIn) int { return strings.Compare(x.name, y.name) })
	h := sha256.New()
	h.Write([]byte(corpusSampleV))
	r := &cpRec{key: key}
	for i, p := range parts {
		if i > 0 && parts[i-1].name == p.name {
			return nil, cpErr("sample %q has two parts %s: %s and %s", key, p.name, parts[i-1].item.Path, p.item.Path)
		}
		var src io.Reader
		ih := sha256.New()
		if p.ch != nil {
			rd, known, err := b.s.cpItemOpen(b.snapView(p.ch.it), p.ch.it)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", p.item.Path, err)
			}
			src = io.TeeReader(io.NewSectionReader(rd, 0, p.item.Size), ih)
			defer func() {
				if p.item.SHA256 = hex.EncodeToString(ih.Sum(nil)); known != "" && known != p.item.SHA256 {
					p.item.SHA256 = "" // refused below
				}
			}()
		} else {
			f, err := b.base.rd.Open(corpusData + p.item.Path)
			if err != nil {
				return nil, err
			}
			src = io.NewSectionReader(f, 0, p.item.Size)
		}
		fmt.Fprintf(h, "%s\n%d\n", p.name, p.item.Size)
		if n, err := io.Copy(h, src); err != nil {
			return nil, err
		} else if n != p.item.Size {
			return nil, fmt.Errorf("%w: %s has %d bytes, not %d", errCorpus, p.item.Path, n, p.item.Size)
		}
		r.parts = append(r.parts, cpPart{p.name, p.item, 0, p.item.Size})
		if r.at == "" || p.item.Path < r.at {
			r.at = p.item.Path
		}
	}
	h.Sum(r.id[:0])
	return r, nil
}

// cpCover lists the pages that may hold records of a path range [lo, hi]: page i holds those from its first to the next one's.
func cpCover(pages []CorpusPage, lo, hi string, hit []bool) {
	if len(pages) == 0 {
		return
	}
	i := max(sort.Search(len(pages), func(i int) bool { return pages[i].First >= lo })-1, 0)
	for hit[i] = true; i < len(pages) && pages[i].First <= hi; i++ {
		hit[i] = true
	}
}

// make indexes what changed, rewrites the pages it falls in, and commits the generation.
func (b *cpBuild) make(ctx context.Context) error {
	var pages []CorpusPage
	if b.base != nil && !b.full {
		pages = b.base.head.Pages
	}
	hit := make([]bool, len(pages))
	dropItems, dropKeys := map[string]bool{}, map[string]bool{}
	var tarLines []int
	for i := range b.changes {
		c := &b.changes[i]
		if m := cpModeOf(b.mode, c.path); m == "files" {
			k, _ := cpFilesKey(c.path)
			dropKeys[k] = true
			cpCover(pages, k, k+"/", hit)
		} else {
			dropItems[c.path] = true
			cpCover(pages, c.path, c.path, hit)
			if !c.gone {
				tarLines = append(tarLines, i)
			}
		}
	}
	// Items of tar and lines that went, by content: one of them that comes back under another name (or the same) is not read again.
	load := b.page
	was := map[string][]*cpRec{}
	for i := range pages {
		if !hit[i] {
			continue
		}
		l, err := load(i)
		if err != nil {
			return err
		}
		for _, r := range l {
			if it := r.parts[0].item; dropItems[r.at] && cpModeOf(b.mode, r.at) != "files" {
				was[it.SHA256+" "+fmt.Sprint(it.Size)] = append(was[it.SHA256+" "+fmt.Sprint(it.Size)], r)
			}
		}
	}
	// What the changed items hold.
	fresh := make([][]*cpRec, len(tarLines))
	errs := make([]error, len(tarLines))
	parallelFor(len(tarLines), min(8, maintWorkers()), 1, func(k int) {
		if ctx.Err() != nil {
			errs[k] = ctx.Err()
			return
		}
		c := &b.changes[tarLines[k]]
		var it *cpItem
		if l := was[b.knownSHA(c)]; len(l) > 0 && (cpModeOf(b.mode, c.path) == "tar" || strings.EqualFold(path.Ext(c.path), path.Ext(l[0].at))) {
			it, fresh[k] = cpMoved(c, l)
			b.mu.Lock()
			b.newItems[it.Path] = it
			b.res.ItemsMoved++
			b.mu.Unlock()
			return
		}
		it, fresh[k], errs[k] = b.index(c, cpModeOf(b.mode, c.path))
		if errs[k] == nil {
			b.mu.Lock()
			b.newItems[it.Path] = it
			b.res.ItemsIndexed++
			b.res.BytesIndexed += it.Size
			b.mu.Unlock()
		}
	})
	if err := errors.Join(errs...); err != nil {
		return err
	}
	var add []*cpRec
	for _, l := range fresh {
		add = append(add, l...)
	}
	// Samples of files keep their other parts.
	keyParts := map[string][]cpPartIn{}
	for i := range pages {
		if !hit[i] {
			continue
		}
		l, err := load(i)
		if err != nil {
			return err
		}
		for _, r := range l {
			if cpModeOf(b.mode, r.at) != "files" || !dropKeys[r.key] {
				continue
			}
			for _, p := range r.parts {
				if c := b.byPath[p.item.Path]; c == nil {
					keyParts[r.key] = append(keyParts[r.key], cpPartIn{p.name, p.item, nil})
				}
			}
		}
	}
	for i := range b.changes {
		c := &b.changes[i]
		if c.gone || cpModeOf(b.mode, c.path) != "files" {
			continue
		}
		k, name := cpFilesKey(c.path)
		it := &cpItem{Path: c.path, Size: c.it.size}
		keyParts[k] = append(keyParts[k], cpPartIn{name, it, c})
	}
	keys := slices.Sorted(func(yield func(string) bool) {
		for k := range keyParts {
			if !yield(k) {
				return
			}
		}
	})
	made := make([]*cpRec, len(keys))
	errs = make([]error, len(keys))
	parallelFor(len(keys), min(8, maintWorkers()), 16, func(i int) { made[i], errs[i] = b.files(keys[i], keyParts[keys[i]]) })
	if err := errors.Join(errs...); err != nil {
		return err
	}
	for _, r := range made {
		for _, p := range r.parts {
			if b.byPath[p.item.Path] != nil {
				if p.item.SHA256 == "" {
					return fmt.Errorf("%w: %s: its bytes are not those that the store has the SHA-256 of", errCorpus, p.item.Path)
				}
				b.newItems[p.item.Path] = p.item
				b.res.ItemsIndexed++
				b.res.BytesIndexed += p.item.Size
			}
		}
	}
	add = append(add, made...)
	// Samples of corpora that are sources, by reference.
	derived := map[string]ComposeSource{}
	for _, x := range b.srcs {
		if x.corpus == nil {
			continue
		}
		l, err := b.derive(x, derived)
		if err != nil {
			return err
		}
		add = append(add, l...)
	}
	slices.SortStableFunc(add, func(x, y *cpRec) int { return strings.Compare(x.at, y.at) })

	// Pages: kept as they are where nothing falls in them, else made again until the ends agree with the base's.
	cut := &cpCutter{}
	var out []CorpusPage
	var dropped []*cpRec
	ni := 0
	feed := func(r *cpRec) { cut.add(r); b.res.SamplesAdded++ }
	for i := 0; i < len(pages); {
		if !hit[i] {
			out = append(out, pages[i])
			b.res.PagesKept++
			i++
			continue
		}
		for {
			l, err := load(i)
			if err != nil {
				return err
			}
			hi := "\U0010FFFF\U0010FFFF"
			if i+1 < len(pages) {
				hi = pages[i+1].First
			}
			for _, r := range l {
				if dropItems[r.at] && cpModeOf(b.mode, r.at) != "files" || cpModeOf(b.mode, r.at) == "files" && dropKeys[r.key] {
					dropped = append(dropped, r)
					continue
				}
				for ni < len(add) && add[ni].at < r.at {
					feed(add[ni])
					ni++
				}
				cut.add(r)
			}
			for ni < len(add) && add[ni].at < hi {
				feed(add[ni])
				ni++
			}
			i++
			if len(cut.pend) == 0 && (i == len(pages) || !hit[i]) || i == len(pages) {
				break
			}
		}
		out = append(out, cut.pages...)
		cut.pages = nil
	}
	for ; ni < len(add); ni++ {
		feed(add[ni])
	}
	cut.cut()
	out = append(out, cut.pages...)
	return b.commit(out, cut.data, dropped, add, derived)
}

// derive takes the samples of a corpus, those of the named splits, with its items under the source's name.
func (b *cpBuild) derive(x *cpSource, from map[string]ComposeSource) ([]*cpRec, error) {
	g := x.corpus
	names := g.sourceNames()
	items := map[*cpItem]*cpItem{}
	var out []*cpRec
	for i := range g.head.Pages {
		l, err := g.page(i)
		if err != nil {
			return nil, err
		}
		for _, r := range l {
			if len(x.ref.Splits) > 0 && !slices.Contains(x.ref.Splits, g.head.Split.of(r, names)) {
				continue
			}
			n := &cpRec{id: r.id, key: r.key}
			for _, p := range r.parts {
				it := items[p.item]
				if it == nil {
					it = &cpItem{Path: x.at + p.item.Path, SHA256: p.item.SHA256, Size: p.item.Size}
					items[p.item] = it
					from[it.Path] = ComposeSource{Tree: g.root.Tree, Generation: g.root.Gen, Path: corpusData + p.item.Path}
				}
				n.parts = append(n.parts, cpPart{p.name, it, p.off, p.n})
				if n.at == "" || it.Path < n.at {
					n.at = it.Path
				}
			}
			out = append(out, n)
		}
	}
	return out, nil
}

// commit writes the generation: data that came and went, pages that came and went, the head.
func (b *cpBuild) commit(out []CorpusPage, made map[string][]byte, dropped, add []*cpRec, derived map[string]ComposeSource) error {
	s, q := b.s, b.q
	gone, came := map[string]*cpItem{}, map[string]*cpItem{}
	var samples, bytesN int64
	for _, r := range dropped {
		for _, p := range r.parts {
			gone[p.item.Path] = p.item
		}
		samples, bytesN = samples-1, bytesN-r.bytes()
	}
	for _, r := range add {
		for _, p := range r.parts {
			came[p.item.Path] = p.item
		}
		samples, bytesN = samples+1, bytesN+r.bytes()
	}
	h := CorpusHeadFile{Format: corpusFormat, Version: 1, Mode: b.mode, Split: b.split, Pages: out, Derivation: q.Derivation}
	if h.Pages == nil {
		h.Pages = []CorpusPage{}
	}
	if b.base != nil && !b.full {
		bh := &b.base.head
		h.Samples, h.Bytes, h.Items, h.ItemBytes = bh.Samples, bh.Bytes, bh.Items, bh.ItemBytes
	}
	h.Samples, h.Bytes = h.Samples+samples, h.Bytes+bytesN
	for p, it := range gone {
		if came[p] == nil {
			h.Items, h.ItemBytes = h.Items-1, h.ItemBytes-it.Size
			b.res.ItemsGone++
		}
	}
	for p, it := range came {
		if o := gone[p]; o == nil {
			h.Items, h.ItemBytes = h.Items+1, h.ItemBytes+it.Size
		} else {
			h.ItemBytes += it.Size - o.Size
		}
	}
	b.res.SamplesGone = int64(len(dropped))
	for _, x := range b.srcs {
		h.Sources = append(h.Sources, x.ref)
		if x.corpus != nil {
			h.Parents = append(h.Parents, CorpusRef{x.ref.Corpus, x.ref.Gen, x.ref.Root, "derived"})
		}
	}
	if b.base != nil {
		h.Parents = append([]CorpusRef{{q.Tree, b.base.root.Gen, b.base.head.Root, "base"}}, h.Parents...)
	}
	for _, p := range q.Parents {
		g, err := s.cpOpen(p.Tree, p.Generation)
		if err != nil {
			return fmt.Errorf("parent %s@%d: %w", p.Tree, p.Generation, err)
		}
		if p.Root != "" && p.Root != g.head.Root {
			g.close()
			return fmt.Errorf("%w: parent %s@%d has root %s, not %s", errVolumeConflict, p.Tree, p.Generation, g.head.Root, p.Root)
		}
		h.Parents = append(h.Parents, CorpusRef{p.Tree, g.root.Gen, g.head.Root, "declared"})
		g.close()
	}
	h.Root = cpRoot(h.Split, h.Pages)
	head, err := json.MarshalIndent(&h, "", " ")
	if err != nil {
		return err
	}
	head = append(head, '\n')
	b.res.Tree, b.res.Root, b.res.Samples, b.res.Items, b.res.Pages = q.Tree, h.Root, h.Samples, h.Items, len(h.Pages)
	b.res.IndexBytes = int64(len(head))
	for _, p := range h.Pages {
		b.res.IndexBytes += p.Bytes
	}
	// The operations.
	var ops []FileTreeOp
	have := map[string]bool{}
	if b.base != nil {
		b.res.Base = b.base.root.Gen
		for _, p := range b.base.head.Pages {
			have[p.SHA256] = true
		}
	}
	if b.full && b.base != nil {
		ops = append(ops, FileTreeOp{Op: "remove", Path: "pages", All: true}, FileTreeOp{Op: "remove", Path: "data", All: true})
		have = map[string]bool{}
	}
	for p := range gone {
		if came[p] == nil && !b.full {
			ops = append(ops, FileTreeOp{Op: "remove", Path: corpusData + p})
		}
	}
	dirs := map[string]bool{"pages": true}
	var composes []FileTreeOp
	for p := range came {
		var from ComposeSource
		if c := b.byPath[p]; c != nil && c.it != nil {
			from = c.it.from
		} else if f, ok := derived[p]; ok {
			from = f
		} else if gone[p] != nil || b.full {
			if b.full {
				return fmt.Errorf("%w: %s has no source", errCorpus, p)
			}
			continue // a part of a sample of files that stayed
		} else {
			continue
		}
		dirs[path.Dir(corpusData+p)] = true
		composes = append(composes, FileTreeOp{Op: "compose", Path: corpusData + p, From: &from, SHA256: came[p].SHA256, All: true, least: tableChunk})
	}
	for d := range dirs {
		ops = append(ops, FileTreeOp{Op: "mkdir", Path: d, All: true})
	}
	slices.SortFunc(ops, func(x, y FileTreeOp) int { return cmp.Or(strings.Compare(x.Op, y.Op), strings.Compare(x.Path, y.Path)) })
	slices.SortFunc(composes, func(x, y FileTreeOp) int { return strings.Compare(x.Path, y.Path) })
	ops = append(ops, composes...)
	keep := map[string]bool{}
	for _, p := range out {
		keep[p.SHA256] = true
	}
	for i := range b.read {
		if p := b.base.head.Pages[i]; !keep[p.SHA256] && !b.full {
			ops = append(ops, FileTreeOp{Op: "remove", Path: p.path()})
			delete(have, p.SHA256)
		}
	}
	for _, p := range out {
		if !have[p.SHA256] && made[p.SHA256] != nil {
			ops = append(ops, FileTreeOp{Op: "put", Path: p.path(), Data: made[p.SHA256]})
			have[p.SHA256] = true
			b.res.PagesWritten++
		}
	}
	ops = append(ops, FileTreeOp{Op: "put", Path: corpusHead, Data: head})
	if q.DryRun {
		b.res.Status = "planned"
		return nil
	}
	opt := FileTreeApplyOptions{Create: q.Create || b.base == nil && q.Expect == 0 && !s.treeExists(q.Tree)}
	if b.base != nil {
		opt.Expect, opt.Commitment = b.base.root.Gen, b.base.root.commit
	} else if !opt.Create {
		opt.Expect = q.Expect
	}
	b.base.closeIf()
	res, err := s.FileTreeApply(q.Tree, opt, func(fn func(n int, op *FileTreeOp) error) error {
		for i := range ops {
			op := ops[i] // Apply changes some fields
			if err := fn(i+1, &op); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	b.res.Status, b.res.Generation, b.res.Commitment = res.Status, res.Root.Gen, hex.EncodeToString(res.Root.commit[:])
	return nil
}

func (g *cpGen) closeIf() {}

func (s *Store) treeExists(id string) bool {
	_, err := s.FileTreeGenerations(id)
	return err == nil
}

// ---- orders -------------------------------------------------------------------------------

// CorpusPlan says how a reader goes through a generation.
type CorpusPlan struct {
	Split   string `json:"split,omitempty"`   // only this split
	Shuffle string `json:"shuffle,omitempty"` // none, global, window
	Seed    string `json:"seed,omitempty"`
	Epoch   uint64 `json:"epoch,omitempty"`
	Window  int    `json:"window,omitempty"` // pages of a window (default 8)
	Rank    int    `json:"rank,omitempty"`
	World   int    `json:"world,omitempty"` // 0: 1
}

func (p *CorpusPlan) check() error {
	if p.Shuffle == "" {
		p.Shuffle = "none"
	}
	if p.World == 0 {
		p.World = 1
	}
	if p.Window == 0 {
		p.Window = 8
	}
	switch {
	case !slices.Contains([]string{"none", "global", "window"}, p.Shuffle):
		return cpErr("shuffle is none, global or window, not %q", p.Shuffle)
	case p.World < 1 || p.Rank < 0 || p.Rank >= p.World:
		return cpErr("rank %d of world %d", p.Rank, p.World)
	case p.Window < 1 || p.Window > corpusWindowMax:
		return cpErr("a window has 1 to %d pages", corpusWindowMax)
	}
	return nil
}

// cpOrderKey is the place of an ID in a shuffle: the first eight bytes of SHA-256("zeros3-order 1\x00" seed "\x00" epoch "\x00" ID).
func cpOrderKey(seed string, epoch uint64, id string) uint64 {
	h := sha256.Sum256([]byte(corpusOrderV + "\x00" + seed + "\x00" + strconv.FormatUint(epoch, 10) + "\x00" + id))
	return binary.BigEndian.Uint64(h[:8])
}

type cpKeyed struct {
	k   uint64
	at  int64 // canonical place among those of the split
	rec *cpRec
}

func cpSortKeyed(l []cpKeyed) {
	slices.SortFunc(l, func(a, b cpKeyed) int { return cmp.Or(cmp.Compare(a.k, b.k), cmp.Compare(a.at, b.at)) })
}

// walk calls fn for the samples that plan gives rank, from its own position from on, at most count of them (count < 0: all).
func (g *cpGen) walk(ctx context.Context, plan CorpusPlan, from, count int64, fn func(pos int64, r *cpRec) error) error {
	if err := plan.check(); err != nil {
		return err
	}
	names := g.sourceNames()
	world, rank := int64(plan.World), int64(plan.Rank)
	j := int64(0) // global position in the split's sequence
	done := false
	emit := func(r *cpRec) error {
		if done {
			return nil
		}
		if j%world == rank {
			if local := j / world; local >= from {
				if count >= 0 && local >= from+count {
					done = true
					return nil
				}
				if err := fn(local, r); err != nil {
					return err
				}
			}
		}
		j++
		return nil
	}
	// skip says whether n positions from j on hold none that the rank wants; they are counted then.
	skip := func(n int64) bool {
		if plan.Split != "" && g.head.Split.By != "" || n == 0 {
			return false
		}
		last := j + n - 1
		if last < rank || (last-rank)/world < from {
			j += n
			return true
		}
		return false
	}
	inSplit := func(r *cpRec) bool {
		return plan.Split == "" || g.head.Split.of(r, names) == plan.Split
	}
	pages := g.head.Pages
	switch plan.Shuffle {
	case "none":
		for i := 0; i < len(pages) && !done; i++ {
			if skip(int64(pages[i].Samples)) {
				continue
			}
			l, err := g.page(i)
			if err != nil {
				return err
			}
			g.spansOf(i, l)
			for _, r := range l {
				if inSplit(r) {
					if err := emit(r); err != nil {
						return err
					}
				}
			}
			if err := cmp.Or(ctx.Err(), g.flushed()); err != nil {
				return err
			}
			g.dropSpans(i)
		}
	case "global":
		var all []cpKeyed
		for i := range pages {
			l, err := g.page(i)
			if err != nil {
				return err
			}
			for _, r := range l {
				if inSplit(r) {
					all = append(all, cpKeyed{cpOrderKey(plan.Seed, plan.Epoch, hex.EncodeToString(r.id[:])), int64(len(all)), r})
				}
			}
		}
		cpSortKeyed(all)
		for i := 0; i < len(all) && !done; i++ {
			if err := emit(all[i].rec); err != nil {
				return err
			}
		}
	case "window":
		order := make([]cpKeyed, len(pages))
		for i := range pages {
			order[i] = cpKeyed{k: cpOrderKey(plan.Seed, plan.Epoch, "page\x00"+pages[i].FirstID), at: int64(i)}
		}
		cpSortKeyed(order)
		for w := 0; w < len(order) && !done; w += plan.Window {
			win := order[w:min(w+plan.Window, len(order))]
			n := int64(0)
			for _, x := range win {
				n += int64(pages[x.at].Samples)
			}
			if skip(n) {
				continue
			}
			ls := make([][]*cpRec, len(win))
			errs := make([]error, len(win))
			parallelFor(len(win), min(4, len(win)), 1, func(k int) { ls[k], errs[k] = g.page(int(win[k].at)) })
			if err := errors.Join(errs...); err != nil {
				return err
			}
			for k, l := range ls {
				g.spansOf(int(win[k].at), l)
			}
			var all []cpKeyed
			for _, l := range ls {
				for _, r := range l {
					if inSplit(r) {
						all = append(all, cpKeyed{cpOrderKey(plan.Seed, plan.Epoch, hex.EncodeToString(r.id[:])), int64(len(all)), r})
					}
				}
			}
			cpSortKeyed(all)
			for _, x := range all {
				if err := emit(x.rec); err != nil {
					return err
				}
			}
			if err := cmp.Or(ctx.Err(), g.flushed()); err != nil {
				return err
			}
			for _, x := range win {
				g.dropSpans(int(x.at))
			}
		}
	}
	return nil
}

// flushed lets a reader that batches samples read those it holds before the spans they need are dropped.
func (g *cpGen) flushed() error {
	if g.flush != nil {
		return g.flush()
	}
	return nil
}

// ---- streams ------------------------------------------------------------------------------

// CorpusQuery asks for the samples of a plan.
type CorpusQuery struct {
	Tree       string
	Generation uint64
	Commitment string // refuse another
	Plan       CorpusPlan
	From       int64
	Count      int64  // < 0: all
	Format     string // tar (default) or index
	Meta       bool   // tar: a part zeros3.json with ID and position
}

// CorpusIndexHead is the first line of an index.
type CorpusIndexHead struct {
	Corpus     string     `json:"corpus"`
	Generation uint64     `json:"generation"`
	Commitment string     `json:"commitment"`
	Root       string     `json:"root"`
	Plan       CorpusPlan `json:"plan"`
	From       int64      `json:"from"`
}

// CorpusIndexLine says where a sample's parts lie in the tree, for readers that fetch ranges of its S3 name (s3://TREE/data/...).
type CorpusIndexLine struct {
	Position int64              `json:"position"`
	ID       string             `json:"id"`
	Key      string             `json:"key"`
	Parts    []CorpusIndexRange `json:"parts"`
}

type CorpusIndexRange struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Offset int64  `json:"offset"`
	Length int64  `json:"length"`
}

const cpAhead = 64 // samples read at once by a stream

// CorpusStream writes the samples of a plan. Until the first byte is written nothing but err says so. started, if not nil, is
// called once the generation is held.
func (s *Store) CorpusStream(ctx context.Context, q CorpusQuery, w io.Writer, started func()) error {
	g, err := s.cpOpen(q.Tree, q.Generation)
	if err != nil {
		return err
	}
	defer g.close()
	if q.Commitment != "" && q.Commitment != hex.EncodeToString(g.root.commit[:]) {
		return fmt.Errorf("%w: corpus %s@%d has another commitment", errVolumeConflict, q.Tree, g.root.Gen)
	}
	if err := q.Plan.check(); err != nil {
		return err
	}
	if started != nil {
		started()
	}
	if q.Format == "index" {
		enc := json.NewEncoder(w)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(CorpusIndexHead{q.Tree, g.root.Gen, hex.EncodeToString(g.root.commit[:]), g.head.Root, q.Plan, q.From}); err != nil {
			return err
		}
		return g.walk(ctx, q.Plan, q.From, q.Count, func(pos int64, r *cpRec) error {
			x := CorpusIndexLine{Position: pos, ID: hex.EncodeToString(r.id[:]), Key: r.key}
			for _, p := range r.parts {
				x.Parts = append(x.Parts, CorpusIndexRange{p.name, corpusData + p.item.Path, p.off, p.n})
			}
			return enc.Encode(&x)
		})
	} else if q.Format != "" && q.Format != "tar" {
		return cpErr("format is tar or index, not %q", q.Format)
	}
	tw := tar.NewWriter(w)
	last := ""
	var batch []*cpRec
	var at []int64
	flush := func() error {
		data := make([][][]byte, len(batch))
		errs := make([]error, len(batch))
		parallelFor(len(batch), min(8, maintWorkers()), 4, func(i int) {
			if data[i], errs[i] = g.sample(batch[i]); errs[i] != nil {
				return
			}
			if cpSampleID(cpNames(batch[i]), data[i]) != batch[i].id {
				errs[i] = fmt.Errorf("%w: sample %x has other bytes than its ID", errCorpus, batch[i].id[:8])
			}
		})
		if err := errors.Join(errs...); err != nil {
			return err
		}
		for i, r := range batch {
			key := r.key
			if key == last {
				key = fmt.Sprintf("%s~%d", key, at[i])
			}
			last = key
			for k, p := range r.parts {
				if err := cpTarFile(tw, key+"."+p.name, data[i][k]); err != nil {
					return err
				}
			}
			if q.Meta {
				m, _ := json.Marshal(map[string]any{"id": hex.EncodeToString(r.id[:]), "position": at[i], "key": r.key, "generation": g.root.Gen, "root": g.head.Root})
				if err := cpTarFile(tw, key+".zeros3.json", m); err != nil {
					return err
				}
			}
		}
		batch, at = batch[:0], at[:0]
		return nil
	}
	g.flush = flush
	err = g.walk(ctx, q.Plan, q.From, q.Count, func(pos int64, r *cpRec) error {
		if batch, at = append(batch, r), append(at, pos); len(batch) == cpAhead {
			return flush()
		}
		return nil
	})
	if err == nil {
		err = flush()
	}
	if err != nil {
		return err
	}
	return tw.Close()
}

func cpNames(r *cpRec) []string {
	l := make([]string, len(r.parts))
	for i, p := range r.parts {
		l[i] = p.name
	}
	return l
}

func cpTarFile(tw *tar.Writer, name string, b []byte) error {
	if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(b)), ModTime: time.Unix(0, 0), Typeflag: tar.TypeReg}); err != nil {
		return err
	}
	_, err := tw.Write(b)
	return err
}

// ---- show, verify, diff, one sample -------------------------------------------------------

// CorpusShown is a generation's head with where it is.
type CorpusShown struct {
	Tree       string           `json:"tree"`
	Generation uint64           `json:"generation"`
	Commitment string           `json:"commitment"`
	Head       json.RawMessage  `json:"head"`
	Splits     map[string]int64 `json:"splits,omitempty"` // samples of each, if asked for
}

func (s *Store) CorpusShow(tree string, gen uint64, splits bool) (*CorpusShown, error) {
	g, err := s.cpOpen(tree, gen)
	if err != nil {
		return nil, err
	}
	defer g.close()
	x := &CorpusShown{Tree: tree, Generation: g.root.Gen, Commitment: hex.EncodeToString(g.root.commit[:]), Head: g.raw}
	if splits {
		x.Splits = map[string]int64{}
		names := g.sourceNames()
		for i := range g.head.Pages {
			l, err := g.page(i)
			if err != nil {
				return nil, err
			}
			for _, r := range l {
				x.Splits[g.head.Split.of(r, names)]++
			}
		}
	}
	return x, nil
}

// CorpusVerified is what a verification found.
type CorpusVerified struct {
	Tree       string   `json:"tree"`
	Generation uint64   `json:"generation"`
	Root       string   `json:"root"`
	Samples    int64    `json:"samples"`
	Items      int64    `json:"items"`
	Bytes      int64    `json:"bytes_read"`
	Problems   []string `json:"problems,omitempty"` // at most 100
	OK         bool     `json:"ok"`
}

// CorpusVerify proves a generation from its own bytes: pages against the head and its root, the canonical order and ends of pages, every item
// against its SHA-256 and every sample against its ID. Nothing outside the tree is read.
func (s *Store) CorpusVerify(ctx context.Context, tree string, gen uint64) (*CorpusVerified, error) {
	g, err := s.cpOpen(tree, gen)
	if err != nil {
		return nil, err
	}
	defer g.close()
	v := &CorpusVerified{Tree: tree, Generation: g.root.Gen, Root: g.head.Root}
	var mu sync.Mutex
	bad := func(format string, a ...any) {
		mu.Lock()
		if len(v.Problems) < 100 {
			v.Problems = append(v.Problems, fmt.Sprintf(format, a...))
		}
		mu.Unlock()
	}
	var all []*cpRec
	var pages [][]*cpRec
	for i := range g.head.Pages {
		l, err := g.page(i)
		if err != nil {
			bad("page %d: %v", i, err)
			continue
		}
		all, pages = append(all, l...), append(pages, l)
	}
	items := map[*cpItem]bool{}
	var bytesN int64
	for i, r := range all {
		if i > 0 && all[i-1].at > r.at {
			bad("sample %x lies before the one before it", r.id[:8])
		}
		for _, p := range r.parts {
			items[p.item] = true
		}
		bytesN += r.bytes()
	}
	// The pages are those that the samples make.
	c := &cpCutter{}
	for _, r := range all {
		c.add(r)
	}
	c.cut()
	if len(v.Problems) == 0 && !slices.Equal(c.pages, g.head.Pages) {
		bad("the head's pages are not those that its samples make")
	}
	var sizes int64
	for it := range items {
		sizes += it.Size
	}
	if int64(len(all)) != g.head.Samples || bytesN != g.head.Bytes || int64(len(items)) != g.head.Items || sizes != g.head.ItemBytes {
		bad("the head counts %d samples, %d bytes, %d items, %d item bytes; there are %d, %d, %d, %d", g.head.Samples, g.head.Bytes, g.head.Items, g.head.ItemBytes, len(all), bytesN, len(items), sizes)
	}
	l := make([]*cpItem, 0, len(items))
	for it := range items {
		l = append(l, it)
	}
	slices.SortFunc(l, func(a, b *cpItem) int { return strings.Compare(a.Path, b.Path) })
	var read int64
	parallelFor(len(l), min(8, maintWorkers()), 1, func(i int) {
		if ctx.Err() != nil {
			return
		}
		it := l[i]
		f, err := g.rd.Open(corpusData + it.Path)
		if err != nil {
			bad("%s: %v", it.Path, err)
			return
		}
		h := sha256.New()
		n, err := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
		mu.Lock()
		read += n
		mu.Unlock()
		if err != nil || n != it.Size || hex.EncodeToString(h.Sum(nil)) != it.SHA256 {
			bad("%s: its bytes are not those that its pages name (%d bytes, %v)", it.Path, n, err)
		}
	})
	for _, l := range pages {
		if len(l) == 0 {
			continue
		}
		g.spansOf(l[0].page, l)
		parallelFor(len(l), min(8, maintWorkers()), 64, func(i int) {
			if ctx.Err() != nil {
				return
			}
			r := l[i]
			data, err := g.sample(r)
			if err != nil {
				bad("sample %x: %v", r.id[:8], err)
				return
			}
			if cpSampleID(cpNames(r), data) != r.id {
				bad("sample %x (%s) has other bytes than its ID", r.id[:8], r.key)
			}
		})
		g.dropSpans(l[0].page)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	v.Samples, v.Items, v.Bytes, v.OK = int64(len(all)), int64(len(items)), read, len(v.Problems) == 0
	return v, nil
}

// CorpusDiff is what differs between two generations, by sample ID: a sample that moved, or got another key, is neither.
type CorpusDiff struct {
	From      CorpusRef        `json:"from"`
	To        CorpusRef        `json:"to"`
	Added     int64            `json:"added"`
	Removed   int64            `json:"removed"`
	Same      int64            `json:"same"`
	PagesRead int              `json:"pages_read"`
	Samples   []CorpusDiffLine `json:"samples,omitempty"` // at most limit
}

type CorpusDiffLine struct {
	Change string `json:"change"` // added, removed
	ID     string `json:"id"`
	Key    string `json:"key"`
}

func (s *Store) CorpusDiff(a CorpusRef, b CorpusRef, limit int) (*CorpusDiff, error) {
	ga, err := s.cpOpen(a.Tree, a.Generation)
	if err != nil {
		return nil, err
	}
	defer ga.close()
	gb, err := s.cpOpen(b.Tree, b.Generation)
	if err != nil {
		return nil, err
	}
	defer gb.close()
	d := &CorpusDiff{From: CorpusRef{a.Tree, ga.root.Gen, ga.head.Root, ""}, To: CorpusRef{b.Tree, gb.root.Gen, gb.head.Root, ""}}
	count := map[[32]byte]int{}
	keys := map[[32]byte]string{}
	for side, g := range []*cpGen{ga, gb} {
		other := map[string]bool{}
		for _, p := range []*cpGen{gb, ga}[side].head.Pages {
			other[p.SHA256] = true
		}
		for i, p := range g.head.Pages {
			if other[p.SHA256] {
				if side == 0 {
					d.Same += int64(p.Samples)
				}
				continue
			}
			l, err := g.page(i)
			if err != nil {
				return nil, err
			}
			d.PagesRead++
			for _, r := range l {
				if side == 0 {
					count[r.id]--
				} else {
					count[r.id]++
				}
				keys[r.id] = r.key
			}
		}
	}
	ids := make([][32]byte, 0, len(count))
	for id := range count {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(x, y [32]byte) int { return bytes.Compare(x[:], y[:]) })
	for _, id := range ids {
		n := count[id]
		for k := n; k != 0; {
			x := CorpusDiffLine{"added", hex.EncodeToString(id[:]), keys[id]}
			if k < 0 {
				x.Change, k = "removed", k+1
				d.Removed++
			} else {
				k--
				d.Added++
			}
			if len(d.Samples) < limit {
				d.Samples = append(d.Samples, x)
			}
		}
		if n == 0 {
			d.Same++
		}
	}
	return d, nil
}

// CorpusSampleProof is one sample with what proves that it is in a generation: the head (whose pages give the root) and its page.
type CorpusSampleProof struct {
	Corpus     string          `json:"corpus"`
	Generation uint64          `json:"generation"`
	Root       string          `json:"root"`
	Sample     CorpusIndexLine `json:"sample"`
	Page       int             `json:"page"`
	Line       int             `json:"line"` // in the page, from 0 for the line of items
	HeadText   string          `json:"head,omitempty"`
	PageText   string          `json:"page_text,omitempty"`
}

// CorpusSample finds a sample by ID, or by its place in a plan, with its proof.
func (s *Store) CorpusSample(ctx context.Context, tree string, gen uint64, id string, plan *CorpusPlan, pos int64, proof bool, w io.Writer) (*CorpusSampleProof, error) {
	g, err := s.cpOpen(tree, gen)
	if err != nil {
		return nil, err
	}
	defer g.close()
	var hit *cpRec
	if plan != nil {
		err = g.walk(ctx, *plan, pos, 1, func(_ int64, r *cpRec) error { hit = r; return nil })
	} else {
		var want []byte
		if want, err = hex.DecodeString(id); err != nil || len(want) != 32 {
			return nil, cpErr("%q is no sample ID", id)
		}
		for i := 0; i < len(g.head.Pages) && hit == nil && err == nil; i++ {
			var l []*cpRec
			if l, err = g.page(i); err == nil {
				for _, r := range l {
					if bytes.Equal(r.id[:], want) {
						hit = r
						break
					}
				}
			}
		}
	}
	if err != nil {
		return nil, err
	}
	if hit == nil {
		return nil, fmt.Errorf("%w: corpus %s@%d has no such sample", errNoSuchKey, tree, g.root.Gen)
	}
	x := &CorpusSampleProof{Corpus: tree, Generation: g.root.Gen, Root: g.head.Root, Sample: CorpusIndexLine{Position: pos, ID: hex.EncodeToString(hit.id[:]), Key: hit.key}}
	for _, p := range hit.parts {
		x.Sample.Parts = append(x.Sample.Parts, CorpusIndexRange{p.name, corpusData + p.item.Path, p.off, p.n})
	}
	for i := range g.head.Pages {
		if g.head.Pages[i].First > hit.at {
			break
		}
		l, err := g.page(i)
		if err != nil {
			return nil, err
		}
		if k := slices.IndexFunc(l, func(r *cpRec) bool { return r.id == hit.id && r.key == hit.key && r.at == hit.at }); k >= 0 {
			x.Page, x.Line = i, k+1
			if proof {
				b, err := treeReadAll(g.rd, g.head.Pages[i].path(), 1<<30)
				if err != nil {
					return nil, err
				}
				x.HeadText, x.PageText = string(g.raw), string(b)
			}
			break
		}
	}
	if w != nil {
		tw := tar.NewWriter(w)
		for _, p := range hit.parts {
			b, err := g.read(p)
			if err != nil {
				return nil, err
			}
			if err := cpTarFile(tw, hit.key+"."+p.name, b); err != nil {
				return nil, err
			}
		}
		return x, tw.Close()
	}
	return x, nil
}

// ---- requests -----------------------------------------------------------------------------

func (srv *Server) handleCorpus(w http.ResponseWriter, r *http.Request, rawPath, rawQuery string, check payloadCheck, release func()) {
	s := srv.store
	sub := strings.TrimPrefix(rawPath, zeros3CorpusPath)
	if r.Method == http.MethodPost && sub == "" {
		body, ok := readBufferedBodyLimit(w, r, rawPath, check, 16<<20)
		if !ok {
			return
		}
		var q CorpusBuild
		err := volJSON(body, &q)
		var res *CorpusBuilt
		if err == nil {
			res, err = s.CorpusBuild(r.Context(), q)
		}
		if err != nil {
			writeDatasetError(w, err)
			return
		}
		writeSyncJSON(w, http.StatusOK, res)
		return
	}
	if r.Method != http.MethodGet {
		writeVolumeError(w, cpErr("%s %s is not served", r.Method, rawPath))
		return
	}
	if q, err := url.ParseQuery(rawQuery); err == nil { // a presigned URL, as readers of streams take them (webdataset's curl)
		for k := range q {
			if strings.HasPrefix(k, "X-Amz-") {
				q.Del(k)
			}
		}
		rawQuery = q.Encode()
	}
	p := parseVolQuery(rawQuery, "tree", "generation", "commitment", "split", "shuffle", "seed", "epoch", "window", "rank", "world", "from", "count",
		"format", "meta", "splits", "with", "with_generation", "limit", "id", "position", "proof", "data")
	tree, gen := p.q.Get("tree"), uint64(p.num("generation", false))
	plan := CorpusPlan{Split: p.q.Get("split"), Shuffle: p.q.Get("shuffle"), Seed: p.q.Get("seed"), Epoch: uint64(p.num("epoch", false)),
		Window: int(p.num("window", false)), Rank: int(p.num("rank", false)), World: int(p.num("world", false))}
	if p.err != nil {
		writeVolumeError(w, p.err)
		return
	}
	var res any
	var err error
	switch sub {
	case "":
		q := CorpusQuery{Tree: tree, Generation: gen, Commitment: p.q.Get("commitment"), Plan: plan, From: p.num("from", false), Count: -1, Format: p.q.Get("format"), Meta: p.flag("meta")}
		if p.q.Has("count") {
			q.Count = p.num("count", true)
		}
		if p.err != nil {
			writeVolumeError(w, p.err)
			return
		}
		out := &firstWrite{w: w, start: func() {
			w.Header().Set("Content-Type", cmp.Or(map[string]string{"index": datasetFeedType}[q.Format], "application/x-tar"))
			w.WriteHeader(http.StatusOK)
		}}
		bw := bufio.NewWriterSize(out, 1<<20)
		if err = s.CorpusStream(r.Context(), q, bw, release); err == nil {
			err = bw.Flush()
		}
		if err != nil && out.begun {
			panic(http.ErrAbortHandler) // a stream that breaks off is not a shorter one
		} else if err != nil {
			writeDatasetError(w, err)
		}
		return
	case "/show":
		res, err = s.CorpusShow(tree, gen, p.flag("splits"))
	case "/verify":
		res, err = s.CorpusVerify(r.Context(), tree, gen)
	case "/diff":
		limit := int(p.num("limit", false))
		res, err = s.CorpusDiff(CorpusRef{Tree: tree, Generation: gen}, CorpusRef{Tree: cmp.Or(p.q.Get("with"), tree), Generation: uint64(p.num("with_generation", false))}, cmp.Or(limit, 1000))
	case "/sample":
		var pl *CorpusPlan
		if p.q.Has("position") {
			pl = &plan
		}
		if p.flag("data") {
			var buf bytes.Buffer
			if _, err = s.CorpusSample(r.Context(), tree, gen, p.q.Get("id"), pl, p.num("position", false), false, &buf); err == nil {
				w.Header().Set("Content-Type", "application/x-tar")
				w.Write(buf.Bytes())
				return
			}
		} else {
			res, err = s.CorpusSample(r.Context(), tree, gen, p.q.Get("id"), pl, p.num("position", false), p.flag("proof"), nil)
		}
	default:
		err = cpErr("%s is not served", rawPath)
	}
	if err == nil {
		err = p.err
	}
	if err != nil {
		writeDatasetError(w, err)
		return
	}
	writeSyncJSON(w, http.StatusOK, res)
}

// ---- the command ----------------------------------------------------------------------------

const corpusUsage = `usage: zeros3 corpus COMMAND [-endpoint URL | -store DIR] ...
  build [-create] [-samples auto|tar|lines|files] [-split NAME=W,...[:SEED] | dir | none] [-fresh] [-plan]
        [-parent TREE@G]... [-derive KEY=VALUE]... TREE SOURCE...
        the next generation; SOURCE is [NAME=]snapshot:ID[/PREFIX], capture:SERIES@N[:MEMBER], tree:ID[@G][/DIR] or corpus:ID[@G][:SPLIT,...]
  show [-splits] TREE[@G]         the head
  read [-split S] [-shuffle none|global|window] [-seed S] [-epoch E] [-window PAGES] [-rank R -world W]
       [-from N] [-count N] [-format tar|index] [-meta] TREE[@G]   samples to stdout, as WebDataset's tar or as lines
  sample [-id ID | -position N plan...] [-proof] [-data] TREE[@G]
  verify TREE[@G]                 every page, item and sample against what names it
  diff [-limit N] TREE[@G] [TREE@]G   samples added and removed`

func corpusArg(x string) (tree string, gen uint64, err error) {
	tree, g, ok := strings.Cut(x, "@")
	if ok {
		if gen, err = strconv.ParseUint(g, 10, 64); err == nil && gen == 0 {
			err = errors.New("no generation")
		}
	}
	if err != nil || !validSnapshotUUID(tree) {
		return "", 0, fmt.Errorf("%q is not TREE or TREE@G", x)
	}
	return tree, gen, nil
}

// parseCorpusSource reads [NAME=]KIND:...
func parseCorpusSource(x string) (src CorpusSource, err error) {
	if i := strings.Index(x, "="); i > 0 && !strings.Contains(x[:i], ":") {
		src.Name, x = x[:i], x[i+1:]
	}
	kind, rest, _ := strings.Cut(x, ":")
	switch kind {
	case "snapshot":
		src.Snapshot, src.Prefix, _ = strings.Cut(rest, "/")
	case "capture":
		a, member, _ := strings.Cut(rest, ":")
		src.Capture, src.Member = a, member
	case "tree", "corpus":
		id, dir, _ := strings.Cut(rest, "/")
		var gen uint64
		if a, b, ok := strings.Cut(id, ":"); ok && kind == "corpus" {
			id, src.Splits = a, strings.Split(b, ",")
		}
		if id, gen, err = corpusArg(id); err != nil {
			return src, err
		}
		if src.Gen = gen; kind == "tree" {
			src.Tree, src.Prefix = id, dir
		} else {
			src.Corpus = id
		}
	default:
		return src, fmt.Errorf("%q is not [NAME=]snapshot:ID[/PREFIX], capture:SERIES@N[:MEMBER], tree:ID[@G][/DIR] or corpus:ID[@G][:SPLITS]", x)
	}
	return src, nil
}

func corpusNeeds(cfg syncClientConfig) error {
	d, err := discoverZeroS3(cfg)
	if err == nil && d.Corpus < corpusAPI {
		err = errors.New("the server knows no corpora")
	}
	return err
}

func runCorpus(args []string) {
	if len(args) == 0 || !slices.Contains([]string{"build", "show", "read", "sample", "verify", "diff"}, args[0]) {
		fmt.Fprintln(os.Stderr, corpusUsage)
		os.Exit(2)
	}
	cmd := args[0]
	f := flag.NewFlagSet("corpus "+cmd, flag.ExitOnError)
	f.Usage = func() { fmt.Fprintln(f.Output(), corpusUsage) }
	dir := f.String("store", "", "")
	create, fresh, dry := f.Bool("create", false, ""), f.Bool("fresh", false, ""), f.Bool("plan", false, "")
	samples, split, splits := f.String("samples", "", ""), f.String("split", "", ""), f.Bool("splits", false, "")
	var parents, derive stringsFlag
	f.Var(&parents, "parent", "")
	f.Var(&derive, "derive", "")
	shuffle, seed, epoch, window := f.String("shuffle", "", ""), f.String("seed", "", ""), f.Uint64("epoch", 0, ""), f.Int("window", 0, "")
	rank, world, from, count := f.Int("rank", 0, ""), f.Int("world", 0, ""), f.Int64("from", 0, ""), f.Int64("count", -1, "")
	format, meta, limit := f.String("format", "", ""), f.Bool("meta", false, ""), f.Int("limit", 0, "")
	id, position, proof, data := f.String("id", "", ""), f.Int64("position", -1, ""), f.Bool("proof", false, ""), f.Bool("data", false, "")
	online := snapshotExportFlags(f)
	f.Parse(args[1:])
	cfg, remote := online()
	res, err := func() (res any, err error) {
		if archiveSources(*dir != "", remote) != 1 {
			return nil, errors.New("give one of -store and -endpoint")
		}
		if f.NArg() < 1 || cmd != "build" && cmd != "diff" && f.NArg() != 1 || cmd == "diff" && f.NArg() != 2 || cmd == "build" && f.NArg() < 2 {
			f.Usage()
			os.Exit(2)
		}
		tree, gen, err := corpusArg(f.Arg(0))
		if err != nil {
			return nil, err
		}
		if !remote {
			s, done, err := captureOpen(*dir, nil, cmd == "build")
			if err != nil {
				return nil, err
			}
			defer func() { err = errors.Join(err, done()) }()
			cfg = s.viewClient()
		}
		if err := corpusNeeds(cfg); err != nil {
			return nil, err
		}
		q := url.Values{"tree": {tree}}
		if gen > 0 {
			q.Set("generation", fmt.Sprint(gen))
		}
		plan := func() {
			for k, v := range map[string]string{"split": *split, "shuffle": *shuffle, "seed": *seed, "format": *format} {
				if v != "" {
					q.Set(k, v)
				}
			}
			for k, v := range map[string]int64{"epoch": int64(*epoch), "window": int64(*window), "rank": int64(*rank), "world": int64(*world), "from": *from} {
				if v != 0 {
					q.Set(k, fmt.Sprint(v))
				}
			}
		}
		switch cmd {
		case "build":
			if gen != 0 {
				return nil, errors.New("build names a tree, not a generation")
			}
			b := CorpusBuild{Version: corpusAPI, Tree: tree, Create: *create, Samples: *samples, Fresh: *fresh, DryRun: *dry}
			if b.Split, err = parseCorpusSplit(*split); err != nil {
				return nil, err
			}
			for _, x := range f.Args()[1:] {
				src, err := parseCorpusSource(x)
				if err != nil {
					return nil, err
				}
				b.Sources = append(b.Sources, src)
			}
			for _, x := range parents {
				t, g, err := corpusArg(x)
				if err != nil || g == 0 {
					return nil, fmt.Errorf("-parent %q is not TREE@G", x)
				}
				b.Parents = append(b.Parents, CorpusRef{Tree: t, Generation: g})
			}
			for _, x := range derive {
				k, v, ok := strings.Cut(x, "=")
				if !ok {
					return nil, fmt.Errorf("-derive %q is not KEY=VALUE", x)
				}
				if b.Derivation == nil {
					b.Derivation = map[string]string{}
				}
				b.Derivation[k] = v
			}
			body, err := json.Marshal(b)
			if err != nil {
				return nil, err
			}
			r := &CorpusBuilt{}
			return r, viewSend(cfg, http.MethodPost, zeros3CorpusPath, body, r)
		case "show":
			if *splits {
				q.Set("splits", "1")
			}
			r := &CorpusShown{}
			return r, viewSend(cfg, http.MethodGet, zeros3CorpusPath+"/show?"+q.Encode(), nil, r)
		case "verify":
			r := &CorpusVerified{}
			if err := viewSend(cfg, http.MethodGet, zeros3CorpusPath+"/verify?"+q.Encode(), nil, r); err != nil {
				return nil, err
			}
			if !r.OK {
				volPrint(r)
				return nil, errors.New("the corpus is damaged")
			}
			return r, nil
		case "diff":
			t, g, err := corpusArg(f.Arg(1))
			if err != nil {
				if g, err = strconv.ParseUint(f.Arg(1), 10, 64); err != nil {
					return nil, fmt.Errorf("%q is not [TREE@]G", f.Arg(1))
				}
				t = tree
			}
			q.Set("with", t)
			q.Set("with_generation", fmt.Sprint(g))
			if *limit > 0 {
				q.Set("limit", fmt.Sprint(*limit))
			}
			r := &CorpusDiff{}
			return r, viewSend(cfg, http.MethodGet, zeros3CorpusPath+"/diff?"+q.Encode(), nil, r)
		case "sample":
			plan()
			q.Del("from")
			if *position >= 0 {
				q.Set("position", fmt.Sprint(*position))
			} else {
				q.Set("id", *id)
			}
			if *data {
				q.Set("data", "1")
				resp, err := cfg.signAndDoStream(context.Background(), http.MethodGet, zeros3CorpusPath+"/sample?"+q.Encode(), nil, nil)
				if err != nil {
					return nil, err
				}
				defer resp.Body.Close()
				if resp.StatusCode != http.StatusOK {
					b, _ := readAllLimited(resp.Body, 64<<10)
					return nil, nativeError(resp, b)
				}
				_, err = io.Copy(os.Stdout, resp.Body)
				return nil, err
			}
			if *proof {
				q.Set("proof", "1")
			}
			r := &CorpusSampleProof{}
			return r, viewSend(cfg, http.MethodGet, zeros3CorpusPath+"/sample?"+q.Encode(), nil, r)
		}
		plan()
		if *count >= 0 {
			q.Set("count", fmt.Sprint(*count))
		}
		if *meta {
			q.Set("meta", "1")
		}
		resp, err := cfg.signAndDoStream(context.Background(), http.MethodGet, zeros3CorpusPath+"?"+q.Encode(), nil, nil)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			b, _ := readAllLimited(resp.Body, 64<<10)
			return nil, nativeError(resp, b)
		}
		w := bufio.NewWriterSize(os.Stdout, 1<<20)
		if _, err = io.Copy(w, resp.Body); err != nil {
			return nil, err
		}
		return nil, w.Flush()
	}()
	if err != nil {
		fmt.Fprintf(os.Stderr, "zeros3: corpus %s: %v\n", cmd, strings.ReplaceAll(err.Error(), errVolumeArgument.Error()+": corpus: ", ""))
		os.Exit(1)
	}
	if res != nil {
		volPrint(res)
	}
}

// ---- feeds of datasets by catalogs (section 16ze3) ------------------------------------------

// dsFast is a feed between two versions whose snapshots are catalogs: only the rows that differ are read.
type dsFast struct {
	q        DatasetQuery
	h        DatasetHead
	old, now []dsFile
	toFiles  int
	unpin    []func()
}

func (f *dsFast) close() {
	for _, u := range f.unpin {
		u()
	}
}

// dsFeedSlow makes every feed list both versions, for tests that compare the two ways.
var dsFeedSlow = false

// dsFeedFast returns nil if the feed needs both lists: a selection, no base, or a snapshot that is no catalog.
func (s *Store) dsFeedFast(ctx context.Context, q DatasetQuery, where []dsWhere) (*dsFast, error) {
	if dsFeedSlow || len(where) > 0 || q.Since == "none" {
		return nil, nil
	}
	to, err := s.datasetAtLight(q.Series, q.Generation, q.Member)
	if err != nil {
		return nil, err
	}
	series, gen, err := q.base(to.m.Name)
	if err != nil {
		return nil, err
	}
	from, err := s.datasetAtLight(series, gen, to.m.Name)
	if err != nil {
		return nil, err
	}
	f := &dsFast{q: q, unpin: []func(){s.snapPin(from.m.ID), s.snapPin(to.m.ID)}}
	ok := false
	defer func() {
		if !ok {
			f.close()
		}
	}()
	if q.Commitment != "" && q.Commitment != from.c.Commitment {
		return nil, fmt.Errorf("%w: dataset: %s is there with commitment %s, not %s: it has another history", errVolumeConflict, from.name, from.c.Commitment, q.Commitment)
	}
	a, err := s.snapCatalogAt(from.m.ID)
	if err != nil {
		return nil, err
	}
	b, err := s.snapCatalogAt(to.m.ID)
	if err != nil {
		return nil, err
	}
	pre := to.m.listPrefix()
	if a == nil || b == nil || a.bucket != b.bucket || a.prefix != to.m.Prefix || b.prefix != to.m.Prefix || from.m.Prefix != to.m.Prefix || from.m.Bucket != to.m.Bucket || a.bucket != to.m.Bucket {
		return nil, nil
	}
	rows, err := s.snapCatalogDiff(a, b, pre) // a catalog of prefix x holds the keys below x/
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		if r.was != nil {
			f.old = append(f.old, dsFile{path: r.was.Key[len(pre):], e: r.was, part: dsParts(r.was.Key[len(pre):])})
		}
		if r.now != nil {
			f.now = append(f.now, dsFile{path: r.now.Key[len(pre):], e: r.now, part: dsParts(r.now.Key[len(pre):])})
		}
	}
	f.h = DatasetHead{Format: datasetFormat, Version: 1, Name: to.c.Name, Member: to.m.Name, Bucket: to.m.Bucket, Prefix: pre, Where: q.Where, Schemas: []DatasetSchema{}}
	f.h.From = &DatasetSide{Capture: from.name, Commitment: from.c.Commitment, Created: from.c.Created, Files: int(a.objects), Bytes: a.bytes}
	f.h.To = DatasetSide{Capture: to.name, Commitment: to.c.Commitment, Created: to.c.Created, Files: int(b.objects), Bytes: b.bytes}
	f.toFiles, ok = int(b.objects), true
	return f, nil
}

func (f *dsFast) write(s *Store, ctx context.Context, w io.Writer) error {
	l, _, err := s.dsCompare(ctx, f.old, f.now, true)
	if err != nil {
		return err
	}
	same := f.toFiles
	for i := range l {
		if l[i].now != nil {
			same--
		}
	}
	return dsWriteFeed(w, &f.h, l, same)
}

// ---- commitments of catalogs ------------------------------------------------------------------

// A snapshot's commitment is the SHA-256 of its descriptor, the portable form. Of a catalog that is a function of its root, which
// names the snapshot and commits to the rows (section 16zm), so the pair can be remembered: a capture that holds a catalog is then
// proven by its root, not by its rows made into a descriptor again.
var snapFrameSums = struct {
	sync.Mutex
	m map[[32]byte][32]byte
}{m: map[[32]byte][32]byte{}}

const snapFrameSumsMax = 1 << 14

// snapNoteCommitment remembers the commitment of a snapshot that was just published.
func (s *Store) snapNoteCommitment(id string, sum [32]byte) {
	if c, err := s.snapCatalogAt(id); err == nil && c != nil {
		snapFrameSums.Lock()
		if len(snapFrameSums.m) >= snapFrameSumsMax {
			clear(snapFrameSums.m)
		}
		snapFrameSums.m[c.commit] = sum
		snapFrameSums.Unlock()
	}
}

// snapshotCommitment is the SHA-256 of a snapshot's descriptor.
func (s *Store) snapshotCommitment(id string) ([32]byte, error) {
	c, err := s.snapCatalogAt(id)
	if err == nil && c != nil {
		snapFrameSums.Lock()
		sum, ok := snapFrameSums.m[c.commit]
		snapFrameSums.Unlock()
		if ok {
			return sum, nil
		}
	}
	_, frame, err := s.readSnapshotFrame(id)
	if err != nil {
		return [32]byte{}, err
	}
	sum := sha256.Sum256(frame)
	if c != nil {
		snapFrameSums.Lock()
		if len(snapFrameSums.m) >= snapFrameSumsMax {
			clear(snapFrameSums.m)
		}
		snapFrameSums.m[c.commit] = sum
		snapFrameSums.Unlock()
	}
	return sum, nil
}

// knownSHA is "SHA-256 size" of a changed item if the store knows it without reading it: a snapshot's object.
func (b *cpBuild) knownSHA(c *cpChange) string {
	if c.it.e == nil {
		return ""
	}
	f, err := b.snapView(c.it).open(c.it.e)
	if err != nil || f.sm.man.ObjectSHA256 == "" {
		return ""
	}
	return f.sm.man.ObjectSHA256 + " " + fmt.Sprint(f.Size)
}

// cpMoved makes the samples of an item that came out of those of one with the same bytes that went.
func cpMoved(c *cpChange, l []*cpRec) (*cpItem, []*cpRec) {
	old := l[0].parts[0].item
	it := &cpItem{Path: c.path, SHA256: old.SHA256, Size: old.Size}
	out := make([]*cpRec, 0, len(l))
	for _, r := range l {
		if r.parts[0].item != old {
			continue // another item of the same bytes
		}
		n := &cpRec{id: r.id, key: r.key, at: c.path, parts: make([]cpPart, len(r.parts))}
		if base := strings.TrimSuffix(old.Path, path.Ext(old.Path)); strings.HasPrefix(r.key, base+"/") && cpModeOf("auto", c.path) == "lines" {
			n.key = strings.TrimSuffix(c.path, path.Ext(c.path)) + r.key[len(base):] // a line's key is its file's name and its number
		}
		for k, p := range r.parts {
			n.parts[k] = cpPart{p.name, it, p.off, p.n}
		}
		out = append(out, n)
	}
	return it, out
}

// same reports whether an item of a source is the base's item of its path, without reading either: a snapshot's object by the SHA-256 that
// its manifest has, a tree's file by its extents, which the base's file names again when it took it (an extent of other chunks, or bytes
// that were copied, count as a change, and are read).
func (b *cpBuild) same(it *cpSrcItem, o *cpItem) (bool, error) {
	if it.e != nil {
		k := b.knownSHA(&cpChange{it: it})
		return k == o.SHA256+" "+fmt.Sprint(o.Size), nil
	}
	info, err := it.rd.Stat(it.rpath)
	if err != nil {
		return false, err
	}
	a, err := cpTreeVersion(it.rd, info)
	if err != nil {
		return false, err
	}
	mine, err := b.base.rd.Stat(corpusData + o.Path)
	if err != nil {
		return false, err
	}
	m, err := cpTreeVersion(b.base.rd, mine)
	return a == m, err
}
