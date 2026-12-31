package main

// =============================================================================
// 16zu2. Derivations: trees made of immutable inputs by declared operators, reused across generations (`zeros3 derive`, DF238)
//
// `compose` (section 16zu) puts ranges of roots into a tree once and keeps nothing of how. A release tarball, a set of wheels, a
// dataset in tar shards has to be unpacked before anyone can list, mount, sync or diff what is in it, and the next release is
// unpacked again from the start, also where most of it is the same. A derivation is that work declared once and kept up:
//
// Recipe. Data, never code: named inputs and steps. An input is a tree (a generation, or the head when the derivation runs) below
// a path, or the objects below a bucket's prefix. A step takes the files of one input that its patterns select and either copies
// them, or unpacks them (tar, tar.gz, tar.bz2, zip and its kinds, gzip), each archive into a directory of its own named by its path
// without the suffix, below the step's directory. There is nothing else: no scripts, no external program, no network. Every
// operator has a version; a change of what it makes is a new version.
//
// Identities, kept apart:
//   - the recipe's structural ID: SHA-256 of the canonical recipe without the inputs' IDs and generations;
//   - an input's version: the commitment of the tree generation, or of the snapshot made of the prefix;
//   - a file's identity: the SHA-256 of an object as its manifest records it (its flat digest), or, of a tree's file, the
//     SHA-256 of its chunk list (structural: equal lists are equal bytes, different ones may be too);
//   - a unit (one selected file of one step): SHA-256 of operator, version, parameters and the file's identity. Its outcome is
//     the directory (or file) that the record says it made, at the recorded output generation.
// Equal keys are the only reuse: nothing guesses that two different inputs mean the same.
//
// Record. A derivation is a series of captures (section 16zj): each generation has capture.json, whose members are the inputs
// (tree generations, a snapshot made of an object prefix) and the output tree generation, and beside it derive.json and
// derive-units.jsonl. So a record keeps what it names from retention as every capture does, `derive prune -keep N` (or
// capture prune) ends that, and the output generations and snapshots it made go with the last record that names them.
// Captures' moves, archives, restores and checks take derivations as they are.
//
// Running. The output tree goes on from the generation the last record names. A unit whose key and place are the same is not
// touched; one whose key is found at another place, in any generation that a record of the series names, is copied by naming
// its chunks; the rest is made. Members of uncompressed tars and stored zip members name the input's chunks, compressed ones are
// decoded and stored. Of a zip that changed, a member whose compressed bytes have the SHA-256 of one already made is taken from
// there. Directories that no archive names get mode 0755 and time 0, so a generation depends on the recipe and the inputs only,
// whatever came before; its representation (inode numbers, map) may differ. Whatever the units would put into one place twice,
// or into each other, is a conflict; a member with an unsafe name, an unknown format, a broken archive is a problem; with either,
// nothing is published. A long run commits a partial generation and record now and then (complete false): what is made is
// usable, and a run with the same recipe goes on from it.
//
// Checking. `derive verify` opens the recorded input generations, decodes everything again without writing, and compares every
// path, type, mode, owner, time, link, extended attribute and SHA-256 of bytes with the output generation.
//
//	POST /_zeros3/v1/derive                          run (DeriveRequest): a new derivation, or the next generation of one
//	GET  /_zeros3/v1/derive?series=&generation=      the record; with verify=1 the check
// =============================================================================

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"cmp"
	"compress/bzip2"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path"
	"slices"
	"strings"
	"time"
)

const (
	zeros3DerivePath = "/_zeros3/v1/derive"

	deriveFormat     = "zeros3-derive"
	deriveVersion    = 1 // of recipes, requests and records
	deriveAPI        = 1
	deriveFile       = "derive.json"
	deriveUnitsFile  = "derive-units.jsonl"
	deriveOutput     = "derived" // the output's member name
	deriveMaxInputs  = 32
	deriveMaxSteps   = 64
	deriveMaxPattern = 64
	deriveMaxUnits   = 1 << 20
	deriveMaxMembers = 1 << 20 // of one archive
	deriveListed     = 64      // problems and conflicts in an answer
	deriveCheckpoint = 1 << 30 // bytes made between partial generations
)

// deriveOps are the operators and their versions. A change of the bytes, names or attributes an operator makes needs a new version.
var deriveOps = map[string]int{"copy": 1, "unpack": 1}

var (
	errDerive         = fmt.Errorf("%w: derive", errVolumeArgument)
	errDeriveConflict = fmt.Errorf("%w: derive: conflicts", errVolumeConflict)
	errDeriveProblem  = fmt.Errorf("%w: derive: refused inputs", errVolumeArgument)
)

func deriveErr(format string, a ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{errDerive}, a...)...)
}

// DeriveInput is a named input of a recipe: a tree below Path, or the objects below a bucket's Prefix.
type DeriveInput struct {
	Name       string `json:"name"`
	Tree       string `json:"tree,omitempty"`
	Generation uint64 `json:"generation,omitempty"` // 0: the head when it runs
	Path       string `json:"path,omitempty"`
	Bucket     string `json:"bucket,omitempty"`
	Prefix     string `json:"prefix,omitempty"`
}

// DeriveStep applies one operator to the files of one input that its patterns select. A pattern (path.Match) with a slash is
// matched with the path below the input, one without with the file's name. No include selects all.
type DeriveStep struct {
	Input   string   `json:"input"`
	Op      string   `json:"op"` // copy or unpack
	Include []string `json:"include,omitempty"`
	Exclude []string `json:"exclude,omitempty"`
	To      string   `json:"to,omitempty"`    // a directory of the output
	Strip   int      `json:"strip,omitempty"` // unpack: leading components of members' paths that are dropped, as tar --strip-components
}

// DeriveRecipe is what a derivation makes, as data.
type DeriveRecipe struct {
	Version int           `json:"version"`
	Inputs  []DeriveInput `json:"inputs"`
	Steps   []DeriveStep  `json:"steps"`
}

// DeriveRequest runs a derivation: New with a recipe makes one, otherwise the series' next generation is derived, with its
// recorded recipe unless another is given.
type DeriveRequest struct {
	Version    int           `json:"version"`
	Series     string        `json:"series,omitempty"`
	New        bool          `json:"new,omitempty"`
	Name       string        `json:"name,omitempty"`
	Operation  string        `json:"operation"` // a UUID; a repeated request answers with the record it made
	Recipe     *DeriveRecipe `json:"recipe,omitempty"`
	Keep       int           `json:"keep,omitempty"`             // records to keep afterwards; 0: all
	Plan       bool          `json:"plan,omitempty"`             // say what a run would do; nothing is written
	Checkpoint int64         `json:"checkpoint_bytes,omitempty"` // 0: deriveCheckpoint
}

// DeriveResolved is an input as one run had it.
type DeriveResolved struct {
	Name       string `json:"name"`
	Kind       string `json:"kind"` // tree or snapshot
	ID         string `json:"id"`
	Generation uint64 `json:"generation,omitempty"`
	Commitment string `json:"commitment"`
	Content    string `json:"content,omitempty"` // of a snapshot: SHA-256 of its entries, whatever its ID
	Files      int    `json:"files"`
}

// DeriveWork says what a run did. Bytes named are taken by naming chunks of inputs or of earlier outputs; bytes decoded are
// what decompression made; bytes written are stored as new content (deduplicated as any write is).
type DeriveWork struct {
	Units         int   `json:"units"`
	Kept          int   `json:"kept"`  // same key at the same place: not touched
	Moved         int   `json:"moved"` // same key found elsewhere in the series: copied by naming chunks
	Made          int   `json:"made"`
	Removed       int   `json:"removed"`
	Members       int64 `json:"members"`        // entries made by unpacking
	MembersReused int64 `json:"members_reused"` // zip members taken from an earlier output by their compressed bytes
	Named         int64 `json:"bytes_named"`
	Decoded       int64 `json:"bytes_decoded"`
	Written       int64 `json:"bytes_written"`
	Read          int64 `json:"bytes_read"` // of inputs, to read archives and hash members
	Checkpoints   int   `json:"checkpoints,omitempty"`
	Micros        int64 `json:"micros"`
}

// DeriveOutputRef is the output generation of a record.
type DeriveOutputRef struct {
	Tree       string `json:"tree"`
	Generation uint64 `json:"generation"`
	Commitment string `json:"commitment"`
	Files      int64  `json:"files"`
	Dirs       int64  `json:"directories"`
	Bytes      int64  `json:"bytes"`
}

// DeriveRecord is derive.json.
type DeriveRecord struct {
	Format     string           `json:"format"`
	Version    int              `json:"version"`
	Series     string           `json:"series"`
	Generation uint64           `json:"generation"`
	Name       string           `json:"name,omitempty"`
	Operation  string           `json:"operation"`
	Created    time.Time        `json:"created"`
	Recipe     DeriveRecipe     `json:"recipe"`
	RecipeID   string           `json:"recipe_id"`
	Operators  map[string]int   `json:"operators"`
	Inputs     []DeriveResolved `json:"inputs"`
	InputsID   string           `json:"inputs_id"` // SHA-256 of the recipe ID and the inputs' commitments
	Output     DeriveOutputRef  `json:"output"`
	Complete   bool             `json:"complete"`
	Units      int              `json:"units"`
	UnitsSHA   string           `json:"units_sha256"` // of derive-units.jsonl
	Work       DeriveWork       `json:"work"`
}

// deriveUnit is one line of derive-units.jsonl: what one selected file of one step made, and where.
type deriveUnit struct {
	Step    int            `json:"step"`
	Path    string         `json:"path"` // below the input
	ID      string         `json:"id"`   // the file's identity
	Key     string         `json:"key"`
	Target  string         `json:"target"` // in the output: the directory of an unpacked archive, a copied file
	Files   int64          `json:"files"`
	Bytes   int64          `json:"bytes"`
	Members []deriveMember `json:"members,omitempty"` // of a zip: decoded members by the key of their compressed bytes
}

type deriveMember struct {
	Key  string `json:"k"`
	Path string `json:"p"` // below the target
}

// DeriveResult is a record with what only the server knows.
type DeriveResult struct {
	DeriveRecord
	Commitment string         `json:"commitment,omitempty"` // of the series' generation
	Present    bool           `json:"present,omitempty"`    // nothing changed, or the operation was done before
	Planned    bool           `json:"planned,omitempty"`
	Pruned     *CapturePruned `json:"pruned,omitempty"`
}

// DeriveRefusal lists why a run published nothing.
type DeriveRefusal struct {
	Conflicts []string `json:"conflicts,omitempty"`
	Problems  []string `json:"problems,omitempty"`
	More      int      `json:"more,omitempty"`
}

func (r *DeriveRefusal) Error() string {
	var all []string
	for _, c := range r.Conflicts {
		all = append(all, "conflict: "+c)
	}
	for _, p := range r.Problems {
		all = append(all, p)
	}
	more := ""
	if r.More > 0 {
		more = fmt.Sprintf(" and %d more", r.More)
	}
	return strings.Join(all, "; ") + more
}

func (r *DeriveRefusal) Unwrap() error {
	if len(r.Conflicts) > 0 {
		return errDeriveConflict
	}
	return errDeriveProblem
}

func (r *DeriveRefusal) add(conflict bool, format string, a ...any) {
	if len(r.Conflicts)+len(r.Problems) >= deriveListed {
		r.More++
		return
	}
	if conflict {
		r.Conflicts = append(r.Conflicts, fmt.Sprintf(format, a...))
	} else {
		r.Problems = append(r.Problems, fmt.Sprintf(format, a...))
	}
}

func (r *DeriveRefusal) any() bool { return len(r.Conflicts)+len(r.Problems)+r.More > 0 }

// ---- recipes -----------------------------------------------------------------------

func deriveClean(p string) (string, bool) {
	p = strings.Trim(p, "/")
	if p == "" {
		return "", true
	}
	if !fs.ValidPath(p) {
		return "", false
	}
	for _, c := range strings.Split(p, "/") {
		if !ftNameOK(c) {
			return "", false
		}
	}
	return p, true
}

func (c *DeriveRecipe) check() error {
	if c.Version != deriveVersion {
		return deriveErr("recipe version %d (this build reads %d)", c.Version, deriveVersion)
	}
	if len(c.Inputs) == 0 || len(c.Inputs) > deriveMaxInputs || len(c.Steps) == 0 || len(c.Steps) > deriveMaxSteps {
		return deriveErr("a recipe has 1 to %d inputs and 1 to %d steps", deriveMaxInputs, deriveMaxSteps)
	}
	names := map[string]bool{}
	for i := range c.Inputs {
		in := &c.Inputs[i]
		low := strings.ToLower(in.Name)
		if !validBuildJob(in.Name) || low == deriveOutput || low == captureFile || names[low] {
			return deriveErr("input name %q: letters, digits, '.', '_' or '-', once, not %q", in.Name, deriveOutput)
		}
		names[low] = true
		var ok bool
		switch {
		case in.Tree != "" && in.Bucket == "" && in.Prefix == "":
			if !validSnapshotUUID(in.Tree) {
				return deriveErr("input %s: %q is not a tree's ID", in.Name, in.Tree)
			}
			in.Path, ok = deriveClean(in.Path)
		case in.Bucket != "" && in.Tree == "" && in.Path == "" && in.Generation == 0:
			in.Prefix, ok = strings.Trim(in.Prefix, "/"), true
		default:
			return deriveErr("input %s: a tree (with a path) or a bucket (with a prefix)", in.Name)
		}
		if !ok {
			return deriveErr("input %s: path %q", in.Name, in.Path)
		}
	}
	for i := range c.Steps {
		st := &c.Steps[i]
		if _, ok := deriveOps[st.Op]; !ok {
			return deriveErr("step %d: operator %q (known: copy, unpack)", i, st.Op)
		}
		if !names[strings.ToLower(st.Input)] {
			return deriveErr("step %d: no input %q", i, st.Input)
		}
		if len(st.Include)+len(st.Exclude) > deriveMaxPattern {
			return deriveErr("step %d: at most %d patterns", i, deriveMaxPattern)
		}
		for _, p := range slices.Concat(st.Include, st.Exclude) {
			if _, err := path.Match(p, ""); err != nil || p == "" {
				return deriveErr("step %d: pattern %q", i, p)
			}
		}
		var ok bool
		if st.To, ok = deriveClean(st.To); !ok {
			return deriveErr("step %d: directory %q", i, st.To)
		}
		if st.Strip < 0 || st.Strip > 64 || st.Strip > 0 && st.Op != "unpack" {
			return deriveErr("step %d: strip is for unpack, 0 to 64", i)
		}
	}
	return nil
}

func (c *DeriveRecipe) input(name string) *DeriveInput {
	for i := range c.Inputs {
		if strings.EqualFold(c.Inputs[i].Name, name) {
			return &c.Inputs[i]
		}
	}
	return nil
}

// id is the structural ID: what the recipe does, without which tree or bucket and which generation.
func (c *DeriveRecipe) id() string {
	type in struct {
		Name, Kind, Path string
	}
	type step struct {
		Input, Op        string
		Version          int
		Include, Exclude []string
		To               string
		Strip            int
	}
	v := struct {
		Format string
		Inputs []in
		Steps  []step
	}{Format: deriveFormat}
	for _, x := range c.Inputs {
		k, p := "tree", x.Path
		if x.Bucket != "" {
			k, p = "objects", x.Prefix
		}
		v.Inputs = append(v.Inputs, in{strings.ToLower(x.Name), k, p})
	}
	for _, s := range c.Steps {
		v.Steps = append(v.Steps, step{strings.ToLower(s.Input), s.Op, deriveOps[s.Op], s.Include, s.Exclude, s.To, s.Strip})
	}
	b, _ := json.Marshal(v)
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

func (st *DeriveStep) selects(rel string) bool {
	match := func(ps []string) bool {
		for _, p := range ps {
			x := rel
			if !strings.Contains(p, "/") {
				x = path.Base(rel)
			}
			if ok, _ := path.Match(p, x); ok {
				return true
			}
		}
		return false
	}
	return (len(st.Include) == 0 || match(st.Include)) && !match(st.Exclude)
}

// deriveSuffixes are cut from an archive's name to name its directory, longest first.
var deriveSuffixes = []string{".tar.gz", ".tar.bz2", ".tgz", ".tbz2", ".tar", ".zip", ".whl", ".jar", ".gz", ".bz2"}

func deriveStem(rel string) string {
	low := strings.ToLower(rel)
	for _, x := range deriveSuffixes {
		if strings.HasSuffix(low, x) && len(rel) > len(x) && !strings.HasSuffix(rel[:len(rel)-len(x)], "/") {
			return rel[:len(rel)-len(x)]
		}
	}
	return rel
}

func deriveKey(op string, strip int, meta, id string) string {
	h := sha256.New()
	fmt.Fprintf(h, "%s unit %s %d %d %q %s", deriveFormat, op, deriveOps[op], strip, meta, id)
	return hex.EncodeToString(h.Sum(nil))
}

// ---- inputs ---------------------------------------------------------------------------

// deriveSource is one file of an input.
type deriveSource struct {
	rel  string
	in   *composeInput
	info FileTreeInfo // of a tree's file; of an object Size and Mtime
	id   string
}

// deriveInputs holds the resolved inputs of a run.
type deriveInputs struct {
	s       *Store
	src     *rootSources
	trees   []*FileTreeReader
	views   []*SnapshotView
	made    []string // snapshots this run published
	drop    bool     // and removes on close: it publishes nothing
	res     []DeriveResolved
	files   map[string][]*deriveSource // by input name, lower case, ordered by path
	Read    int64
	problem DeriveRefusal
}

func (x *deriveInputs) close() {
	x.src.held.close()
	for _, r := range x.trees {
		r.Close()
	}
	for _, v := range x.views {
		v.Close()
	}
	if x.drop {
		for _, id := range x.made { // unpinned by now
			x.s.deleteSnapshot(id)
		}
		x.made = nil
	}
}

// undo has close remove the snapshots that a run that publishes nothing made.
func (x *deriveInputs) undo() { x.drop = true }

func deriveSnapContent(es []snapshotEntryV1) string {
	h := sha256.New()
	for _, e := range es {
		fmt.Fprintf(h, "%q %s %d %q\n", e.Key, e.ManifestSHA256, e.Size, e.ETag)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// resolve opens every input. last, if not nil, is the previous record: a snapshot whose entries are the same is used again.
// plan publishes nothing.
func (s *Store) deriveResolve(c *DeriveRecipe, last *DeriveRecord, plan bool) (*deriveInputs, error) {
	x := &deriveInputs{s: s, src: s.rootSources(), files: map[string][]*deriveSource{}}
	ok := false
	defer func() {
		if !ok {
			x.undo()
			x.close()
		}
	}()
	for i := range c.Inputs {
		in := &c.Inputs[i]
		r := DeriveResolved{Name: in.Name}
		var files []*deriveSource
		if in.Tree != "" {
			rd, err := s.FileTreeOpenReader(in.Tree, in.Generation)
			if err != nil {
				return nil, fmt.Errorf("input %s: %w", in.Name, err)
			}
			x.trees = append(x.trees, rd)
			r.Kind, r.ID, r.Generation, r.Commitment = "tree", in.Tree, rd.root.Gen, hex.EncodeToString(rd.root.commit[:])
			if err := rd.Walk(in.Path, func(i FileTreeInfo) error {
				if i.Type != 0 || i.Path == "" {
					return nil
				}
				f, err := rd.openInfo(i)
				if err != nil {
					return err
				}
				files = append(files, &deriveSource{rel: i.Path, in: f.composeInput(), info: i})
				return nil
			}); err != nil {
				return nil, fmt.Errorf("input %s: %w", in.Name, err)
			}
		} else {
			list := in.Prefix
			if list != "" {
				list += "/"
			}
			es, err := s.captureSnapshotEntries(in.Bucket, in.Prefix)
			if err != nil {
				return nil, fmt.Errorf("input %s: %w", in.Name, err)
			}
			r.Kind, r.Content = "snapshot", deriveSnapContent(es)
			if last != nil {
				for _, o := range last.Inputs {
					if strings.EqualFold(o.Name, in.Name) && o.Kind == "snapshot" && o.Content == r.Content {
						if v, err := s.SnapshotOpenView(o.ID); err == nil { // held until the record names it
							x.views = append(x.views, v)
							r.ID, r.Commitment = o.ID, o.Commitment
						}
					}
				}
			}
			if r.ID == "" && plan {
				r.ID = "(made by the run)"
			} else if r.ID == "" {
				m := &CaptureMember{Name: in.Name, Kind: "snapshot", Bucket: in.Bucket, Prefix: in.Prefix}
				if err := s.captureStore(m, rekey(es, list, "")); err != nil {
					return nil, fmt.Errorf("input %s: %w", in.Name, err)
				}
				r.ID, r.Commitment = m.ID, m.Commitment
				x.made = append(x.made, m.ID)
			}
			for _, e := range es {
				rel := strings.TrimPrefix(e.Key, list)
				if p, ok := deriveClean(rel); !ok || p == "" || strings.HasSuffix(e.Key, "/") {
					if !strings.HasSuffix(e.Key, "/") || e.Size > 0 {
						x.problem.add(false, "input %s: key %q is no path of a file", in.Name, e.Key)
					}
					continue
				}
				src := ComposeSource{Bucket: in.Bucket, Key: e.Key, ETag: e.ETag}
				if !plan {
					src = ComposeSource{Snapshot: r.ID, Key: e.Key}
				}
				cin, _, err := x.src.held.open(&src)
				if err != nil {
					return nil, fmt.Errorf("input %s: %s: %w", in.Name, e.Key, err)
				}
				files = append(files, &deriveSource{rel: rel, in: cin, info: deriveObjectInfo(rel, e.Size, cin)})
			}
		}
		r.Files = len(files)
		for _, f := range files {
			id, n, err := deriveIdentity(f.in)
			if err != nil {
				return nil, fmt.Errorf("input %s: %s: %w", in.Name, f.rel, err)
			}
			f.id, x.Read = id, x.Read+n
		}
		x.res = append(x.res, r)
		x.files[strings.ToLower(in.Name)] = files
	}
	ok = true
	return x, nil
}

// deriveObjectInfo is what a file copied from an object gets: mode 0644, owner 0, the time its version was made.
func deriveObjectInfo(rel string, size int64, in *composeInput) FileTreeInfo {
	fi := FileTreeInfo{Path: rel, Size: size, Mode: 0o644}
	if in.man != nil {
		if m, err := in.man(); err == nil {
			fi.Mtime = m.CreatedAt.UTC()
		}
	}
	return fi
}

// deriveIdentity is the identity of a file: the SHA-256 its manifest records, or the SHA-256 of its chunk list, inline bytes read.
func deriveIdentity(in *composeInput) (string, int64, error) {
	if in.man != nil {
		if m, err := in.man(); err == nil && len(m.ObjectSHA256) == 64 {
			return "sha256:" + m.ObjectSHA256, 0, nil
		}
	}
	h := sha256.New()
	fmt.Fprintf(h, "size %d\n", in.size)
	read := int64(0)
	if in.size > 0 {
		ext, err := in.rows(0, in.size)
		if err != nil {
			return "", 0, err
		}
		at := int64(0)
		for _, e := range ext {
			if e.start() > at {
				fmt.Fprintf(h, "hole %d %d\n", at, e.start()-at)
			}
			if e.flags == ftInline || e.flags == ftWoven {
				b := make([]byte, e.n)
				rd := in.open(e.start(), e.n)
				_, err := io.ReadFull(rd, b)
				rd.Close()
				if err != nil {
					return "", 0, err
				}
				fmt.Fprintf(h, "bytes %d %x\n", e.n, sha256.Sum256(b))
				read += e.n
			} else {
				fmt.Fprintf(h, "chunk %x %d %d %d\n", e.sum, e.clen, e.off, e.n)
			}
			at = e.end
		}
		if at < in.size {
			fmt.Fprintf(h, "hole %d %d\n", at, in.size-at)
		}
	}
	return "chunks:" + hex.EncodeToString(h.Sum(nil)), read, nil
}

// ---- planning --------------------------------------------------------------------------

type derivePlanned struct {
	deriveUnit
	src  *deriveSource
	old  *deriveUnit // same key at the same place
	from *deriveUnit // same key elsewhere in the series, with the generation that has it
	gen  uint64
}

// derivePlan lists the units of a run in order: step, then path.
func derivePlan(c *DeriveRecipe, x *deriveInputs, ref *DeriveRefusal) []*derivePlanned {
	var out []*derivePlanned
	for i := range c.Steps {
		st := &c.Steps[i]
		for _, f := range x.files[strings.ToLower(st.Input)] {
			if !st.selects(f.rel) {
				continue
			}
			meta := ""
			target := treeJoin(st.To, f.rel)
			if st.Op == "copy" {
				meta = fmt.Sprintf("%o %d %d %d", f.info.Mode, f.info.UID, f.info.GID, f.info.Mtime.UnixNano())
			} else {
				target = treeJoin(st.To, deriveStem(f.rel))
			}
			u := &derivePlanned{deriveUnit: deriveUnit{Step: i, Path: f.rel, ID: f.id, Key: deriveKey(st.Op, st.Strip, meta, f.id), Target: target}, src: f}
			out = append(out, u)
		}
	}
	if len(out) > deriveMaxUnits {
		ref.add(false, "%d units, more than %d", len(out), deriveMaxUnits)
	}
	byTarget := slices.Clone(out)
	slices.SortFunc(byTarget, func(a, b *derivePlanned) int { return strings.Compare(a.Target, b.Target) })
	for i := 1; i < len(byTarget); i++ {
		a, b := byTarget[i-1], byTarget[i]
		if a.Target == b.Target || strings.HasPrefix(b.Target, a.Target+"/") {
			ref.add(true, "%s: step %d %s and step %d %s", b.Target, a.Step, a.Path, b.Step, b.Path)
		}
	}
	for _, u := range out {
		if u.Target == "" {
			ref.add(true, "step %d %s would be the whole output", u.Step, u.Path)
		}
	}
	return out
}

// ---- records ---------------------------------------------------------------------------

func parseDeriveRecord(b []byte) (*DeriveRecord, error) {
	r := &DeriveRecord{}
	if err := json.Unmarshal(b, r); err != nil || r.Format != deriveFormat {
		return nil, errors.New("derive: derive.json is damaged")
	}
	if r.Version != deriveVersion {
		return nil, fmt.Errorf("derive: record version %d is not supported (this build reads %d)", r.Version, deriveVersion)
	}
	return r, nil
}

func deriveReadFile(rd *FileTreeReader, name string, max int64) ([]byte, error) {
	f, err := rd.Open(name)
	if err != nil {
		return nil, err
	}
	if f.Info.Size > max {
		return nil, fmt.Errorf("derive: %s is too large", name)
	}
	b := make([]byte, f.Info.Size)
	if _, err := f.ReadAt(b, 0); err != nil && err != io.EOF {
		return nil, err
	}
	return b, nil
}

// deriveAt reads the record of a series' generation (0: the newest) and, with units, its units.
func (s *Store) deriveAt(series string, gen uint64, units bool) (*DeriveRecord, *CaptureRecord, []deriveUnit, error) {
	rd, err := s.FileTreeOpenReader(series, gen)
	if err != nil {
		return nil, nil, nil, err
	}
	defer rd.Close()
	c, err := captureRecordOf(rd)
	if err != nil {
		return nil, nil, nil, err
	}
	b, err := deriveReadFile(rd, deriveFile, captureMax)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil, deriveErr("series %s is a capture, not a derivation", series)
	} else if err != nil {
		return nil, nil, nil, err
	}
	r, err := parseDeriveRecord(b)
	if err != nil {
		return nil, nil, nil, err
	}
	if r.Series != c.Series || r.Generation != c.Generation {
		return nil, nil, nil, fmt.Errorf("derive: the record in %s is of %s", volKey(series, rd.root.Gen), volKey(r.Series, r.Generation))
	}
	if !units {
		return r, c, nil, nil
	}
	b, err = deriveReadFile(rd, deriveUnitsFile, 1<<40)
	if err != nil {
		return nil, nil, nil, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(b)) != r.UnitsSHA {
		return nil, nil, nil, errors.New("derive: derive-units.jsonl is not the recorded one")
	}
	var out []deriveUnit
	for line := range strings.SplitSeq(strings.TrimSuffix(string(b), "\n"), "\n") {
		if line == "" {
			continue
		}
		var u deriveUnit
		if err := json.Unmarshal([]byte(line), &u); err != nil {
			return nil, nil, nil, errors.New("derive: derive-units.jsonl is damaged")
		}
		out = append(out, u)
	}
	if len(out) != r.Units {
		return nil, nil, nil, errors.New("derive: derive-units.jsonl does not have the recorded units")
	}
	return r, c, out, nil
}

// DeriveAt reads the record of a series' generation (0: the newest).
func (s *Store) DeriveAt(series string, gen uint64) (*DeriveResult, error) {
	r, _, _, err := s.deriveAt(series, gen, false)
	if err != nil {
		return nil, err
	}
	res := &DeriveResult{DeriveRecord: *r}
	if root, err := s.FileTreeRootAt(series, r.Generation); err == nil {
		res.Commitment = hex.EncodeToString(root.commit[:])
	}
	return res, nil
}

// ---- running ---------------------------------------------------------------------------

// deriveRun is the state of one run.
type deriveRun struct {
	s       *Store
	rec     *DeriveRecord
	cap     *CaptureRecord
	series  *FileTree
	out     *FileTree
	x       treeCompose
	in      *deriveInputs
	old     map[string]*deriveUnit // the last record's units by target
	keys    map[string]*derivePlanned
	readers map[uint64]*FileTreeReader // generations of the output that earlier records name
	members map[string]string          // zip members of earlier outputs by key: generation and path
	work    DeriveWork
	since   int64 // bytes made since the last commit
	every   int64
	done    []deriveUnit
	dirs    map[string]bool        // directories without attributes of their own, whose times are to be set
	made    map[string]*deriveUnit // units made by this run, by key
	buf     []byte
}

// Derive runs a derivation.
func (s *Store) Derive(ctx context.Context, req *DeriveRequest) (*DeriveResult, error) {
	start := time.Now()
	if req.Version != deriveVersion || !validSnapshotUUID(req.Operation) {
		return nil, deriveErr("a request has version %d and an operation UUID", deriveVersion)
	}
	if req.Keep < 0 || req.Checkpoint < 0 {
		return nil, deriveErr("keep and checkpoint_bytes are not negative")
	}
	if req.Name != "" && !validBuildJob(req.Name) {
		return nil, deriveErr("name %q: letters, digits, '.', '_' or '-'", req.Name)
	}
	var last *DeriveRecord
	var lastUnits []deriveUnit
	if req.New {
		if req.Recipe == nil {
			return nil, deriveErr("a new derivation needs a recipe")
		}
		if req.Series == "" {
			req.Series = newUUIDv7()
		}
		if !validSnapshotUUID(req.Series) {
			return nil, deriveErr("series %q", req.Series)
		}
	} else {
		var err error
		if last, _, lastUnits, err = s.deriveAt(req.Series, 0, true); err != nil {
			return nil, err
		}
		if last.Operation == req.Operation {
			res, err := s.DeriveAt(req.Series, last.Generation)
			if err == nil {
				res.Present = true
			}
			return res, err
		}
	}
	recipe := req.Recipe
	if recipe == nil {
		recipe = &last.Recipe
	}
	recipe = &DeriveRecipe{Version: recipe.Version, Inputs: slices.Clone(recipe.Inputs), Steps: slices.Clone(recipe.Steps)}
	if err := recipe.check(); err != nil {
		return nil, err
	}
	defer s.beginOp()()
	rn := &deriveRun{s: s, old: map[string]*deriveUnit{}, readers: map[uint64]*FileTreeReader{}, members: map[string]string{}, every: cmp.Or(req.Checkpoint, deriveCheckpoint), dirs: map[string]bool{}, made: map[string]*deriveUnit{}}
	defer rn.close()
	var err error
	if !req.Plan { // the series' only writer, so no other run of it meanwhile
		if req.New {
			rn.series, err = s.fileTreeNewOnly(req.Series)
		} else {
			rn.series, err = s.FileTreeOpen(req.Series, last.Generation)
		}
		if err != nil {
			return nil, err
		}
		if !req.New {
			if l, _, units, err := s.deriveAt(req.Series, 0, true); err != nil || l.Generation != last.Generation {
				return nil, cmp.Or(err, fmt.Errorf("%w: derivation %s moved on meanwhile", errVolumeConflict, req.Series))
			} else {
				lastUnits = units
			}
		}
	}
	if rn.in, err = s.deriveResolve(recipe, last, req.Plan); err != nil {
		return nil, err
	}
	rid := recipe.id()
	h := sha256.New()
	fmt.Fprintf(h, "%s %s", deriveFormat, rid)
	for _, r := range rn.in.res {
		fmt.Fprintf(h, " %s:%s@%d=%s", strings.ToLower(r.Name), r.Kind, r.Generation, cmp.Or(r.Content, r.Commitment))
	}
	inputsID := hex.EncodeToString(h.Sum(nil))
	if last != nil && last.Complete && last.InputsID == inputsID && last.RecipeID == rid {
		rn.in.undo()
		res, err := s.DeriveAt(req.Series, last.Generation)
		if err == nil {
			res.Present, res.Planned = true, req.Plan
		}
		return res, err
	}
	rn.rec = &DeriveRecord{Format: deriveFormat, Version: deriveVersion, Series: req.Series, Name: cmp.Or(req.Name, func() string {
		if last != nil {
			return last.Name
		}
		return ""
	}()), Operation: req.Operation, Recipe: *recipe, RecipeID: rid, Operators: maps.Clone(deriveOps), Inputs: rn.in.res, InputsID: inputsID}
	refusal := rn.in.problem
	plan := derivePlan(recipe, rn.in, &refusal)
	if refusal.any() {
		rn.in.undo()
		return nil, &refusal
	}
	for i := range lastUnits {
		u := &lastUnits[i]
		rn.old[u.Target] = u
	}
	if err := rn.reusable(last, lastUnits); err != nil {
		rn.in.undo()
		return nil, err
	}
	rn.work.Units = len(plan)
	for _, u := range plan {
		if o := rn.old[u.Target]; o != nil && o.Key == u.Key {
			u.old = o
		} else if p := rn.keys[u.Key]; p != nil {
			u.from, u.gen = p.old, p.gen
		}
	}
	if req.Plan {
		rn.in.undo()
		seen := map[string]bool{}
		for _, u := range plan {
			switch {
			case u.old != nil:
				rn.work.Kept++
			case u.from != nil || seen[u.Key]:
				rn.work.Moved++
			default:
				rn.work.Made++
			}
			seen[u.Key] = true
		}
		rn.rec.Work, rn.rec.Units = rn.work, len(plan)
		rn.rec.Created = time.Now().UTC()
		return &DeriveResult{DeriveRecord: *rn.rec, Planned: true}, nil
	}
	res, err := rn.run(ctx, req, last, plan)
	if err != nil {
		rn.in.undo()
		return nil, err
	}
	res.Work.Micros = time.Since(start).Microseconds()
	return res, nil
}

func (rn *deriveRun) close() {
	if rn.in != nil {
		rn.in.close()
	}
	for _, r := range rn.readers {
		r.Close()
	}
	if rn.out != nil {
		rn.out.Close()
	}
	if rn.series != nil {
		rn.series.Close()
	}
}

// reusable opens the output generations that the series' records name, newest first, and indexes their units by key.
func (rn *deriveRun) reusable(last *DeriveRecord, lastUnits []deriveUnit) error {
	rn.keys = map[string]*derivePlanned{}
	if last == nil {
		return nil
	}
	gens, err := rn.s.FileTreeGenerations(last.Series)
	if err != nil {
		return err
	}
	seen := 0
	for _, g := range slices.Backward(gens) {
		var r *DeriveRecord
		var units []deriveUnit
		if g == last.Generation {
			r, units = last, lastUnits
		} else if r, _, units, err = rn.s.deriveAt(last.Series, g, true); err != nil {
			continue // a generation from before, or one damaged: nothing is taken from it
		}
		if r.Output.Tree != last.Output.Tree || seen >= 8 {
			continue
		}
		rd, err := rn.s.FileTreeOpenReader(r.Output.Tree, r.Output.Generation)
		if err != nil || hex.EncodeToString(rd.root.commit[:]) != r.Output.Commitment {
			if rd != nil {
				rd.Close()
			}
			continue
		}
		seen++
		rn.readers[r.Output.Generation] = rd
		for i := range units {
			u := &units[i]
			if rn.keys[u.Key] == nil {
				rn.keys[u.Key] = &derivePlanned{old: u, gen: r.Output.Generation}
			}
			for _, m := range u.Members {
				if _, ok := rn.members[m.Key]; !ok {
					rn.members[m.Key] = fmt.Sprintf("%d\x00%s", r.Output.Generation, treeJoin(u.Target, m.Path))
				}
			}
		}
	}
	return nil
}

func (rn *deriveRun) run(ctx context.Context, req *DeriveRequest, last *DeriveRecord, plan []*derivePlanned) (*DeriveResult, error) {
	s := rn.s
	var err error
	trusted := false
	if last != nil {
		if rn.out, err = s.FileTreeOpen(last.Output.Tree, 0); err != nil {
			return nil, err
		}
		head := rn.out.Head()
		trusted = head.Gen == last.Output.Generation && hex.EncodeToString(head.commit[:]) == last.Output.Commitment
	} else {
		if rn.out, err = s.fileTreeNew(); err != nil {
			return nil, err
		}
	}
	rn.x = rn.out.composer()
	if !trusted {
		// The head is not what the last record made (written since, or made by a run that stopped before its record): from scratch,
		// still taking what earlier generations have.
		for _, u := range plan {
			if u.old != nil {
				u.from, u.gen, u.old = u.old, last.Output.Generation, nil
				if rn.readers[u.gen] == nil {
					u.from = nil
				}
			}
		}
		if last != nil {
			ents, err := rn.out.ReadDir("")
			if err != nil {
				return nil, err
			}
			for _, e := range ents {
				if err := rn.out.RemoveAll(e.Path); err != nil {
					return nil, err
				}
			}
		}
		rn.old = map[string]*deriveUnit{}
	}
	keep := map[string]bool{}
	for _, u := range plan {
		if u.old != nil {
			keep[u.Target] = true
		}
	}
	for target, o := range rn.old { // what goes, or is made again
		if keep[target] {
			continue
		}
		if _, err := rn.out.Stat(target); err == nil {
			if err := rn.out.RemoveAll(target); err != nil {
				return nil, err
			}
		}
		rn.work.Removed++
		rn.up(target)
		_ = o
	}
	if err := rn.prune(plan); err != nil {
		return nil, err
	}
	for _, u := range plan {
		if u.old != nil {
			rn.work.Kept++
			u.Files, u.Bytes, u.Members = u.old.Files, u.old.Bytes, u.old.Members
			rn.done = append(rn.done, u.deriveUnit)
		}
	}
	for _, u := range plan {
		if u.old != nil {
			continue
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := rn.unit(u); err != nil {
			return nil, err
		}
		rn.done = append(rn.done, u.deriveUnit)
		if rn.made[u.Key] == nil {
			rn.made[u.Key] = &rn.done[len(rn.done)-1]
		}
		if rn.since >= rn.every {
			if err := rn.publish(false); err != nil {
				return nil, err
			}
			rn.work.Checkpoints++
			rn.since = 0
		}
	}
	if err := rn.publish(true); err != nil {
		return nil, err
	}
	res := &DeriveResult{DeriveRecord: *rn.rec, Commitment: rn.rec.Output.Commitment}
	if root := rn.series.Head(); root != nil {
		res.Commitment = hex.EncodeToString(root.commit[:])
	}
	rn.series.Close()
	rn.series = nil
	if req.Keep > 0 {
		for _, r := range rn.readers {
			r.Close()
		}
		rn.readers = map[uint64]*FileTreeReader{}
		pr, err := s.CapturePrune(req.Series, req.Keep)
		if err != nil {
			return res, fmt.Errorf("derived, but not pruned: %w", err)
		}
		res.Pruned = &pr
	}
	return res, nil
}

// prune removes directories that held only what went: none of the units' targets is in them any more.
func (rn *deriveRun) prune(plan []*derivePlanned) error {
	need := map[string]bool{"": true}
	for _, u := range plan {
		for d := path.Dir(u.Target); d != "."; d = path.Dir(d) {
			need[d] = true
		}
	}
	for _, d := range slices.Sorted(maps.Keys(rn.dirs)) {
		for ; d != "" && d != "."; d = path.Dir(d) {
			if need[d] {
				break
			}
			ents, err := rn.out.ReadDir(d)
			if err != nil {
				break
			}
			if len(ents) == 0 {
				if err := rn.out.Remove(d); err != nil {
					return err
				}
			}
		}
	}
	for d := range rn.dirs {
		if !need[d] {
			delete(rn.dirs, d)
		}
	}
	return nil
}

// up notes the directories above a target whose times change.
func (rn *deriveRun) up(target string) {
	for d := path.Dir(target); ; d = path.Dir(d) {
		if d == "." {
			rn.dirs[""] = true
			return
		}
		rn.dirs[d] = true
	}
}

var deriveDirAttr = func() FileTreeAttr {
	mode, zero, t := uint32(0o755), uint32(0), time.Unix(0, 0).UTC()
	return FileTreeAttr{Mode: &mode, UID: &zero, GID: &zero, Mtime: &t}
}()

// parents makes the directories above a target that are not there, without attributes of their own.
func (rn *deriveRun) parents(target string) error {
	rn.up(target)
	if d := path.Dir(target); d != "." {
		return rn.out.MkdirAll(d, 0o755)
	}
	return nil
}

// unit makes one unit's target.
func (rn *deriveRun) unit(u *derivePlanned) error {
	if err := rn.parents(u.Target); err != nil {
		return err
	}
	if u.from != nil {
		rd := rn.readers[u.gen]
		i, err := rd.Stat(u.from.Target)
		if err == nil {
			before := rn.x.named
			if i.IsDir() {
				if err = rn.out.Mkdir(u.Target, 0o755); err == nil {
					err = rn.x.tree(u.Target, rd, u.from.Target, FileTreeAttr{})
				}
			} else {
				var f *FileTreeFileReader
				if f, err = rd.openInfo(i); err == nil {
					err = rn.x.file(u.Target, f.composeInput(), nil, nil, i.attr())
					if err == nil {
						err = rn.x.xattrs(u.Target, rd, i.Ino)
					}
				}
			}
			if err != nil {
				return fmt.Errorf("%s from generation %d: %w", u.Target, u.gen, err)
			}
			rn.work.Moved++
			rn.work.Named += rn.x.named - before
			u.Files, u.Bytes, u.Members = u.from.Files, u.from.Bytes, u.from.Members
			return nil
		}
	}
	if first := rn.made[u.Key]; first != nil { // made by this run already: cloned
		if err := rn.clone(first.Target, u.Target); err != nil {
			return fmt.Errorf("%s as %s: %w", u.Target, first.Target, err)
		}
		rn.work.Moved++
		u.Files, u.Bytes, u.Members = first.Files, first.Bytes, first.Members
		return nil
	}
	rn.work.Made++
	st := &rn.rec.Recipe.Steps[u.Step]
	before, copied := rn.x.named, rn.x.copied
	var err error
	if st.Op == "copy" {
		err = rn.x.file(u.Target, u.src.in, nil, nil, u.src.info.attr())
		if err == nil {
			if ti := u.src.in; ti.xs != nil {
				var xs []FileTreeXattr
				if xs, err = ti.xs(); err == nil && len(xs) > 0 {
					err = rn.out.takeXattrs(u.Target, xs)
				}
			}
		}
		u.Files, u.Bytes = 1, u.src.info.Size
	} else {
		w := &deriveWriter{rn: rn, u: u, strip: st.Strip}
		err = deriveDecode(u.src.in, u.Path, w)
		if err == nil {
			err = w.finish()
		}
		u.Files, u.Bytes, u.Members = w.files, w.bytes, w.members
	}
	if err != nil {
		var ref *DeriveRefusal
		if errors.As(err, &ref) {
			return err
		}
		return fmt.Errorf("step %d %s: %w", u.Step, u.Path, err)
	}
	rn.work.Named += rn.x.named - before
	rn.work.Written += rn.x.copied - copied
	rn.since += u.Bytes // bytes made since the last commit, named or stored
	return nil
}

// clone makes to what from is in the output: files share their extents, directories and links are made again.
func (rn *deriveRun) clone(from, to string) error {
	t := rn.out
	var all []FileTreeInfo
	if err := t.Walk(from, func(i FileTreeInfo) error { all = append(all, i); return nil }); err != nil {
		return err
	}
	first := map[uint64]string{}
	for k := range all {
		i := &all[k]
		at := treeJoin(to, i.Path)
		var err error
		switch {
		case i.IsDir():
			if i.Path != "" || from != to {
				err = t.Mkdir(at, 0o700)
			}
		case i.Type == fs.ModeSymlink:
			err = t.Symlink(i.Target, at)
		case i.special():
			err = t.Mknod(at, i.Type, i.Mode, i.Device)
		default:
			if name, ok := first[i.Ino]; ok {
				err = t.Link(name, at)
				break
			} else if i.Nlink > 1 {
				first[i.Ino] = at
			}
			err = t.Clone(treeJoin(from, i.Path), at)
		}
		if err == nil && !i.IsDir() {
			a := i.attr()
			if i.Type == fs.ModeSymlink {
				a.Mode = nil
			}
			err = t.SetAttr(at, a)
		}
		if err == nil {
			var xs []FileTreeXattr
			if err = t.read(func() error { var e error; xs, e = t.meant(i.Ino).xattrs(i.Ino); return e }); err == nil && len(xs) > 0 {
				err = t.takeXattrs(at, xs)
			}
		}
		if err != nil {
			return err
		}
	}
	for k := range slices.Backward(all) {
		if i := &all[k]; i.IsDir() {
			if err := t.SetAttr(treeJoin(to, i.Path), i.attr()); err != nil {
				return err
			}
		}
	}
	return nil
}

// publish commits the output and then the record: a partial one unless complete.
func (rn *deriveRun) publish(complete bool) error {
	for _, d := range slices.Backward(slices.Sorted(maps.Keys(rn.dirs))) { // directories made for units, deepest first
		if _, err := rn.out.Stat(d); err == nil {
			if err := rn.out.SetAttr(d, deriveDirAttr); err != nil {
				return err
			}
		}
	}
	root, err := rn.out.Commit()
	if err != nil {
		return err
	}
	units := slices.Clone(rn.done)
	slices.SortFunc(units, func(a, b deriveUnit) int { return cmp.Or(cmp.Compare(a.Step, b.Step), strings.Compare(a.Path, b.Path)) })
	var b []byte
	for i := range units {
		line, err := json.Marshal(&units[i])
		if err != nil {
			return err
		}
		b = append(append(b, line...), '\n')
	}
	head := rn.series.Head()
	gen := uint64(1)
	if head != nil && head.Gen > 0 {
		gen = head.Gen + 1
	}
	r := rn.rec
	r.Generation, r.Created, r.Complete, r.Units, r.UnitsSHA = gen, time.Now().UTC(), complete, len(units), fmt.Sprintf("%x", sha256.Sum256(b))
	r.Output = DeriveOutputRef{Tree: root.Tree, Generation: root.Gen, Commitment: hex.EncodeToString(root.commit[:]), Files: root.Counts.Files, Dirs: root.Counts.Dirs, Bytes: root.Counts.Bytes}
	r.Work = rn.work
	r.Work.Read = rn.in.Read + rn.work.Read
	c := &CaptureRecord{Format: captureFormat, Version: captureVersion, Name: cmp.Or(r.Name, "derivation"), Series: r.Series, Generation: gen, Operation: r.Operation,
		Created: r.Created, Declared: "derived (zeros3 derive): the output is made of the inputs, as derive.json says"}
	for _, in := range r.Inputs {
		m := CaptureMember{Name: in.Name, Kind: in.Kind, ID: in.ID, Generation: in.Generation, Commitment: in.Commitment, Files: int64(in.Files)}
		if in.Kind == "snapshot" {
			ri := r.Recipe.input(in.Name)
			m.Bucket, m.Prefix, m.Made = ri.Bucket, ri.Prefix, true
		}
		c.Members = append(c.Members, m)
	}
	c.Members = append(c.Members, CaptureMember{Name: deriveOutput, Kind: "tree", ID: root.Tree, Generation: root.Gen, Commitment: r.Output.Commitment, Made: true, Files: root.Counts.Files, Bytes: root.Counts.Bytes})
	if err := c.write(rn.series); err != nil {
		return err
	}
	rb, err := json.MarshalIndent(r, "", " ")
	if err != nil {
		return err
	}
	if len(rb) >= captureMax {
		return deriveErr("the record is too large")
	}
	for _, f := range []struct {
		name string
		b    []byte
	}{{deriveFile, append(rb, '\n')}, {deriveUnitsFile, b}} {
		h, err := rn.series.OpenFile(f.name, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o644)
		if err != nil {
			return err
		}
		_, err = h.WriteAt(f.b, 0)
		if err = errors.Join(err, h.Close()); err != nil {
			return err
		}
	}
	fireTestHook(hookDeriveRecord)
	if _, err := rn.series.Commit(); err != nil {
		return err
	}
	rn.in.made = nil // named by a record now
	return nil
}

const hookDeriveRecord = "derive-output-committed"

// ---- decoding archives -----------------------------------------------------------------

// deriveSink is what a decoded archive goes to: the output (deriveWriter) or a check (deriveExpect).
type deriveSink interface {
	dir(name string, h deriveHeader) error
	file(name string, h deriveHeader, data io.Reader, in *composeInput, off int64, zipKey func() (string, error)) error
	link(name, target string, h deriveHeader) error
	symlink(name, target string, h deriveHeader) error
	special(name string, h deriveHeader) error
}

// deriveHeader is what an entry says of itself.
type deriveHeader struct {
	mode     uint32
	uid, gid uint32
	mtime    time.Time
	typ      fs.FileMode
	dev      uint64
	size     int64
	xattrs   []FileTreeXattr
}

func (h *deriveHeader) attr() FileTreeAttr {
	m, u, g, t := h.mode, h.uid, h.gid, h.mtime.UTC()
	return FileTreeAttr{Mode: &m, UID: &u, GID: &g, Mtime: &t}
}

// deriveRA reads an input at offsets, a block at a time.
type deriveRA struct {
	in    *composeInput
	block []byte
	at    int64
	read  int64
}

const deriveBlock = 256 << 10

func (r *deriveRA) ReadAt(p []byte, off int64) (int, error) {
	n := 0
	for n < len(p) {
		o := off + int64(n)
		if o >= r.in.size {
			return n, io.EOF
		}
		if r.block == nil || o < r.at || o >= r.at+int64(len(r.block)) {
			at := o - o%deriveBlock
			want := min(int64(deriveBlock), r.in.size-at)
			b := r.block
			if cap(b) < int(want) {
				b = make([]byte, deriveBlock)
			}
			b = b[:want]
			rd := r.in.open(at, want)
			_, err := io.ReadFull(rd, b)
			rd.Close()
			if err != nil {
				return n, err
			}
			r.block, r.at, r.read = b, at, r.read+want
		}
		n += copy(p[n:], r.block[o-r.at:])
	}
	return n, nil
}

// deriveSafe is an entry's path below the unit's directory, with strip components dropped; "" with ok: dropped.
func deriveSafe(name string, strip int) (string, bool) {
	name = strings.TrimSuffix(strings.TrimPrefix(name, "./"), "/")
	for strings.HasPrefix(name, "./") {
		name = name[2:]
	}
	if name == "" || name == "." {
		return "", strip == 0
	}
	parts := strings.Split(name, "/")
	if strings.HasPrefix(name, "/") || slices.ContainsFunc(parts, func(c string) bool { return c == ".." || c == "" || !ftNameOK(c) }) {
		return "", false
	}
	if len(parts) <= strip {
		return "", true
	}
	return strings.Join(parts[strip:], "/"), true
}

var errDeriveDropped = errors.New("dropped by strip")

// deriveDecode reads an archive and gives its entries to the sink, in the archive's order.
func deriveDecode(in *composeInput, rel string, sink deriveSink) error {
	ra := &deriveRA{in: in}
	var magic [512]byte
	n, err := ra.ReadAt(magic[:], 0)
	if err != nil && err != io.EOF {
		return err
	}
	head := magic[:n]
	switch {
	case len(head) >= 4 && (string(head[:4]) == "PK\x03\x04" || string(head[:4]) == "PK\x05\x06"):
		return deriveZip(ra, sink)
	case deriveIsTar(head):
		return deriveTar(io.NewSectionReader(ra, 0, in.size), in, true, sink)
	case len(head) >= 2 && head[0] == 0x1f && head[1] == 0x8b:
		z, err := gzip.NewReader(bufio.NewReaderSize(io.NewSectionReader(ra, 0, in.size), 1<<20))
		if err != nil {
			return fmt.Errorf("gzip: %w", err)
		}
		z.Multistream(true)
		return deriveStream(z, in, rel, deriveHeader{mode: 0o644, mtime: z.ModTime}, sink)
	case len(head) >= 3 && string(head[:3]) == "BZh":
		return deriveStream(bzip2.NewReader(bufio.NewReaderSize(io.NewSectionReader(ra, 0, in.size), 1<<20)), in, rel, deriveHeader{mode: 0o644}, sink)
	}
	return &DeriveRefusal{Problems: []string{fmt.Sprintf("%s: not a tar, gzip, bzip2 or zip archive", rel)}}
}

func deriveIsTar(b []byte) bool {
	return len(b) >= 263 && string(b[257:262]) == "ustar"
}

// deriveStream is the content of a compressed file: a tar, or one file named by the archive's path without its suffix.
func deriveStream(r io.Reader, in *composeInput, rel string, h deriveHeader, sink deriveSink) error {
	br := bufio.NewReaderSize(r, 1<<20)
	peek, err := br.Peek(512)
	if err != nil && err != io.EOF && !errors.Is(err, bufio.ErrBufferFull) {
		return err
	}
	if deriveIsTar(peek) {
		return deriveTar(br, nil, false, sink)
	}
	name := path.Base(deriveStem(rel))
	if name == path.Base(rel) {
		name += ".out"
	}
	h.typ = 0
	return sink.file(name, h, br, nil, 0, nil)
}

// deriveTar gives the entries of a tar to the sink. With seek (an uncompressed tar of in), a file's data is named by its place.
func deriveTar(r io.Reader, in *composeInput, seek bool, sink deriveSink) error {
	tr := tar.NewReader(r)
	sr, _ := r.(*io.SectionReader)
	for n := 0; ; n++ {
		hd, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("tar: %w", err)
		}
		if n >= deriveMaxMembers {
			return fmt.Errorf("tar: more than %d entries", deriveMaxMembers)
		}
		h := deriveHeader{mode: uint32(hd.Mode) & 0o7777, uid: uint32(hd.Uid), gid: uint32(hd.Gid), mtime: hd.ModTime, size: hd.Size}
		for k, v := range hd.PAXRecords {
			if x, ok := strings.CutPrefix(k, "SCHILY.xattr."); ok {
				h.xattrs = append(h.xattrs, FileTreeXattr{Name: x, Value: []byte(v)})
			}
		}
		slices.SortFunc(h.xattrs, func(a, b FileTreeXattr) int { return strings.Compare(a.Name, b.Name) })
		switch hd.Typeflag {
		case tar.TypeDir:
			err = sink.dir(hd.Name, h)
		case tar.TypeReg, tar.TypeChar, tar.TypeBlock, tar.TypeFifo:
			if hd.Typeflag != tar.TypeReg {
				h.typ = map[byte]fs.FileMode{tar.TypeChar: fs.ModeDevice | fs.ModeCharDevice, tar.TypeBlock: fs.ModeDevice, tar.TypeFifo: fs.ModeNamedPipe}[hd.Typeflag]
				h.dev = uint64(hd.Devmajor)<<32 | uint64(hd.Devminor)
				err = sink.special(hd.Name, h)
				break
			}
			sparse := false
			for k := range hd.PAXRecords {
				sparse = sparse || strings.HasPrefix(k, "GNU.sparse.")
			}
			if seek && sr != nil && !sparse {
				off, _ := sr.Seek(0, io.SeekCurrent)
				err = sink.file(hd.Name, h, tr, in, off, nil)
			} else {
				err = sink.file(hd.Name, h, tr, nil, 0, nil)
			}
		case tar.TypeSymlink:
			err = sink.symlink(hd.Name, hd.Linkname, h)
		case tar.TypeLink:
			err = sink.link(hd.Name, hd.Linkname, h)
		case tar.TypeGNUSparse:
			err = sink.file(hd.Name, h, tr, nil, 0, nil)
		case tar.TypeXGlobalHeader: // records for the entries after it, which the reader has taken in; no entry itself (as tar x)
		default:
			err = &DeriveRefusal{Problems: []string{fmt.Sprintf("tar entry %q of type %q", hd.Name, hd.Typeflag)}}
		}
		if err != nil && !errors.Is(err, errDeriveDropped) {
			return err
		}
	}
}

// deriveZip gives the entries of a zip to the sink. A stored member's data is named by its place; of a deflated one the key of
// its compressed bytes can be asked for.
func deriveZip(ra *deriveRA, sink deriveSink) error {
	z, err := zip.NewReader(ra, ra.in.size)
	if err != nil {
		return fmt.Errorf("zip: %w", err)
	}
	if len(z.File) > deriveMaxMembers {
		return fmt.Errorf("zip: more than %d members", deriveMaxMembers)
	}
	for _, f := range z.File {
		mode := f.Mode()
		h := deriveHeader{mode: uint32(mode.Perm()), mtime: f.Modified, size: int64(f.UncompressedSize64)}
		if mode&fs.ModeSetuid != 0 {
			h.mode |= 0o4000
		}
		if mode&fs.ModeSetgid != 0 {
			h.mode |= 0o2000
		}
		if mode&fs.ModeSticky != 0 {
			h.mode |= 0o1000
		}
		switch {
		case strings.HasSuffix(f.Name, "/") || mode.IsDir():
			err = sink.dir(f.Name, h)
		case mode&fs.ModeSymlink != 0:
			var r io.ReadCloser
			if r, err = f.Open(); err == nil {
				var b []byte
				b, err = io.ReadAll(io.LimitReader(r, 4096))
				r.Close()
				if err == nil {
					err = sink.symlink(f.Name, string(b), h)
				}
			}
		case mode&^fs.ModePerm&^(fs.ModeSetuid|fs.ModeSetgid|fs.ModeSticky) != 0:
			err = &DeriveRefusal{Problems: []string{fmt.Sprintf("zip member %q of mode %v", f.Name, mode)}}
		default:
			off, derr := f.DataOffset()
			if derr != nil {
				return fmt.Errorf("zip: %s: %w", f.Name, derr)
			}
			if f.Method == zip.Store {
				if f.CompressedSize64 != f.UncompressedSize64 {
					return fmt.Errorf("zip: %s: stored with two sizes", f.Name)
				}
				r, oerr := f.Open() // read through, so the CRC is checked
				if oerr != nil {
					return fmt.Errorf("zip: %s: %w", f.Name, oerr)
				}
				err = sink.file(f.Name, h, r, ra.in, off, nil)
				r.Close()
				break
			}
			key := func() (string, error) {
				r, err := f.OpenRaw()
				if err != nil {
					return "", err
				}
				x := sha256.New()
				fmt.Fprintf(x, "%s zip member %d %d %d %08x ", deriveFormat, f.Method, f.CompressedSize64, f.UncompressedSize64, f.CRC32)
				if _, err := io.Copy(x, r); err != nil {
					return "", err
				}
				return hex.EncodeToString(x.Sum(nil)), nil
			}
			r, oerr := f.Open()
			if oerr != nil {
				return &DeriveRefusal{Problems: []string{fmt.Sprintf("zip member %q: %v", f.Name, oerr)}}
			}
			err = sink.file(f.Name, h, r, nil, 0, key)
			r.Close()
		}
		if err != nil && !errors.Is(err, errDeriveDropped) {
			return err
		}
	}
	return nil
}

// ---- into the output ---------------------------------------------------------------------

// deriveWriter puts the entries of one archive below a unit's target.
type deriveWriter struct {
	rn      *deriveRun
	u       *derivePlanned
	strip   int
	files   int64
	bytes   int64
	members []deriveMember
	dirs    map[string]FileTreeAttr // with attributes of their own
	made    map[string]bool         // directories made, for their times at the end
}

func (w *deriveWriter) path(name string) (rel, full string, err error) {
	rel, ok := deriveSafe(name, w.strip)
	if !ok {
		return "", "", &DeriveRefusal{Problems: []string{fmt.Sprintf("%s: entry %q has an unsafe name", w.u.Path, name)}}
	}
	if rel == "" && !(w.strip == 0 && name != "" && strings.Trim(name, "./") == "") {
		return "", "", errDeriveDropped
	}
	return rel, treeJoin(w.u.Target, rel), nil
}

// place makes the directories above full and removes what an earlier entry of the same name made.
func (w *deriveWriter) place(rel, full string, dir bool) error {
	if w.made == nil {
		w.made, w.dirs = map[string]bool{"": true}, map[string]FileTreeAttr{}
		if err := w.rn.out.MkdirAll(w.u.Target, 0o755); err != nil {
			return err
		}
	}
	for d := path.Dir(rel); d != "."; d = path.Dir(d) {
		w.made[d] = true
	}
	if rel != "" {
		if d := path.Dir(full); d != "." {
			if err := w.rn.out.MkdirAll(d, 0o755); err != nil {
				return err
			}
		}
	}
	if i, err := w.rn.out.Stat(full); err == nil && !(dir && i.IsDir()) {
		if err := w.rn.out.RemoveAll(full); err != nil {
			return err
		}
	}
	return nil
}

func (w *deriveWriter) dir(name string, h deriveHeader) error {
	rel, full, err := w.path(name)
	if err != nil {
		return err
	}
	if err := w.place(rel, full, true); err != nil {
		return err
	}
	if _, err := w.rn.out.Stat(full); err != nil {
		if err := w.rn.out.Mkdir(full, 0o755); err != nil {
			return err
		}
	}
	w.made[rel], w.dirs[rel] = true, h.attr()
	w.rn.work.Members++
	return w.xattrs(full, h)
}

func (w *deriveWriter) xattrs(full string, h deriveHeader) error {
	if len(h.xattrs) == 0 {
		return nil
	}
	return w.rn.out.takeXattrs(full, h.xattrs)
}

func (w *deriveWriter) file(name string, h deriveHeader, data io.Reader, in *composeInput, off int64, zipKey func() (string, error)) error {
	rel, full, err := w.path(name)
	if err != nil {
		return err
	}
	if rel == "" {
		return &DeriveRefusal{Problems: []string{fmt.Sprintf("%s: entry %q is a file in place of the directory", w.u.Path, name)}}
	}
	if err := w.place(rel, full, false); err != nil {
		return err
	}
	rn := w.rn
	rn.work.Members++
	w.files++
	w.bytes += h.size
	if zipKey != nil {
		key, err := zipKey()
		if err != nil {
			return fmt.Errorf("zip member %s: %w", name, err)
		}
		rn.work.Read += h.size / 8 // the compressed bytes were read; as a rough share, counted below exactly
		w.members = append(w.members, deriveMember{Key: key, Path: rel})
		if at, ok := rn.members[key]; ok {
			g, p, _ := strings.Cut(at, "\x00")
			var gen uint64
			fmt.Sscan(g, &gen)
			if rd := rn.readers[gen]; rd != nil {
				if i, err := rd.Stat(p); err == nil && i.Type == 0 && i.Size == h.size {
					f, err := rd.openInfo(i)
					if err == nil {
						before := rn.x.named
						if err = rn.x.file(full, f.composeInput(), nil, nil, h.attr()); err == nil {
							rn.work.MembersReused++
							rn.work.Named += rn.x.named - before
							return w.xattrs(full, h)
						}
					}
					return fmt.Errorf("zip member %s from generation %d: %w", name, gen, err)
				}
			}
		}
	}
	if in != nil {
		before := rn.x.named
		x := rn.x
		f, err := rn.out.OpenFile(full, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			return err
		}
		err = x.place(f, 0, in, off, h.size, nil)
		if err == nil {
			err = f.finish("", h.attr())
		}
		if err = errors.Join(err, f.Close()); err != nil {
			return fmt.Errorf("%s: %w", full, err)
		}
		// a stored zip member is read through too, for its CRC
		if _, err := io.Copy(io.Discard, data); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		rn.work.Named += rn.x.named - before
		return w.xattrs(full, h)
	}
	f, err := rn.out.OpenFile(full, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if rn.buf == nil {
		rn.buf = make([]byte, 1<<20)
	}
	buf := rn.buf[:min(int64(len(rn.buf)), max(h.size, 4096))] // one buffer for the run: members are mostly small
	at := int64(0)
	for {
		k, rerr := io.ReadFull(data, buf)
		if k > 0 {
			if _, err := f.WriteAt(buf[:k], at); err != nil {
				f.Close()
				return err
			}
			at += int64(k)
		}
		if rerr == io.EOF || rerr == io.ErrUnexpectedEOF {
			break
		}
		if rerr != nil {
			f.Close()
			return fmt.Errorf("%s: %w", name, rerr)
		}
	}
	rn.work.Decoded += at
	rn.work.Written += at
	w.bytes += at - h.size
	err = f.finish("", h.attr())
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	return w.xattrs(full, h)
}

func (w *deriveWriter) symlink(name, target string, h deriveHeader) error {
	rel, full, err := w.path(name)
	if err != nil {
		return err
	}
	if rel == "" {
		return &DeriveRefusal{Problems: []string{fmt.Sprintf("%s: entry %q is a link in place of the directory", w.u.Path, name)}}
	}
	if err := w.place(rel, full, false); err != nil {
		return err
	}
	if err := w.rn.out.Symlink(target, full); err != nil {
		return err
	}
	w.rn.work.Members++
	w.files++
	a := h.attr()
	a.Mode = nil
	if err := w.rn.out.SetAttr(full, a); err != nil {
		return err
	}
	return w.xattrs(full, h)
}

func (w *deriveWriter) link(name, target string, h deriveHeader) error {
	rel, full, err := w.path(name)
	if err != nil {
		return err
	}
	trel, tfull, err := w.path(target)
	if err != nil || rel == "" || trel == "" {
		return &DeriveRefusal{Problems: []string{fmt.Sprintf("%s: hard link %q to %q", w.u.Path, name, target)}}
	}
	if err := w.place(rel, full, false); err != nil {
		return err
	}
	if err := w.rn.out.Link(tfull, full); err != nil {
		return &DeriveRefusal{Problems: []string{fmt.Sprintf("%s: hard link %q to %q: %v", w.u.Path, name, target, err)}}
	}
	w.rn.work.Members++
	w.files++
	return nil
}

func (w *deriveWriter) special(name string, h deriveHeader) error {
	rel, full, err := w.path(name)
	if err != nil {
		return err
	}
	if rel == "" {
		return &DeriveRefusal{Problems: []string{fmt.Sprintf("%s: entry %q in place of the directory", w.u.Path, name)}}
	}
	if err := w.place(rel, full, false); err != nil {
		return err
	}
	if err := w.rn.out.Mknod(full, h.typ, h.mode, h.dev); err != nil {
		return err
	}
	w.rn.work.Members++
	w.files++
	if err := w.rn.out.SetAttr(full, h.attr()); err != nil {
		return err
	}
	return w.xattrs(full, h)
}

// finish gives directories their attributes, deepest first: an entry's own, or those of one that no entry named.
func (w *deriveWriter) finish() error {
	if w.made == nil { // an empty archive: an empty directory
		if err := w.place("", w.u.Target, true); err != nil {
			return err
		}
	}
	for _, d := range slices.Backward(slices.Sorted(maps.Keys(w.made))) {
		a, ok := w.dirs[d]
		if !ok {
			a = deriveDirAttr
		}
		if err := w.rn.out.SetAttr(treeJoin(w.u.Target, d), a); err != nil {
			return err
		}
	}
	return nil
}

// ---- checking --------------------------------------------------------------------------

// DeriveVerified is what a check found.
type DeriveVerified struct {
	Series      string   `json:"series"`
	Generation  uint64   `json:"generation"`
	Output      string   `json:"output"`
	Units       int      `json:"units"`
	Entries     int      `json:"entries"`
	Bytes       int64    `json:"bytes"`
	Decoded     int64    `json:"bytes_decoded"`
	Differences []string `json:"differences,omitempty"`
	Missing     []string `json:"missing,omitempty"`
	OK          bool     `json:"ok"`
	Micros      int64    `json:"micros"`
}

// deriveEntry is what one path should be.
type deriveEntry struct {
	typ    fs.FileMode
	mode   uint32
	uid    uint32
	gid    uint32
	mtime  int64
	size   int64
	sum    [32]byte
	target string // of a symbolic link; of a hard link the path it is one with
	dev    uint64
	xattrs string
}

func (e deriveEntry) String() string {
	return fmt.Sprintf("type %v mode %o owner %d:%d time %d size %d sha256 %x link %q device %d xattrs %s", e.typ, e.mode, e.uid, e.gid, e.mtime, e.size, e.sum, e.target, e.dev, e.xattrs)
}

func deriveXattrs(xs []FileTreeXattr) string {
	h := sha256.New()
	for _, x := range xs {
		fmt.Fprintf(h, "%q %x\n", x.Name, x.Value)
	}
	return fmt.Sprintf("%d:%x", len(xs), h.Sum(nil)[:8])
}

// deriveExpect builds what the output of one unit should be, without writing.
type deriveExpect struct {
	u        *deriveUnit
	strip    int
	want     map[string]*deriveEntry
	explicit map[string]bool
	decoded  int64
	buf      []byte
}

func (e *deriveExpect) path(name string) (string, error) {
	rel, ok := deriveSafe(name, e.strip)
	if !ok {
		return "", fmt.Errorf("entry %q has an unsafe name", name)
	}
	if rel == "" && !(e.strip == 0 && strings.Trim(name, "./") == "") {
		return "", errDeriveDropped
	}
	full := treeJoin(e.u.Target, rel)
	for d := path.Dir(full); d != "." && d != e.u.Target && strings.HasPrefix(d, e.u.Target); d = path.Dir(d) {
		if e.want[d] == nil {
			e.want[d] = deriveDirEntry()
		}
	}
	if old := e.want[full]; old != nil && old.typ == fs.ModeDir && rel != "" {
		for p := range e.want { // a later entry of the name replaces what was below an earlier directory
			if strings.HasPrefix(p, full+"/") {
				delete(e.want, p)
			}
		}
	}
	return full, nil
}

func deriveDirEntry() *deriveEntry {
	return &deriveEntry{typ: fs.ModeDir, mode: 0o755, mtime: 0, xattrs: deriveXattrs(nil)}
}

func (e *deriveExpect) dir(name string, h deriveHeader) error {
	full, err := e.path(name)
	if err != nil {
		return err
	}
	e.want[full] = &deriveEntry{typ: fs.ModeDir, mode: h.mode, uid: h.uid, gid: h.gid, mtime: h.mtime.UnixNano(), xattrs: deriveXattrs(h.xattrs)}
	e.explicit[full] = true
	return nil
}

func (e *deriveExpect) file(name string, h deriveHeader, data io.Reader, _ *composeInput, _ int64, _ func() (string, error)) error {
	full, err := e.path(name)
	if err != nil {
		return err
	}
	d := sha256.New()
	if e.buf == nil {
		e.buf = make([]byte, 1<<20)
	}
	n, err := io.CopyBuffer(d, data, e.buf)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	e.decoded += n
	en := &deriveEntry{mode: h.mode, uid: h.uid, gid: h.gid, mtime: h.mtime.UnixNano(), size: n, xattrs: deriveXattrs(h.xattrs)}
	d.Sum(en.sum[:0])
	e.want[full] = en
	return nil
}

func (e *deriveExpect) symlink(name, target string, h deriveHeader) error {
	full, err := e.path(name)
	if err != nil {
		return err
	}
	e.want[full] = &deriveEntry{typ: fs.ModeSymlink, mode: 0o777, uid: h.uid, gid: h.gid, mtime: h.mtime.UnixNano(), size: int64(len(target)), target: target, xattrs: deriveXattrs(h.xattrs)}
	return nil
}

func (e *deriveExpect) link(name, target string, h deriveHeader) error {
	full, err := e.path(name)
	if err != nil {
		return err
	}
	tfull, err := e.path(target)
	if err != nil || e.want[tfull] == nil {
		return fmt.Errorf("hard link %q to %q", name, target)
	}
	x := *e.want[tfull]
	if x.target == "" || x.typ == fs.ModeSymlink {
		x.target = tfull
	}
	if x.typ == fs.ModeSymlink {
		x.target = e.want[tfull].target
	}
	e.want[full] = &x
	return nil
}

func (e *deriveExpect) special(name string, h deriveHeader) error {
	full, err := e.path(name)
	if err != nil {
		return err
	}
	e.want[full] = &deriveEntry{typ: h.typ, mode: h.mode, uid: h.uid, gid: h.gid, mtime: h.mtime.UnixNano(), dev: h.dev, xattrs: deriveXattrs(h.xattrs)}
	return nil
}

// DeriveVerify decodes what a complete record names again from its input generations, writes nothing, and compares every entry
// of the output generation.
func (s *Store) DeriveVerify(series string, gen uint64) (*DeriveVerified, error) {
	start := time.Now()
	r, _, units, err := s.deriveAt(series, gen, true)
	if err != nil {
		return nil, err
	}
	v := &DeriveVerified{Series: r.Series, Generation: r.Generation, Output: volKey(r.Output.Tree, r.Output.Generation), Units: len(units)}
	if !r.Complete {
		return nil, deriveErr("record %d is partial; check a complete one", r.Generation)
	}
	recipe := r.Recipe
	for i := range recipe.Inputs { // the recorded generations, not the heads
		for _, x := range r.Inputs {
			if strings.EqualFold(x.Name, recipe.Inputs[i].Name) && x.Kind == "tree" {
				recipe.Inputs[i].Generation = x.Generation
			}
		}
	}
	x := &deriveInputs{s: s, src: s.rootSources(), files: map[string][]*deriveSource{}}
	defer x.close()
	for i := range recipe.Inputs {
		in := &recipe.Inputs[i]
		var res DeriveResolved
		for _, y := range r.Inputs {
			if strings.EqualFold(y.Name, in.Name) {
				res = y
			}
		}
		var files []*deriveSource
		if in.Tree != "" {
			rd, err := s.FileTreeOpenReader(in.Tree, in.Generation)
			if err != nil || hex.EncodeToString(rd.root.commit[:]) != res.Commitment {
				if rd != nil {
					rd.Close()
				}
				v.Missing = append(v.Missing, fmt.Sprintf("input %s, tree %s", in.Name, volKey(in.Tree, in.Generation)))
				continue
			}
			x.trees = append(x.trees, rd)
			rd.Walk(in.Path, func(i FileTreeInfo) error {
				if i.Type == 0 && i.Path != "" {
					if f, err := rd.openInfo(i); err == nil {
						files = append(files, &deriveSource{rel: i.Path, in: f.composeInput(), info: i})
					}
				}
				return nil
			})
		} else {
			view, err := s.SnapshotOpenView(res.ID)
			if err != nil {
				v.Missing = append(v.Missing, fmt.Sprintf("input %s, snapshot %s", in.Name, res.ID))
				continue
			}
			list := in.Prefix
			if list != "" {
				list += "/"
			}
			for _, e := range view.d.Entries {
				rel := strings.TrimPrefix(e.Key, list)
				if p, ok := deriveClean(rel); !ok || p == "" {
					continue
				}
				cin, _, err := x.src.held.open(&ComposeSource{Snapshot: res.ID, Key: e.Key})
				if err != nil {
					return nil, err
				}
				files = append(files, &deriveSource{rel: rel, in: cin, info: deriveObjectInfo(rel, e.Size, cin)})
			}
			view.Close()
		}
		for _, f := range files {
			if f.id, _, err = deriveIdentity(f.in); err != nil {
				return nil, err
			}
		}
		x.files[strings.ToLower(in.Name)] = files
	}
	if len(v.Missing) > 0 {
		return v, nil
	}
	var ref DeriveRefusal
	plan := derivePlan(&recipe, x, &ref)
	if ref.any() {
		v.Differences = append(v.Differences, "the recipe refuses its recorded inputs: "+ref.Error())
		return v, nil
	}
	diff := func(format string, a ...any) {
		if len(v.Differences) < deriveListed {
			v.Differences = append(v.Differences, fmt.Sprintf(format, a...))
		}
	}
	if len(plan) != len(units) {
		diff("%d units, the record has %d", len(plan), len(units))
	}
	want := map[string]*deriveEntry{"": deriveDirEntry()}
	for k, u := range plan {
		if k < len(units) && (units[k].Key != u.Key || units[k].Target != u.Target) {
			diff("unit %d (%s): key or target is not the recorded one", k, u.Path)
		}
		for d := path.Dir(u.Target); d != "."; d = path.Dir(d) {
			want[d] = deriveDirEntry()
		}
		st := &recipe.Steps[u.Step]
		if st.Op == "copy" {
			d := sha256.New()
			n, err := io.CopyBuffer(d, io.NewSectionReader(&deriveRA{in: u.src.in}, 0, u.src.in.size), make([]byte, 1<<20))
			if err != nil {
				return nil, err
			}
			xs := []FileTreeXattr{}
			if u.src.in.xs != nil {
				xs, _ = u.src.in.xs()
			}
			i := u.src.info
			en := &deriveEntry{mode: i.Mode, uid: i.UID, gid: i.GID, mtime: i.Mtime.UnixNano(), size: n, xattrs: deriveXattrs(xs)}
			d.Sum(en.sum[:0])
			want[u.Target] = en
			v.Decoded += n
			continue
		}
		e := &deriveExpect{u: &u.deriveUnit, strip: st.Strip, want: want, explicit: map[string]bool{}}
		want[u.Target] = deriveDirEntry()
		if err := deriveDecode(u.src.in, u.Path, e); err != nil {
			diff("unit %s: %v", u.Path, err)
		}
		v.Decoded += e.decoded
	}
	rd, err := s.FileTreeOpenReader(r.Output.Tree, r.Output.Generation)
	if err != nil {
		v.Missing = append(v.Missing, "output "+v.Output)
		return v, nil
	}
	defer rd.Close()
	first := map[uint64]string{}
	got := map[string]bool{}
	buf := make([]byte, 1<<20)
	err = rd.Walk("", func(i FileTreeInfo) error {
		got[i.Path] = true
		w := want[i.Path]
		if w == nil {
			diff("%s is in the output, not in what the inputs make", cmp.Or(i.Path, "."))
			return nil
		}
		xs, _ := rd.xattrs(i.Ino)
		g := deriveEntry{typ: i.Type, mode: i.Mode, uid: i.UID, gid: i.GID, mtime: i.Mtime.UnixNano(), size: i.Size, dev: i.Device, xattrs: deriveXattrs(xs)}
		if i.Type == fs.ModeSymlink {
			g.target, g.mode = i.Target, w.mode
		}
		if i.Type == 0 {
			f, err := rd.openInfo(i)
			if err != nil {
				return err
			}
			d := sha256.New()
			if _, err := io.CopyBuffer(d, io.NewSectionReader(f, 0, i.Size), buf); err != nil {
				return fmt.Errorf("%s: %w", i.Path, err)
			}
			d.Sum(g.sum[:0])
			v.Bytes += i.Size
			if p, ok := first[i.Ino]; ok && i.Nlink > 1 {
				g.target = p
			} else if i.Nlink > 1 {
				first[i.Ino] = i.Path
			}
		}
		ww := *w
		if ww.typ == 0 && ww.target != "" && g.target == "" { // a hard link walked first: its peer is the other name
			first[i.Ino] = ww.target
			g.target = ww.target
		}
		if ww.typ == 0 && ww.target == "" && g.target != "" {
			ww.target = g.target // the first name of a hard link, found under another
			if !strings.HasPrefix(g.target, path.Dir(i.Path)) && want[g.target] == nil {
				ww.target = ""
			}
		}
		if ww != g {
			diff("%s: is %v, should be %v", cmp.Or(i.Path, "."), g, ww)
		}
		v.Entries++
		return nil
	})
	if err != nil {
		return nil, err
	}
	for p := range want {
		if !got[p] {
			diff("%s is missing from the output", cmp.Or(p, "."))
		}
	}
	v.OK = len(v.Differences) == 0 && len(v.Missing) == 0
	v.Micros = time.Since(start).Microseconds()
	return v, nil
}

// ---- branches: the generation two of them have in common is kept by retention ----------------
//
// Retention (section 16zj2) leaves out what a capture names, so a derivation's record keeps its inputs and its output for as long as it
// is kept. A branch of a tree (section 16za2) depends on a generation in the same way: a merge needs the newest one both sides
// include. That generation is a function of the two heads, so it is kept like a record's member: retention leaves it out for as
// long as both trees are there, and once a merge or a sync takes either side further, the hold moves to the new common generation and
// the old one goes with the next retention. One generation per pair of trees that took from each other, at most two where each took
// the other's state. Explicit deletion of a generation goes on as before, as it does for captures.

// ftHolds are the generations of tree id that are the newest common generation of id with a tree it took from or that took from it,
// and generation 1 of id where it stands for one that is gone.
func (s *Store) ftHolds(id string) (map[uint64]string, error) {
	head, err := s.FileTreeRootAt(id, 0)
	if err != nil {
		return nil, err
	}
	ids, err := s.rootIDs(fileTreeKind)
	if err != nil {
		return nil, err
	}
	mine := s.ftLineage(head)
	out := map[uint64]string{}
	for _, other := range ids {
		if other == id {
			continue
		}
		oh, err := s.FileTreeRootAt(other, 0)
		if err != nil {
			continue
		}
		theirs := s.ftLineage(oh)
		if _, ok := mine[other]; !ok {
			if _, ok := theirs[id]; !ok {
				continue
			}
		}
		for _, x := range s.ftBases(head, oh, mine, theirs) {
			if x.tree == id {
				out[x.gen] = "the common generation with " + other
				continue
			}
			if _, err := s.FileTreeRootAt(x.tree, x.gen); err != nil { // gone: generation 1 of a fork of it stands for it
				if r, err := s.FileTreeRootAt(id, 1); err == nil && r.OriginID == x.tree && r.OriginGen == x.gen && r.Origin == x.commit {
					out[1] = "it stands for " + x.String() + ", the common generation with " + other
				}
			}
		}
	}
	return out, nil
}

// ftBases are the newest generations that a and b include: one, or several where each side took the other's state.
func (s *Store) ftBases(a, b *FileTreeRoot, la, lb ftLineage) []ftKnown {
	var both []ftKnown
	for _, id := range slices.Sorted(maps.Keys(la)) {
		x, y := la[id], lb[id]
		if y.gen == 0 {
			continue
		}
		if y.gen < x.gen {
			x = y
		}
		both = append(both, x)
	}
	ls := make([]ftLineage, len(both))
	for i, x := range both {
		r, err := s.FileTreeRootAt(x.tree, x.gen)
		if err != nil || r.commit != x.commit {
			for _, side := range []*FileTreeRoot{a, b} {
				if f, err := s.FileTreeRootAt(side.Tree, 1); err == nil && f.OriginID == x.tree && f.OriginGen == x.gen && f.Origin == x.commit {
					r, err = f, nil
					break
				}
			}
			if err != nil {
				continue
			}
		}
		ls[i] = s.ftLineage(r)
	}
	var out []ftKnown
	for i := range both {
		older := false
		for j := range both {
			older = older || i != j && ls[j] != nil && ls[j].includes(both[i]) && !(ls[i] != nil && ls[i].includes(both[j]) && j > i)
		}
		if !older {
			out = append(out, both[i])
		}
	}
	return out
}

// ---- the command line and the server -----------------------------------------------------

const deriveUsage = `zeros3 derive: trees made of immutable inputs by declared operators, kept up and reused across generations
  derive run   (-store DIR | -endpoint URL) -recipe FILE [-name N] [-keep N] [-plan]     a new derivation; prints its record
  derive run   (-store DIR | -endpoint URL) SERIES [-recipe FILE] [-keep N] [-plan]       its next generation, from the inputs now
  derive show  (-store DIR | -endpoint URL) SERIES[@N]
  derive verify (-store DIR | -endpoint URL) SERIES[@N]      decode again from the recorded inputs, compare every file
  derive prune (-store DIR | -endpoint URL) SERIES -keep N   as capture prune: older records, and what only they made, go
A recipe: {"version":1,"inputs":[{"name":"src","bucket":"b","prefix":"releases"}],"steps":[{"input":"src","op":"unpack","include":["*.tar.gz"],"to":"unpacked","strip":1}]}
Operators: copy (files as they are, by naming their chunks), unpack (tar, tar.gz, tar.bz2, zip, whl, jar, gz: into a directory per archive).`

func runDerive(args []string) {
	usage := func() { fmt.Fprintln(os.Stderr, deriveUsage); os.Exit(2) }
	if len(args) == 0 {
		usage()
	}
	cmd := args[0]
	f := flag.NewFlagSet("derive "+cmd, flag.ExitOnError)
	f.Usage = func() { fmt.Fprintln(f.Output(), deriveUsage) }
	dir := f.String("store", "", "")
	recipeFile, name := f.String("recipe", "", ""), f.String("name", "", "")
	keep, plan := f.Int("keep", 0, ""), f.Bool("plan", false, "")
	online := snapshotExportFlags(f)
	f.Parse(args[1:])
	cfg, remote := online()
	res, err := func() (any, error) {
		if (*dir != "") == remote {
			return nil, errors.New("give one of -store and -endpoint")
		}
		with := func(write bool, fn func(s *Store) (any, error)) (any, error) {
			s, done, err := captureOpen(*dir, nil, write)
			if err != nil {
				return nil, err
			}
			r, err := fn(s)
			return r, errors.Join(err, done())
		}
		var series string
		var gen uint64
		if f.NArg() > 1 || f.NArg() == 0 && cmd != "run" {
			usage()
		}
		if f.NArg() == 1 {
			var err error
			if series, gen, err = captureArg(f.Arg(0)); err != nil {
				return nil, err
			}
		}
		switch cmd {
		case "run":
			req := &DeriveRequest{Version: deriveVersion, Series: series, New: series == "", Name: *name, Operation: newUUIDv7(), Keep: *keep, Plan: *plan}
			if *recipeFile != "" {
				b, err := os.ReadFile(*recipeFile)
				if err != nil {
					return nil, err
				}
				req.Recipe = &DeriveRecipe{}
				if err := volJSON(b, req.Recipe); err != nil {
					return nil, err
				}
			}
			if gen != 0 || req.New && req.Recipe == nil {
				usage()
			}
			if !remote {
				return with(true, func(s *Store) (any, error) { return s.Derive(context.Background(), req) })
			}
			r := &DeriveResult{}
			return r, deriveCall(cfg, http.MethodPost, url.Values{}, req, r)
		case "show", "verify":
			if remote {
				q := url.Values{"series": {series}, "generation": {fmt.Sprint(gen)}}
				if cmd == "verify" {
					q.Set("verify", "1")
					r := &DeriveVerified{}
					return r, deriveCall(cfg, http.MethodGet, q, nil, r)
				}
				r := &DeriveResult{}
				return r, deriveCall(cfg, http.MethodGet, q, nil, r)
			}
			if cmd == "show" {
				return with(false, func(s *Store) (any, error) { return s.DeriveAt(series, gen) })
			}
			return with(false, func(s *Store) (any, error) {
				v, err := s.DeriveVerify(series, gen)
				if err == nil && !v.OK {
					volPrint(v)
					err = errors.New("the output is not what the recorded inputs make")
				}
				return v, err
			})
		case "prune":
			if gen != 0 || *keep < 1 {
				usage()
			}
			if remote {
				var r CapturePruned
				return r, captureCall(cfg, http.MethodPost, url.Values{"series": {series}, "prune": {fmt.Sprint(*keep)}}, nil, &r)
			}
			return with(true, func(s *Store) (any, error) { return s.CapturePrune(series, *keep) })
		}
		usage()
		return nil, nil
	}()
	if err != nil {
		fmt.Fprintf(os.Stderr, "zeros3: derive: %v\n", strings.TrimPrefix(err.Error(), "volume: "))
		os.Exit(1)
	}
	volPrint(res)
}

func deriveCall(cfg syncClientConfig, method string, q url.Values, req, out any) error {
	d, err := discoverZeroS3(cfg)
	if err != nil {
		return err
	}
	if d.Derive < 1 {
		return errors.New("the server does not run derivations")
	}
	var body []byte
	if req != nil {
		if body, err = json.Marshal(req); err != nil {
			return err
		}
	}
	resp, data, err := cfg.signAndDo(context.Background(), method, zeros3DerivePath+"?"+q.Encode(), body, nil)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return nativeError(resp, data)
	}
	return json.Unmarshal(data, out)
}

// handleDerive serves zeros3DerivePath.
func (srv *Server) handleDerive(w http.ResponseWriter, r *http.Request, rawQuery string, check payloadCheck) {
	s := srv.store
	body, ok := readBufferedBodyLimit(w, r, zeros3DerivePath, check, captureMax)
	if !ok {
		return
	}
	q := parseVolQuery(rawQuery, "series", "generation", "verify")
	gen, series, err := uint64(q.num("generation", false)), q.q.Get("series"), q.err
	var res any
	switch {
	case err != nil:
	case r.Method == http.MethodGet && series != "" && q.flag("verify"):
		res, err = s.DeriveVerify(series, gen)
	case r.Method == http.MethodGet && series != "":
		res, err = s.DeriveAt(series, gen)
	case r.Method == http.MethodPost:
		var req DeriveRequest
		if err = volJSON(body, &req); err == nil {
			res, err = s.Derive(r.Context(), &req)
		}
	default:
		writeSyncError(w, http.StatusNotFound, "UnknownOperation", "unknown derive operation or method")
		return
	}
	var ref *DeriveRefusal
	switch {
	case err == nil:
		writeSyncJSON(w, http.StatusOK, res)
	case errors.As(err, &ref):
		code := "DeriveRefused"
		if len(ref.Conflicts) > 0 {
			code = "DeriveConflict"
		}
		writeSyncError(w, http.StatusConflict, code, ref.Error())
	default:
		writeTransactionError(w, err)
	}
}

var _ = binary.LittleEndian
var _ hash.Hash
