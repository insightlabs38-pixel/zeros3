package main

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html"
	"io"
	"io/fs"
	"maps"
	"net"
	"net/http"
	"net/mail"
	"net/textproto"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// =============================================================================
// 16zj7. Package sets: closures of versioned packages with exact identities and lineage (`zeros3 packages`, DF222)
//
// A build that may not reach the internet needs every package it will ask for, in the bytes that its lock names, and no
// other. A copied cache directory holds whatever the last builds happened to fetch, says nothing about which job needed
// which file, and is copied whole for every change. A package database beside the store would be a second authority.
//
// Root. A package set is a file tree (section 16za), and a generation of the set one generation of the tree, laid out as the
// ecosystems' own clients read a repository from a directory:
//
//	packages.json                        head: members, their files with SHA-256 and sizes, locks, sources, parents, root
//	go/<module>/@v/<version>.mod|.zip|.info   Go's module proxy protocol (GOPROXY=file://...), escaped as the go command escapes
//	go/<module>/@v/list                  the versions of the module in this generation
//	pypi/files/<filename>                wheels and source distributions as they were published
//	pypi/files/<wheel>.metadata          the wheel's METADATA, byte for byte (PEP 658)
//	pypi/simple/[<project>/]index.html   the simple repository API (PEP 503) with hashes in the links
//	zeros3/locks/<name>                  the locks this generation was checked against, as given
//	zeros3/statement.json                an in-toto Statement (v1) whose subjects are the files and locks: unsigned
//
// Exported, or mounted, a generation needs no ZeroS3: GOPROXY=file://DIR/go and pip --index-url file://DIR/pypi/simple. Retention,
// bundles, captures, archives, owners and collection treat it as any tree. No store feature, root kind or journal record is new.
//
// Identity. A member is (ecosystem, name, version): a module path and version of Go, or a normalized project name (PEP 503) and
// version of Python. Its files are named by SHA-256 and size, and for Go also by the hash that go.sum holds (h1, the dirhash of the
// zip's files or of go.mod), which a build recomputes from the content. A version is immutable: a build refuses other bytes for a
// file that a member already has. The root of a generation is the SHA-256 of
//
//	"zeros3-packages 1\n", then for each member in order: "member " ecosystem " " name " " version "\n" and for each of its files in
//	order of paths: "file " path " " kind " " size " " SHA-256 "\n"; then for each lock in order of names: "lock " name " " SHA-256 "\n"
//
// Lineage (sources, parents, a declared derivation) is beside the root, not in it: the same packages imported twice have one root.
//
// Closure. A lock is go.sum, or a requirements file whose every line pins name==version with --hash (pip's hash-checking mode). A
// generation holds a lock only if it has every file that the lock names, with that hash: otherwise nothing is committed and the
// missing files are listed. A requirement under an environment marker that the set lacks is listed as conditional, not refused: which
// environment the set is for is the caller's choice. The set does not solve dependencies. It checks what a solver wrote down.
//
// Checked and not. Every file a build takes is read: SHA-256, size, a Go zip's names and h1, go.mod's module path, a wheel's METADATA
// against its file name. Not: signatures of any kind, the Go checksum database, that a package builds or that its build is
// reproducible. The statement says so in its predicate; whoever signs it vouches for it.
//
//	POST /_zeros3/v1/packages                                   PackagesBuild: the next generation
//	GET  /_zeros3/v1/packages/show|verify|diff?tree=&generation=  the head; every file against it; members added and removed
//	GET  /_zeros3/v1/packages/export?tree=&generation=&lock=      a tar of the generation, or of one lock's closure as a set of its own
//
// `zeros3 packages serve` answers Go's module proxy protocol and the simple repository API (PEP 503 HTML and PEP 691 JSON) on a
// local address, from a running server, a stopped store or an exported directory, a lock's closure only if asked: go and pip need
// nothing else. Every byte it sends is compared with the head's SHA-256 before the last of it leaves.
//
// Prior art: Athens and goproxy mirrors (directories of what was fetched), devpi and bandersnatch (a project's whole history),
// pip download and go mod download (one job's files, no record), Nix closures (exact inputs by hash, a store of their own).
// =============================================================================

const (
	zeros3PackagesPath = "/_zeros3/v1/packages"
	packagesAPI        = 1
	psFormat           = "zeros3-packages"
	psHeadFile         = "packages.json"
	psStatementFile    = "zeros3/statement.json"
	psLockDir          = "zeros3/locks/"
	psGoDir            = "go/"
	psPyFiles          = "pypi/files/"
	psPySimple         = "pypi/simple/"
	psRootV            = "zeros3-packages 1\n"
	psStatementType    = "https://in-toto.io/Statement/v1"
	psPredicateType    = "https://github.com/insightlabs38-pixel/zeros3/blob/main/docs/PROTOCOL.md#package-sets"

	psGoZipMax   = 500 << 20 // a module's zip and its content, as the go command bounds them
	psGoModMax   = 16 << 20
	psGoInfoMax  = 64 << 10
	psHeadMax    = 256 << 20
	psLockMax    = 16 << 20
	psMetaMax    = 16 << 20 // METADATA or PKG-INFO
	psFileMax    = int64(4) << 30
	psMembersMax = 1 << 20
	psSourcesMax = 64
	psListMax    = 1000 // missing files named in an error
)

var errPackages = errors.New("package set")

func psErr(format string, a ...any) error {
	return fmt.Errorf("%w: packages: "+format, append([]any{errVolumeArgument}, a...)...)
}

// psConflict is a refusal by content: a version's bytes changed, a lock names a hash that the file does not have, a closure is incomplete.
func psConflict(format string, a ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{errPackages}, a...)...)
}

// ---- the head --------------------------------------------------------------------------------

// PackageFile is one file of a member.
type PackageFile struct {
	Path           string `json:"path"`
	Kind           string `json:"kind"` // go: zip, mod, info; pypi: wheel, sdist, metadata
	Size           int64  `json:"size"`
	SHA256         string `json:"sha256"`
	H1             string `json:"h1,omitempty"`              // go: the hash in go.sum
	Of             string `json:"of,omitempty"`              // metadata: the wheel it was read from
	RequiresPython string `json:"requires_python,omitempty"` // pypi
}

// PackageMember is one version of one package.
type PackageMember struct {
	Ecosystem string        `json:"ecosystem"` // go or pypi
	Name      string        `json:"name"`      // a module path, or a normalized project name
	Version   string        `json:"version"`
	Files     []PackageFile `json:"files"`
	Time      string        `json:"time,omitempty"`     // go: of .info
	Requires  []string      `json:"requires,omitempty"` // as declared: go.mod's require lines, a wheel's Requires-Dist
	From      string        `json:"from,omitempty"`     // the source its first files came from
}

func (m *PackageMember) key() string { return m.Ecosystem + " " + m.Name + " " + m.Version }

func (m *PackageMember) file(kind string) *PackageFile {
	for i := range m.Files {
		if m.Files[i].Kind == kind {
			return &m.Files[i]
		}
	}
	return nil
}

// PackageLock is a lock that the generation holds: every file it needs is there.
type PackageLock struct {
	Name        string   `json:"name"`
	Ecosystem   string   `json:"ecosystem"`
	Path        string   `json:"path"`
	SHA256      string   `json:"sha256"`
	Entries     int      `json:"entries"`
	Needs       []string `json:"needs"`                 // paths of the files it names, in order
	Conditional []string `json:"conditional,omitempty"` // requirements under markers that the set lacks
}

// PackageSource is where a build took files from.
type PackageSource struct {
	Tree       string `json:"tree,omitempty"`
	Generation uint64 `json:"generation,omitempty"`
	Commitment string `json:"commitment,omitempty"`
	Prefix     string `json:"prefix,omitempty"`
	Dir        string `json:"dir,omitempty"` // a host directory: only for a build in the process that has the store
}

func (s PackageSource) String() string {
	if s.Dir != "" {
		return "dir:" + s.Dir
	}
	x := "tree:" + s.Tree
	if s.Generation > 0 {
		x += fmt.Sprintf("@%d", s.Generation)
	}
	if s.Prefix != "" {
		x += "/" + s.Prefix
	}
	return x
}

// PackageSetRef names a generation of a set and what it is to another.
type PackageSetRef struct {
	Tree       string `json:"tree"`
	Generation uint64 `json:"generation"`
	Root       string `json:"root,omitempty"`
	Relation   string `json:"relation,omitempty"` // base, selected (a closure of it), declared
}

// PackageSetHead is packages.json.
type PackageSetHead struct {
	Format     string            `json:"format"`
	Version    int               `json:"version"`
	Root       string            `json:"root"`
	Members    int               `json:"members"`
	Files      int               `json:"files"`
	Bytes      int64             `json:"bytes"`
	Content    []PackageMember   `json:"content"`
	Locks      []PackageLock     `json:"locks"`
	Sources    []PackageSource   `json:"sources,omitempty"`
	Parents    []PackageSetRef   `json:"parents,omitempty"`
	Derivation map[string]string `json:"derivation,omitempty"`
	Checked    []string          `json:"checked"`
	NotChecked []string          `json:"not_checked"`
}

var (
	psChecked    = []string{"sha256 and size of every file", "go: h1 of every zip and go.mod, recomputed", "go: module paths of zip and go.mod", "pypi: METADATA against the file name", "locks: every file they name, by hash"}
	psNotChecked = []string{"signatures", "the go checksum database", "that a package builds", "reproducibility of any build"}
)

func psRoot(members []PackageMember, locks []PackageLock) string {
	h := sha256.New()
	h.Write([]byte(psRootV))
	for i := range members {
		m := &members[i]
		fmt.Fprintf(h, "member %s %s %s\n", m.Ecosystem, m.Name, m.Version)
		for _, f := range m.Files {
			fmt.Fprintf(h, "file %s %s %d %s\n", f.Path, f.Kind, f.Size, f.SHA256)
		}
	}
	for _, l := range locks {
		fmt.Fprintf(h, "lock %s %s\n", l.Name, l.SHA256)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func psSortMembers(l []PackageMember) {
	for i := range l {
		slices.SortFunc(l[i].Files, func(a, b PackageFile) int { return strings.Compare(a.Path, b.Path) })
	}
	slices.SortFunc(l, func(a, b PackageMember) int {
		return cmp.Or(strings.Compare(a.Ecosystem, b.Ecosystem), strings.Compare(a.Name, b.Name), strings.Compare(a.Version, b.Version))
	})
}

// finish fills in what follows from members and locks.
func (h *PackageSetHead) finish() {
	h.Format, h.Version = psFormat, 1
	psSortMembers(h.Content)
	slices.SortFunc(h.Locks, func(a, b PackageLock) int { return strings.Compare(a.Name, b.Name) })
	h.Members, h.Files, h.Bytes = len(h.Content), 0, 0
	for i := range h.Content {
		for _, f := range h.Content[i].Files {
			h.Files, h.Bytes = h.Files+1, h.Bytes+f.Size
		}
	}
	if h.Content == nil {
		h.Content = []PackageMember{}
	}
	if h.Locks == nil {
		h.Locks = []PackageLock{}
	}
	h.Checked, h.NotChecked = psChecked, psNotChecked
	h.Root = psRoot(h.Content, h.Locks)
}

func (h *PackageSetHead) encode() []byte {
	b, err := json.MarshalIndent(h, "", " ")
	if err != nil {
		panic(err)
	}
	return append(b, '\n')
}

// parsePackageHead reads packages.json and checks what it says of itself: format, paths and root.
func parsePackageHead(b []byte) (*PackageSetHead, error) {
	h := &PackageSetHead{}
	if err := json.Unmarshal(b, h); err != nil {
		return nil, psConflict("%s: %v", psHeadFile, err)
	}
	if h.Format != psFormat || h.Version != 1 {
		return nil, psConflict("%s is no package set of version 1", psHeadFile)
	}
	seen := map[string]bool{}
	for i := range h.Content {
		m := &h.Content[i]
		if err := psCheckName(m.Ecosystem, m.Name, m.Version); err != nil {
			return nil, err
		}
		for _, f := range m.Files {
			if f.Path != psFilePath(m, f) || seen[f.Path] || len(f.SHA256) != 64 || f.Size < 0 {
				return nil, psConflict("%s: member %s has a file %q out of place", psHeadFile, m.key(), f.Path)
			}
			seen[f.Path] = true
		}
	}
	if psRoot(h.Content, h.Locks) != h.Root {
		return nil, psConflict("%s: the members and locks do not give its root", psHeadFile)
	}
	return h, nil
}

// ---- names --------------------------------------------------------------------------------------

// psGoEscape escapes a module path or version as the go command does: an upper-case letter becomes '!' and the letter.
func psGoEscape(s string) string {
	var b strings.Builder
	for _, r := range s {
		if 'A' <= r && r <= 'Z' {
			b.WriteByte('!')
			r += 'a' - 'A'
		}
		b.WriteRune(r)
	}
	return b.String()
}

func psGoUnescape(s string) (string, bool) {
	var b strings.Builder
	bang := false
	for _, r := range s {
		switch {
		case bang:
			if r < 'a' || r > 'z' {
				return "", false
			}
			b.WriteRune(r - ('a' - 'A'))
			bang = false
		case r == '!':
			bang = true
		case 'A' <= r && r <= 'Z':
			return "", false
		default:
			b.WriteRune(r)
		}
	}
	return b.String(), !bang
}

func psGoPathOK(p string) bool {
	if p == "" || len(p) > 1024 || p[0] == '/' || p[len(p)-1] == '/' || p[0] == '-' || strings.Contains(p, "//") {
		return false
	}
	for _, e := range strings.Split(p, "/") {
		if e == "." || e == ".." || e == "" || e[0] == '.' && len(e) == 1 {
			return false
		}
	}
	for _, r := range p {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("-._~/+", r)) {
			return false
		}
	}
	first, _, _ := strings.Cut(p, "/")
	return strings.Contains(first, ".") || first == "example" || first == "test" // the go command's rule for paths it downloads, plus test domains
}

func psGoVersionOK(v string) bool {
	if len(v) < 2 || len(v) > 128 || v[0] != 'v' || strings.Contains(v, "..") {
		return false
	}
	for _, r := range v {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("-.+", r)) {
			return false
		}
	}
	return true
}

// psPyNormalize is PEP 503's normalized name.
func psPyNormalize(n string) string {
	var b strings.Builder
	sep := false
	for _, r := range strings.ToLower(n) {
		if r == '-' || r == '_' || r == '.' {
			sep = true
			continue
		}
		if sep && b.Len() > 0 {
			b.WriteByte('-')
		}
		sep = false
		b.WriteRune(r)
	}
	return b.String()
}

func psPyNameOK(n string) bool {
	if n == "" || len(n) > 200 || n != psPyNormalize(n) {
		return false
	}
	for _, r := range n {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
			return false
		}
	}
	return true
}

func psPyVersionOK(v string) bool {
	if v == "" || len(v) > 128 {
		return false
	}
	for _, r := range v {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune(".!+_-", r)) {
			return false
		}
	}
	return true
}

func psCheckName(eco, name, version string) error {
	ok := false
	switch eco {
	case "go":
		ok = psGoPathOK(name) && psGoVersionOK(version)
	case "pypi":
		ok = psPyNameOK(name) && psPyVersionOK(version)
	}
	if !ok {
		return psErr("%q %q %q is no member name", eco, name, version)
	}
	return nil
}

// psPyFileName reads a wheel's or source distribution's file name: the project as written there, the version, the kind.
func psPyFileName(base string) (name, version, kind string, ok bool) {
	if strings.ContainsAny(base, "/\\ \n\r\t") || !utf8.ValidString(base) || len(base) > 512 {
		return "", "", "", false
	}
	switch {
	case strings.HasSuffix(base, ".whl"):
		p := strings.Split(strings.TrimSuffix(base, ".whl"), "-")
		if len(p) != 5 && len(p) != 6 {
			return "", "", "", false
		}
		name, version, kind = p[0], p[1], "wheel"
	case strings.HasSuffix(base, ".tar.gz"):
		stem := strings.TrimSuffix(base, ".tar.gz")
		i := strings.LastIndexByte(stem, '-')
		if i <= 0 {
			return "", "", "", false
		}
		name, version, kind = stem[:i], stem[i+1:], "sdist"
	default:
		return "", "", "", false
	}
	return name, version, kind, psPyNameOK(psPyNormalize(name)) && psPyVersionOK(version)
}

// psFilePath is where a file of a member lies in a generation.
func psFilePath(m *PackageMember, f PackageFile) string {
	switch m.Ecosystem {
	case "go":
		if f.Kind == "zip" || f.Kind == "mod" || f.Kind == "info" {
			return psGoDir + psGoEscape(m.Name) + "/@v/" + psGoEscape(m.Version) + "." + f.Kind
		}
	case "pypi":
		base := path.Base(f.Path)
		switch f.Kind {
		case "metadata":
			if f.Of != "" && base == path.Base(f.Of)+".metadata" {
				return psPyFiles + base
			}
		case "wheel", "sdist":
			if n, v, k, ok := psPyFileName(base); ok && k == f.Kind && psPyNormalize(n) == m.Name && psPyVersionEq(v, m.Version) {
				return psPyFiles + base
			}
		}
	}
	return ""
}

// psPyVersionEq compares versions as written in a file name and in METADATA or a lock: equal but for case and a leading v.
func psPyVersionEq(a, b string) bool {
	return strings.EqualFold(strings.TrimPrefix(strings.ToLower(a), "v"), strings.TrimPrefix(strings.ToLower(b), "v"))
}

// ---- content ---------------------------------------------------------------------------------------

// psHash1 is the go command's dirhash.Hash1: SHA-256 over "HEX  NAME\n" of each file's SHA-256, names in order.
func psHash1(names []string, sum func(name string) ([32]byte, error)) (string, error) {
	names = slices.Clone(names)
	slices.Sort(names)
	h := sha256.New()
	for _, n := range names {
		if strings.Contains(n, "\n") {
			return "", psConflict("a file name with a new line")
		}
		s, err := sum(n)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(h, "%x  %s\n", s, n)
	}
	return "h1:" + base64.StdEncoding.EncodeToString(h.Sum(nil)), nil
}

// psGoModInfo reads a go.mod: its module path and its require lines.
func psGoModInfo(b []byte) (module string, requires []string) {
	block := false
	for _, line := range strings.Split(string(b), "\n") {
		if i := strings.Index(line, "//"); i >= 0 {
			line = line[:i]
		}
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		unq := func(s string) string {
			if u, err := strconv.Unquote(s); err == nil {
				return u
			}
			return s
		}
		switch {
		case block && f[0] == ")":
			block = false
		case block:
			if len(f) >= 2 {
				requires = append(requires, unq(f[0])+" "+unq(f[1]))
			}
		case f[0] == "module" && len(f) >= 2 && module == "":
			module = unq(f[1])
		case f[0] == "require" && len(f) == 2 && f[1] == "(":
			block = true
		case f[0] == "require" && len(f) >= 3:
			requires = append(requires, unq(f[1])+" "+unq(f[2]))
		}
	}
	return module, requires
}

// psGoZipCheck reads a module's zip: every name below "PATH@VERSION/", none twice even in other case, the content within the go
// command's bounds; and gives its h1.
func psGoZipCheck(ra io.ReaderAt, size int64, mod, version string) (string, error) {
	if size > psGoZipMax {
		return "", psConflict("go %s %s: the zip has %d bytes", mod, version, size)
	}
	z, err := zip.NewReader(ra, size)
	if err != nil {
		return "", psConflict("go %s %s: %v", mod, version, err)
	}
	prefix := mod + "@" + version + "/"
	seen := map[string]bool{}
	var names []string
	sums := map[string][32]byte{}
	var total int64
	for _, f := range z.File {
		low := strings.ToLower(f.Name)
		if !strings.HasPrefix(f.Name, prefix) || seen[low] || strings.HasSuffix(f.Name, "/") || strings.Contains(f.Name, "\\") || !utf8.ValidString(f.Name) {
			return "", psConflict("go %s %s: the zip holds %q", mod, version, f.Name)
		}
		seen[low] = true
		r, err := f.Open()
		if err != nil {
			return "", psConflict("go %s %s: %s: %v", mod, version, f.Name, err)
		}
		h := sha256.New()
		n, err := io.Copy(h, io.LimitReader(r, psGoZipMax-total+1))
		r.Close()
		if total += n; err == nil && total > psGoZipMax {
			err = errors.New("more content than a module may have")
		}
		if err != nil {
			return "", psConflict("go %s %s: %s: %v", mod, version, f.Name, err)
		}
		sums[f.Name] = [32]byte(h.Sum(nil))
		names = append(names, f.Name)
	}
	return psHash1(names, func(n string) ([32]byte, error) { return sums[n], nil })
}

func psGoModHash(b []byte) string {
	h, _ := psHash1([]string{"go.mod"}, func(string) ([32]byte, error) { return sha256.Sum256(b), nil })
	return h
}

// psPyMeta reads the core metadata of a distribution: the bytes of METADATA (a wheel) or PKG-INFO (a source distribution).
func psPyMeta(ra io.ReaderAt, size int64, kind, file string) ([]byte, error) {
	switch kind {
	case "wheel":
		z, err := zip.NewReader(ra, size)
		if err != nil {
			return nil, psConflict("pypi %s: %v", file, err)
		}
		var found *zip.File
		for _, f := range z.File {
			dir, base, ok := strings.Cut(f.Name, "/")
			if ok && base == "METADATA" && strings.HasSuffix(dir, ".dist-info") {
				if found != nil {
					return nil, psConflict("pypi %s: more than one METADATA", file)
				}
				found = f
			}
		}
		if found == nil {
			return nil, psConflict("pypi %s: no .dist-info/METADATA", file)
		}
		r, err := found.Open()
		if err != nil {
			return nil, psConflict("pypi %s: %v", file, err)
		}
		defer r.Close()
		b, err := readAllLimited(r, psMetaMax)
		if err != nil {
			return nil, psConflict("pypi %s: METADATA: %v", file, err)
		}
		return b, nil
	case "sdist":
		g, err := gzip.NewReader(io.NewSectionReader(ra, 0, size))
		if err != nil {
			return nil, psConflict("pypi %s: %v", file, err)
		}
		tr := tar.NewReader(g)
		for range 1 << 16 {
			h, err := tr.Next()
			if err != nil {
				return nil, psConflict("pypi %s: no PKG-INFO at its top: %v", file, err)
			}
			if dir, base, ok := strings.Cut(strings.TrimPrefix(h.Name, "./"), "/"); ok && base == "PKG-INFO" && dir != "" && h.Typeflag == tar.TypeReg {
				b, err := readAllLimited(tr, psMetaMax)
				if err != nil {
					return nil, psConflict("pypi %s: PKG-INFO: %v", file, err)
				}
				return b, nil
			}
		}
		return nil, psConflict("pypi %s: no PKG-INFO among its first entries", file)
	}
	return nil, psErr("no kind %q", kind)
}

type psPyMetaInfo struct {
	name, version, requiresPython string
	requires                      []string
}

// psPyMetaParse reads the headers of core metadata (an email message, as its specification says).
func psPyMetaParse(b []byte) (psPyMetaInfo, error) {
	r := textproto.NewReader(bufio.NewReader(bytes.NewReader(b)))
	h, err := r.ReadMIMEHeader()
	if err != nil && !errors.Is(err, io.EOF) {
		if m, err2 := mail.ReadMessage(bytes.NewReader(b)); err2 == nil {
			h, err = textproto.MIMEHeader(m.Header), nil
		}
	}
	if err != nil && !errors.Is(err, io.EOF) {
		return psPyMetaInfo{}, err
	}
	return psPyMetaInfo{name: h.Get("Name"), version: h.Get("Version"), requiresPython: h.Get("Requires-Python"), requires: h.Values("Requires-Dist")}, nil
}

// ---- semantic versions, for the order of @v/list -----------------------------------------------------

func psSemverCmp(a, b string) int {
	parse := func(v string) (nums [3]int64, pre string, ok bool) {
		v = strings.TrimPrefix(v, "v")
		if i := strings.IndexByte(v, '+'); i >= 0 {
			v = v[:i]
		}
		core, pre, _ := strings.Cut(v, "-")
		p := strings.Split(core, ".")
		if len(p) != 3 {
			return nums, "", false
		}
		for i, x := range p {
			n, err := strconv.ParseInt(x, 10, 64)
			if err != nil {
				return nums, "", false
			}
			nums[i] = n
		}
		return nums, pre, true
	}
	x, xp, xok := parse(a)
	y, yp, yok := parse(b)
	if !xok || !yok {
		return cmp.Or(cmp.Compare(boolInt(xok), boolInt(yok)), strings.Compare(a, b))
	}
	for i := range 3 {
		if c := cmp.Compare(x[i], y[i]); c != 0 {
			return c
		}
	}
	switch {
	case xp == "" && yp == "":
		return strings.Compare(a, b)
	case xp == "":
		return 1 // a release follows its pre-releases
	case yp == "":
		return -1
	}
	xs, ys := strings.Split(xp, "."), strings.Split(yp, ".")
	for i := 0; i < len(xs) && i < len(ys); i++ {
		xn, xe := strconv.ParseInt(xs[i], 10, 64)
		yn, ye := strconv.ParseInt(ys[i], 10, 64)
		switch {
		case xe == nil && ye == nil:
			if c := cmp.Compare(xn, yn); c != 0 {
				return c
			}
		case xe == nil:
			return -1
		case ye == nil:
			return 1
		default:
			if c := strings.Compare(xs[i], ys[i]); c != 0 {
				return c
			}
		}
	}
	return cmp.Or(cmp.Compare(len(xs), len(ys)), strings.Compare(a, b))
}

// ---- locks -----------------------------------------------------------------------------------------

// psNeed is one requirement of a lock: a Go file by its h1, or a Python release by the SHA-256 of any of its files.
type psNeed struct {
	eco, name, version string
	kind               string   // go: zip or mod
	h1                 string   // go
	hashes             []string // pypi: hex SHA-256
	marker             string   // pypi: an environment marker
	line               int
}

func (n *psNeed) String() string {
	if n.eco == "go" {
		return fmt.Sprintf("go %s %s %s", n.name, n.version, n.kind)
	}
	return fmt.Sprintf("pypi %s %s", n.name, n.version)
}

func psLockNameOK(n string) bool {
	if n == "" || len(n) > 128 || n[0] == '.' || n[0] == '-' {
		return false
	}
	for _, r := range n {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("._-", r)) {
			return false
		}
	}
	return true
}

// psParseLock reads go.sum, or a requirements file in pip's hash-checking form. eco "" decides by the content.
func psParseLock(data []byte, eco string) (string, []psNeed, int, error) {
	if len(data) > psLockMax {
		return "", nil, 0, psErr("a lock of %d bytes", len(data))
	}
	if !utf8.Valid(data) {
		return "", nil, 0, psErr("a lock that is not UTF-8")
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	if eco == "" {
		eco = "go"
		for _, l := range lines {
			f := strings.Fields(l)
			if len(f) > 0 && (len(f) != 3 || !strings.HasPrefix(f[2], "h1:")) {
				eco = "pypi"
				break
			}
		}
	}
	var out []psNeed
	entries := 0
	switch eco {
	case "go":
		seen := map[string]string{}
		for i, l := range lines {
			f := strings.Fields(l)
			if len(f) == 0 {
				continue
			}
			if len(f) != 3 || !strings.HasPrefix(f[2], "h1:") {
				return "", nil, 0, psErr("go.sum line %d is not PATH VERSION[/go.mod] h1:HASH", i+1)
			}
			n := psNeed{eco: "go", name: f[0], version: f[1], kind: "zip", h1: f[2], line: i + 1}
			if v, ok := strings.CutSuffix(n.version, "/go.mod"); ok {
				n.version, n.kind = v, "mod"
			}
			if err := psCheckName("go", n.name, n.version); err != nil {
				return "", nil, 0, psErr("go.sum line %d: %q %q is no module version", i+1, n.name, n.version)
			}
			k := n.String()
			if h, ok := seen[k]; ok && h != n.h1 {
				return "", nil, 0, psErr("go.sum names %s with two hashes", k)
			} else if !ok {
				seen[k] = n.h1
				out = append(out, n)
			}
			entries++
		}
	case "pypi":
		var joined []string
		var at []int
		cont := ""
		for i, l := range lines {
			if i := strings.Index(l, " #"); i >= 0 {
				l = l[:i]
			}
			if strings.HasPrefix(strings.TrimSpace(l), "#") {
				l = ""
			}
			l = strings.TrimSpace(l)
			if s, ok := strings.CutSuffix(l, "\\"); ok {
				if cont == "" {
					at = append(at, i+1)
				}
				cont += s + " "
				continue
			}
			if cont != "" {
				joined, cont = append(joined, cont+l), ""
				continue
			}
			if l != "" {
				joined, at = append(joined, l), append(at, i+1)
			}
		}
		if cont != "" {
			joined = append(joined, cont)
		}
		seen := map[string]bool{}
		for k, l := range joined {
			if strings.HasPrefix(l, "-") {
				opt, _, _ := strings.Cut(strings.Fields(l)[0], "=")
				switch opt {
				case "-r", "--requirement", "-c", "--constraint", "-e", "--editable":
					return "", nil, 0, psErr("requirements line %d: %s: a lock is one file of pinned requirements", at[k], opt)
				}
				continue // index options and the like: where a client looks, not what it needs
			}
			n := psNeed{eco: "pypi", line: at[k]}
			var spec []string
			for _, t := range strings.Fields(l) {
				if h, ok := strings.CutPrefix(t, "--hash="); ok {
					hx, ok := strings.CutPrefix(h, "sha256:")
					if !ok || len(hx) != 64 {
						return "", nil, 0, psErr("requirements line %d: hashes are sha256:HEX", n.line)
					}
					n.hashes = append(n.hashes, strings.ToLower(hx))
				} else {
					spec = append(spec, t)
				}
			}
			req := strings.Join(spec, " ")
			if a, m, ok := strings.Cut(req, ";"); ok {
				req, n.marker = a, strings.TrimSpace(m)
			}
			req = strings.ReplaceAll(req, " ", "")
			name, ver, ok := strings.Cut(req, "===")
			if !ok {
				name, ver, ok = strings.Cut(req, "==")
			}
			if i := strings.IndexByte(name, '['); i >= 0 && strings.HasSuffix(name, "]") {
				name = name[:i]
			}
			n.name, n.version = psPyNormalize(name), ver
			if !ok || len(n.hashes) == 0 || strings.ContainsAny(ver, "*,<>!~ ") || !psPyNameOK(n.name) || !psPyVersionOK(ver) {
				return "", nil, 0, psErr("requirements line %d: a lock pins NAME==VERSION with --hash=sha256:...", n.line)
			}
			if seen[n.String()+n.marker] {
				continue
			}
			seen[n.String()+n.marker] = true
			out = append(out, n)
			entries++
		}
	default:
		return "", nil, 0, psErr("no lock of ecosystem %q", eco)
	}
	return eco, out, entries, nil
}

// psClosure checks locks against members: the paths each needs, what is under markers, what is missing.
func psClosure(members map[string]*PackageMember, needs []psNeed) (paths, conditional, missing []string, err error) {
	byName := map[string][]*PackageMember{}
	for _, m := range members {
		if m.Ecosystem == "pypi" {
			byName[m.Name] = append(byName[m.Name], m)
		}
	}
	got := map[string]bool{}
	for i := range needs {
		n := &needs[i]
		switch n.eco {
		case "go":
			m := members["go "+n.name+" "+n.version]
			var f *PackageFile
			if m != nil {
				f = m.file(n.kind)
			}
			if f == nil {
				missing = append(missing, n.String())
				continue
			}
			if f.H1 != n.h1 {
				return nil, nil, nil, psConflict("%s has %s, the lock (line %d) says %s", n, f.H1, n.line, n.h1)
			}
			got[f.Path] = true
		case "pypi":
			found, other := false, ""
			for _, m := range byName[n.name] {
				if !psPyVersionEq(m.Version, n.version) {
					continue
				}
				for _, f := range m.Files {
					if f.Kind != "wheel" && f.Kind != "sdist" {
						continue
					}
					if slices.Contains(n.hashes, f.SHA256) {
						got[f.Path], found = true, true
					} else {
						other = f.Path
					}
				}
			}
			switch {
			case found:
			case other != "" && n.marker == "":
				missing = append(missing, n.String()+": no file with a hash of the lock (line "+strconv.Itoa(n.line)+")")
			case n.marker != "":
				conditional = append(conditional, n.String()+"; "+n.marker)
			default:
				missing = append(missing, n.String())
			}
		}
	}
	return slices.Sorted(maps.Keys(got)), conditional, missing, nil
}

// ---- sources ------------------------------------------------------------------------------------------

// psItem is a file of a source that is a package's.
type psItem struct {
	eco, name, version, kind string
	rel                      string // below the source
	size                     int64
	src                      int
	rd                       *FileTreeReader
	rpath                    string
	host                     string
	// what reading it found
	sha256, h1 string
	meta       []byte
	info       psPyMetaInfo
	gomod      []byte
	time       string
	same       bool // the base's file of this path has the same bytes, found without reading
	fsys       psFS // instead of rd or host
}

func (it *psItem) key() string { return it.eco + " " + it.name + " " + it.version }

func (it *psItem) open() (io.ReaderAt, func(), error) {
	if it.fsys != nil {
		ra, _, done, err := it.fsys.open(it.rel)
		return ra, done, err
	}
	if it.rd != nil {
		f, err := it.rd.Open(it.rpath)
		if err != nil {
			return nil, nil, err
		}
		return f, func() {}, nil
	}
	f, err := os.Open(it.host)
	if err != nil {
		return nil, nil, err
	}
	return f, func() { f.Close() }, nil
}

// psClassify says which package's file a path below a source is: Go's proxy layout (also below cache/download/, as GOMODCACHE
// has it, or below go/, as a set has it), or a wheel or source distribution by its name anywhere.
func psClassify(rel string) (eco, name, version, kind string, ok bool) {
	r := strings.TrimPrefix(strings.TrimPrefix(rel, "cache/download/"), psGoDir)
	if i := strings.Index(r, "/@v/"); i > 0 && !strings.HasPrefix(r, "sumdb/") {
		esc, file := r[:i], r[i+4:]
		ext := path.Ext(file)
		if strings.Contains(file, "/") || ext != ".mod" && ext != ".zip" && ext != ".info" {
			return "", "", "", "", false
		}
		mod, ok1 := psGoUnescape(esc)
		ver, ok2 := psGoUnescape(strings.TrimSuffix(file, ext))
		if !ok1 || !ok2 || psCheckName("go", mod, ver) != nil {
			return "", "", "", "", false
		}
		return "go", mod, ver, ext[1:], true
	}
	n, v, k, ok := psPyFileName(path.Base(rel))
	if !ok {
		return "", "", "", "", false
	}
	return "pypi", psPyNormalize(n), v, k, true
}

// psScan lists the package files of a source.
func (s *Store) psScan(i int, src PackageSource, hostDirs bool) (items []*psItem, rd *FileTreeReader, ref PackageSource, ignored int, err error) {
	ref = src
	add := func(rel string, size int64) *psItem {
		eco, name, version, kind, ok := psClassify(rel)
		if !ok {
			ignored++
			return nil
		}
		if size > psFileMax {
			err = cmp.Or(err, psErr("%s has %d bytes", rel, size))
			return nil
		}
		it := &psItem{eco: eco, name: name, version: version, kind: kind, rel: rel, size: size, src: i}
		items = append(items, it)
		return it
	}
	switch {
	case src.Dir != "" && src.Tree == "":
		if !hostDirs {
			return nil, nil, ref, 0, psErr("a server reads no directories of its host: give a tree")
		}
		root, err2 := filepath.Abs(src.Dir)
		if err2 != nil {
			return nil, nil, ref, 0, err2
		}
		ref.Dir = root
		err2 = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.Type().IsRegular() {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(root, p)
			if it := add(filepath.ToSlash(rel), info.Size()); it != nil {
				it.host = p
			}
			return nil
		})
		if err2 != nil {
			return nil, nil, ref, 0, err2
		}
	case src.Tree != "" && src.Dir == "":
		if rd, err = s.FileTreeOpenReader(src.Tree, src.Generation); err != nil {
			return nil, nil, ref, 0, err
		}
		ref.Generation, ref.Commitment = rd.root.Gen, hex.EncodeToString(rd.root.commit[:])
		if src.Commitment != "" && src.Commitment != ref.Commitment {
			rd.Close()
			return nil, nil, ref, 0, fmt.Errorf("%w: %s has another commitment", errVolumeConflict, src)
		}
		ref.Prefix = strings.Trim(src.Prefix, "/")
		err = rd.Walk(ref.Prefix, func(fi FileTreeInfo) error {
			if fi.Type == 0 && !fi.special() {
				if it := add(fi.Path, fi.Size); it != nil {
					it.rd, it.rpath = rd, treeJoin(ref.Prefix, fi.Path)
				}
			}
			return nil
		})
		if err != nil {
			rd.Close()
			return nil, nil, ref, 0, err
		}
	default:
		return nil, nil, ref, 0, psErr("a source is a tree or a host directory")
	}
	slices.SortFunc(items, func(a, b *psItem) int { return strings.Compare(a.rel, b.rel) })
	return items, rd, ref, ignored, err
}

// hash reads an item for its SHA-256 alone.
func (it *psItem) hash() error {
	ra, done, err := it.open()
	if err != nil {
		return err
	}
	defer done()
	h := sha256.New()
	if n, err := io.Copy(h, io.NewSectionReader(ra, 0, it.size)); err != nil {
		return err
	} else if n != it.size {
		return psConflict("%s changed while it was read", it.rel)
	}
	it.sha256 = hex.EncodeToString(h.Sum(nil))
	return nil
}

// read reads an item whole: its SHA-256 and what its kind says of it.
func (it *psItem) read() error {
	ra, done, err := it.open()
	if err != nil {
		return err
	}
	defer done()
	h := sha256.New()
	if n, err := io.Copy(h, io.NewSectionReader(ra, 0, it.size)); err != nil {
		return err
	} else if n != it.size {
		return psConflict("%s changed while it was read", it.rel)
	}
	it.sha256 = hex.EncodeToString(h.Sum(nil))
	switch it.kind {
	case "zip":
		it.h1, err = psGoZipCheck(ra, it.size, it.name, it.version)
	case "mod":
		if it.size > psGoModMax {
			return psConflict("go %s %s: go.mod of %d bytes", it.name, it.version, it.size)
		}
		b := make([]byte, it.size)
		if _, err := ra.ReadAt(b, 0); err != nil && err != io.EOF {
			return err
		}
		if mod, _ := psGoModInfo(b); mod != it.name {
			return psConflict("go %s %s: its go.mod says module %q", it.name, it.version, mod)
		}
		it.h1, it.gomod = psGoModHash(b), b
	case "info":
		if it.size > psGoInfoMax {
			return psConflict("go %s %s: .info of %d bytes", it.name, it.version, it.size)
		}
		b := make([]byte, it.size)
		if _, err := ra.ReadAt(b, 0); err != nil && err != io.EOF {
			return err
		}
		var info struct{ Version, Time string }
		if err := json.Unmarshal(b, &info); err != nil || info.Version != it.version {
			return psConflict("go %s %s: .info is not of this version", it.name, it.version)
		}
		it.time = info.Time
	case "wheel", "sdist":
		b, err := psPyMeta(ra, it.size, it.kind, it.rel)
		if err != nil {
			return err
		}
		mi, err := psPyMetaParse(b)
		if err != nil || psPyNormalize(mi.name) != it.name || !psPyVersionEq(mi.version, it.version) {
			return psConflict("pypi %s: its metadata names %q %q", path.Base(it.rel), mi.name, mi.version)
		}
		it.info = mi
		if it.kind == "wheel" {
			it.meta = b
		}
	}
	return err
}

// psEach runs fn for every item, a few at a time; the first error stops it.
func psEach(ctx context.Context, items []*psItem, fn func(*psItem) error) error {
	var mu sync.Mutex
	var first error
	next := 0
	var wg sync.WaitGroup
	for range min(len(items), max(1, runtime.GOMAXPROCS(0))) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				mu.Lock()
				if first != nil || next == len(items) {
					mu.Unlock()
					return
				}
				it := items[next]
				next++
				mu.Unlock()
				err := ctx.Err()
				if err == nil {
					err = fn(it)
				}
				if err != nil {
					mu.Lock()
					first = cmp.Or(first, err)
					mu.Unlock()
				}
			}
		}()
	}
	wg.Wait()
	return first
}

// ---- generations ------------------------------------------------------------------------------------

var errNoSuchPackageSet = fmt.Errorf("%w: no such package set", errNoSuchFileTree)

// psGen is an open generation of a set.
type psGen struct {
	rd   *FileTreeReader
	head *PackageSetHead
	raw  []byte
}

func (g *psGen) close() { g.rd.Close() }

func (s *Store) psOpen(tree string, gen uint64) (*psGen, error) {
	rd, err := s.FileTreeOpenReader(tree, gen)
	if err != nil {
		return nil, err
	}
	g := &psGen{rd: rd}
	if g.raw, err = treeReadAll(rd, psHeadFile, psHeadMax); errors.Is(err, fs.ErrNotExist) {
		err = fmt.Errorf("%w: %s@%d has no %s", errNoSuchPackageSet, tree, rd.root.Gen, psHeadFile)
	}
	if err == nil {
		g.head, err = parsePackageHead(g.raw)
	}
	if err != nil {
		rd.Close()
		return nil, err
	}
	return g, nil
}

// ---- files that follow from the head --------------------------------------------------------------

// psDerived gives the files a generation holds because of its members: Go's version lists and the simple repository pages.
func psDerived(members []PackageMember) map[string][]byte {
	out := map[string][]byte{}
	goVers := map[string][]string{}
	py := map[string][]*PackageMember{}
	for i := range members {
		m := &members[i]
		switch m.Ecosystem {
		case "go":
			goVers[m.Name] = append(goVers[m.Name], m.Version)
		case "pypi":
			py[m.Name] = append(py[m.Name], m)
		}
	}
	for mod, vs := range goVers {
		slices.SortFunc(vs, psSemverCmp)
		out[psGoDir+psGoEscape(mod)+"/@v/list"] = []byte(strings.Join(vs, "\n") + "\n")
	}
	if len(py) > 0 {
		var b bytes.Buffer
		b.WriteString("<!DOCTYPE html>\n<html><head><meta name=\"pypi:repository-version\" content=\"1.1\"><title>Simple index</title></head><body>\n")
		for _, n := range slices.Sorted(maps.Keys(py)) {
			fmt.Fprintf(&b, "<a href=\"%s/\">%s</a><br>\n", n, n)
		}
		b.WriteString("</body></html>\n")
		out[psPySimple+"index.html"] = b.Bytes()
	}
	for n, ms := range py {
		out[psPySimple+n+"/index.html"] = psPyPage(n, ms, "../../files/")
	}
	return out
}

// psPyFileEntry is a distribution with its metadata file, if it has one.
type psPyFileEntry struct {
	f    *PackageFile
	meta *PackageFile
}

func psPyEntries(ms []*PackageMember) []psPyFileEntry {
	var l []psPyFileEntry
	for _, m := range ms {
		metas := map[string]*PackageFile{}
		for i := range m.Files {
			if f := &m.Files[i]; f.Kind == "metadata" {
				metas[f.Of] = f
			}
		}
		for i := range m.Files {
			if f := &m.Files[i]; f.Kind == "wheel" || f.Kind == "sdist" {
				l = append(l, psPyFileEntry{f, metas[f.Path]})
			}
		}
	}
	slices.SortFunc(l, func(a, b psPyFileEntry) int { return strings.Compare(path.Base(a.f.Path), path.Base(b.f.Path)) })
	return l
}

// psPyPage is a project's page of PEP 503 (repository version 1.1): links with the file's hash, Requires-Python and the hash of
// its metadata (PEP 658, under both of PEP 714's names).
func psPyPage(name string, ms []*PackageMember, files string) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "<!DOCTYPE html>\n<html><head><meta name=\"pypi:repository-version\" content=\"1.1\"><title>Links for %s</title></head><body>\n<h1>Links for %s</h1>\n", name, name)
	for _, e := range psPyEntries(ms) {
		base := path.Base(e.f.Path)
		fmt.Fprintf(&b, "<a href=\"%s%s#sha256=%s\"", files, url.PathEscape(base), e.f.SHA256)
		if e.f.RequiresPython != "" {
			fmt.Fprintf(&b, " data-requires-python=\"%s\"", html.EscapeString(e.f.RequiresPython))
		}
		if e.meta != nil {
			fmt.Fprintf(&b, " data-dist-info-metadata=\"sha256=%s\" data-core-metadata=\"sha256=%s\"", e.meta.SHA256, e.meta.SHA256)
		}
		fmt.Fprintf(&b, ">%s</a><br>\n", html.EscapeString(base))
	}
	b.WriteString("</body></html>\n")
	return b.Bytes()
}

// psPyJSON is a project's page of PEP 691.
func psPyJSON(name string, ms []*PackageMember, files string) []byte {
	type file struct {
		Filename       string            `json:"filename"`
		URL            string            `json:"url"`
		Hashes         map[string]string `json:"hashes"`
		RequiresPython string            `json:"requires-python,omitempty"`
		CoreMetadata   any               `json:"core-metadata"`
		DistInfo       any               `json:"dist-info-metadata"`
		Size           int64             `json:"size"`
		Yanked         bool              `json:"yanked"`
	}
	page := struct {
		Meta     map[string]string `json:"meta"`
		Name     string            `json:"name"`
		Files    []file            `json:"files"`
		Versions []string          `json:"versions"`
	}{Meta: map[string]string{"api-version": "1.1"}, Name: name, Files: []file{}}
	for _, m := range ms {
		page.Versions = append(page.Versions, m.Version)
	}
	slices.Sort(page.Versions)
	for _, e := range psPyEntries(ms) {
		base := path.Base(e.f.Path)
		f := file{Filename: base, URL: files + url.PathEscape(base), Hashes: map[string]string{"sha256": e.f.SHA256}, RequiresPython: e.f.RequiresPython,
			CoreMetadata: false, DistInfo: false, Size: e.f.Size}
		if e.meta != nil {
			f.CoreMetadata = map[string]string{"sha256": e.meta.SHA256}
			f.DistInfo = f.CoreMetadata
		}
		page.Files = append(page.Files, f)
	}
	b, _ := json.Marshal(page)
	return b
}

// psStatement is the in-toto Statement of a generation: its files and locks as subjects, what was and was not checked.
func psStatement(tree string, h *PackageSetHead) []byte {
	type subject struct {
		Name   string            `json:"name"`
		Digest map[string]string `json:"digest"`
	}
	st := struct {
		Type          string    `json:"_type"`
		Subject       []subject `json:"subject"`
		PredicateType string    `json:"predicateType"`
		Predicate     any       `json:"predicate"`
	}{Type: psStatementType, PredicateType: psPredicateType, Subject: []subject{}}
	for i := range h.Content {
		for _, f := range h.Content[i].Files {
			st.Subject = append(st.Subject, subject{f.Path, map[string]string{"sha256": f.SHA256}})
		}
	}
	type lock struct {
		Name    string `json:"name"`
		SHA256  string `json:"sha256"`
		Entries int    `json:"entries"`
	}
	var locks []lock
	for _, l := range h.Locks {
		st.Subject = append(st.Subject, subject{l.Path, map[string]string{"sha256": l.SHA256}})
		locks = append(locks, lock{l.Name, l.SHA256, l.Entries})
	}
	slices.SortFunc(st.Subject, func(a, b subject) int { return strings.Compare(a.Name, b.Name) })
	st.Predicate = struct {
		Set        string            `json:"set"`
		Root       string            `json:"root"`
		Members    int               `json:"members"`
		Locks      []lock            `json:"locks"`
		Sources    []PackageSource   `json:"sources,omitempty"`
		Parents    []PackageSetRef   `json:"parents,omitempty"`
		Derivation map[string]string `json:"derivation,omitempty"`
		Checked    []string          `json:"checked"`
		NotChecked []string          `json:"not_checked"`
		Signed     bool              `json:"signed"`
	}{tree, h.Root, h.Members, locks, h.Sources, h.Parents, h.Derivation, h.Checked, h.NotChecked, false}
	b, _ := json.MarshalIndent(st, "", " ")
	return append(b, '\n')
}

// ---- builds ------------------------------------------------------------------------------------------

// PackageLockIn is a lock given to a build.
type PackageLockIn struct {
	Name      string `json:"name"`
	Ecosystem string `json:"ecosystem,omitempty"` // go or pypi; none: by the content
	Data      []byte `json:"data"`
}

// PackagesBuild asks for the next generation of a set: its head with what the sources add and the requests remove.
type PackagesBuild struct {
	Version    int               `json:"packages_version"`
	Tree       string            `json:"tree"`
	Create     bool              `json:"create,omitempty"` // the tree must be new
	Expect     uint64            `json:"expect,omitempty"` // refuse unless the head is this generation
	Fresh      bool              `json:"fresh,omitempty"`  // start from no members and locks
	Sources    []PackageSource   `json:"sources,omitempty"`
	Locks      []PackageLockIn   `json:"locks,omitempty"`
	Unlock     []string          `json:"unlock,omitempty"`      // names of locks to drop
	Remove     []string          `json:"remove,omitempty"`      // members to drop, ECOSYSTEM:NAME@VERSION
	Only       bool              `json:"only_locked,omitempty"` // take from the sources only files a lock names (and .info of their versions)
	Prune      bool              `json:"prune,omitempty"`       // drop members whose files no lock names
	Parents    []PackageSetRef   `json:"parents,omitempty"`     // declared
	Derivation map[string]string `json:"derivation,omitempty"`
	DryRun     bool              `json:"plan,omitempty"`

	hostDirs bool // sources may be directories of this host: the command runs where the store is
}

// PackagesBuilt is the answer.
type PackagesBuilt struct {
	Status      string   `json:"status"` // planned, committed, unchanged, incomplete
	Tree        string   `json:"tree"`
	Generation  uint64   `json:"generation,omitempty"`
	Base        uint64   `json:"base,omitempty"`
	Commitment  string   `json:"commitment,omitempty"`
	Root        string   `json:"root"`
	Members     int      `json:"members"`
	Files       int      `json:"files"`
	Bytes       int64    `json:"bytes"`
	Locks       int      `json:"locks"`
	Added       int      `json:"members_added"`
	Extended    int      `json:"members_extended,omitempty"` // that had some of their files and got others
	Removed     int      `json:"members_removed"`
	Same        int      `json:"files_same"`              // files of the sources the head had already
	Unread      int      `json:"files_same_unread"`       // ... known so by their extents, without being read
	Read        int      `json:"files_read"`              // files of the sources read and checked
	ReadBytes   int64    `json:"bytes_read"`              //
	Taken       int      `json:"files_taken"`             // new in the generation
	TakenBytes  int64    `json:"bytes_taken"`             //
	Skipped     int      `json:"files_skipped,omitempty"` // of packages, left out by only_locked
	Ignored     int      `json:"files_ignored"`           // of the sources, no package's
	Written     int64    `json:"bytes_written"`           // of the head, locks, statement and pages
	Missing     []string `json:"missing,omitempty"`
	Conditional []string `json:"conditional,omitempty"`
}

// psHostReader reads a host file for a put, and fails at its end unless the bytes are those that were checked.
type psHostReader struct {
	path, want string
	f          *os.File
	h          hashWriter
}

type hashWriter interface {
	io.Writer
	Sum([]byte) []byte
}

func (r *psHostReader) Read(p []byte) (int, error) {
	if r.f == nil {
		f, err := os.Open(r.path)
		if err != nil {
			return 0, err
		}
		r.f, r.h = f, sha256.New()
	}
	n, err := r.f.Read(p)
	r.h.Write(p[:n])
	if err == io.EOF {
		r.f.Close()
		if hex.EncodeToString(r.h.Sum(nil)) != r.want {
			return n, psConflict("%s changed after it was checked", r.path)
		}
	}
	return n, err
}

func psParseMemberRef(x string) (eco, name, version string, err error) {
	eco, rest, ok := strings.Cut(x, ":")
	i := strings.LastIndexByte(rest, '@')
	if !ok || i <= 0 {
		return "", "", "", psErr("%q is not go:MODULE@VERSION or pypi:PROJECT@VERSION", x)
	}
	name, version = rest[:i], rest[i+1:]
	if eco == "pypi" {
		name = psPyNormalize(name)
	}
	return eco, name, version, psCheckName(eco, name, version)
}

func (it *psItem) target() string {
	if it.eco == "go" {
		return psFilePath(&PackageMember{Ecosystem: "go", Name: it.name, Version: it.version}, PackageFile{Kind: it.kind})
	}
	return psPyFiles + path.Base(it.rel)
}

// PackagesBuild makes the next generation of a set, or changes nothing.
func (s *Store) PackagesBuild(ctx context.Context, q PackagesBuild) (res *PackagesBuilt, err error) {
	if q.Version != packagesAPI {
		return nil, psErr("version %d of package builds is not known; this server speaks %d", q.Version, packagesAPI)
	}
	if !validSnapshotUUID(q.Tree) {
		return nil, psErr("%q is no tree ID", q.Tree)
	}
	if len(q.Sources) > psSourcesMax || len(q.Locks) > psSourcesMax {
		return nil, psErr("at most %d sources and %d locks", psSourcesMax, psSourcesMax)
	}
	res = &PackagesBuilt{Tree: q.Tree, Status: "planned"}
	members := map[string]*PackageMember{}
	locks := map[string][]byte{}
	lockEco := map[string]string{}
	var base *psGen
	var head *FileTreeRoot
	exists := s.treeExists(q.Tree)
	if exists {
		if q.Create {
			return nil, fmt.Errorf("%w: tree %s exists", errVolumeConflict, q.Tree)
		}
		g, err := s.psOpen(q.Tree, 0)
		switch {
		case err == nil:
			base, head = g, g.rd.root
			defer g.close()
		case errors.Is(err, errNoSuchPackageSet):
			rd, err := s.FileTreeOpenReader(q.Tree, 0)
			if err != nil {
				return nil, err
			}
			l, err := rd.ReadDir("")
			head = rd.root
			rd.Close()
			if err != nil || len(l) > 0 {
				return nil, psConflict("tree %s holds files and is no package set", q.Tree)
			}
		default:
			return nil, err
		}
		if q.Expect != 0 && head.Gen != q.Expect {
			return nil, fmt.Errorf("%w: the head is %d, not %d", errVolumeConflict, head.Gen, q.Expect)
		}
	}
	if base != nil {
		res.Base = base.rd.root.Gen
		if !q.Fresh {
			for i := range base.head.Content {
				m := base.head.Content[i]
				m.Files = slices.Clone(m.Files)
				members[m.key()] = &m
			}
			for _, l := range base.head.Locks {
				b, err := treeReadAll(base.rd, l.Path, psLockMax)
				if err != nil {
					return nil, fmt.Errorf("lock %s of the base: %w", l.Name, err)
				}
				locks[l.Name], lockEco[l.Name] = b, l.Ecosystem
			}
		}
	}
	for _, x := range q.Remove {
		eco, name, version, err := psParseMemberRef(x)
		if err != nil {
			return nil, err
		}
		k := eco + " " + name + " " + version
		if members[k] == nil {
			return nil, psConflict("%s is not in the set", x)
		}
		delete(members, k)
	}
	for _, n := range q.Unlock {
		if _, ok := locks[n]; !ok {
			return nil, psConflict("the set has no lock %q", n)
		}
		delete(locks, n)
	}
	for _, l := range q.Locks {
		if !psLockNameOK(l.Name) {
			return nil, psErr("%q is no lock name: letters, digits, dot, dash and underscore", l.Name)
		}
		locks[l.Name], lockEco[l.Name] = l.Data, l.Ecosystem
	}
	needs := map[string][]psNeed{}
	for n, data := range locks {
		eco, l, _, err := psParseLock(data, lockEco[n])
		if err != nil {
			return nil, fmt.Errorf("lock %s: %w", n, err)
		}
		lockEco[n], needs[n] = eco, l
	}
	// The sources.
	var items []*psItem
	var refs []PackageSource
	for i, src := range q.Sources {
		l, rd, ref, ign, err := s.psScan(i, src, q.hostDirs)
		if rd != nil {
			defer rd.Close()
		}
		if err != nil {
			return nil, fmt.Errorf("source %s: %w", src, err)
		}
		res.Ignored += ign
		items, refs = append(items, l...), append(refs, ref)
	}
	if q.Only && len(needs) > 0 {
		goNeed, pyNeed := map[string]bool{}, map[string]bool{}
		for _, l := range needs {
			for _, n := range l {
				if n.eco == "go" {
					goNeed[n.name+" "+n.version+" "+n.kind] = true
					goNeed[n.name+" "+n.version+" info"] = true
				} else {
					pyNeed[n.name] = true
				}
			}
		}
		kept := items[:0]
		for _, it := range items {
			if it.eco == "go" && goNeed[it.name+" "+it.version+" "+it.kind] || it.eco == "pypi" && pyNeed[it.name] {
				kept = append(kept, it)
			} else {
				res.Skipped++
			}
		}
		items = kept
	}
	// What the base has by the same extents need not be read.
	byTarget := map[string]*PackageFile{}
	for _, m := range members {
		for i := range m.Files {
			byTarget[m.Files[i].Path] = &m.Files[i]
		}
	}
	var read []*psItem
	for _, it := range items {
		if f := byTarget[it.target()]; f != nil && base != nil && it.rd != nil && f.Size == it.size {
			a, err1 := cpTreeVersion(it.rd, mustStat(it.rd, it.rpath))
			bi, err2 := base.rd.Stat(f.Path)
			if err1 == nil && err2 == nil {
				if b, err := cpTreeVersion(base.rd, bi); err == nil && a == b {
					it.same, it.sha256 = true, f.SHA256
					res.Unread++
					continue
				}
			}
		}
		read = append(read, it)
	}
	err = psEach(ctx, read, func(it *psItem) error {
		if f := byTarget[it.target()]; f != nil && f.Size == it.size { // the base's file, by its digest alone
			if err := it.hash(); err != nil || it.sha256 == f.SHA256 {
				return err
			}
		}
		return it.read()
	})
	if err != nil {
		return nil, err
	}
	for _, it := range read {
		res.Read, res.ReadBytes = res.Read+1, res.ReadBytes+it.size
	}
	if q.Only && len(needs) > 0 { // Python's files by hash
		hashes := map[string]bool{}
		for _, l := range needs {
			for _, n := range l {
				for _, h := range n.hashes {
					hashes[n.name+" "+h] = true
				}
			}
		}
		kept := items[:0]
		for _, it := range items {
			if it.eco == "go" || hashes[it.name+" "+it.sha256] {
				kept = append(kept, it)
			} else {
				res.Skipped++
			}
		}
		items = kept
	}
	// Into the members.
	var took []psTaken
	seen := map[string]*psItem{}
	extended := map[string]bool{}
	for _, it := range items {
		t := it.target()
		if o := seen[t]; o != nil {
			if o.sha256 != it.sha256 {
				return nil, psConflict("%s: sources %s and %s have other bytes for it", t, refs[o.src], refs[it.src])
			}
			continue
		}
		seen[t] = it
		if f := byTarget[t]; f != nil {
			if f.SHA256 != it.sha256 || f.Size != it.size {
				return nil, psConflict("%s: the set has other bytes for this version (sha256 %s), %s has %s", t, f.SHA256, refs[it.src], it.sha256)
			}
			res.Same++
			continue
		}
		m := members[it.key()]
		if m == nil {
			m = &PackageMember{Ecosystem: it.eco, Name: it.name, Version: it.version, From: refs[it.src].String()}
			members[it.key()] = m
		} else if base != nil && byTarget[m.Files[0].Path] != nil {
			extended[it.key()] = true
		}
		f := PackageFile{Path: t, Kind: it.kind, Size: it.size, SHA256: it.sha256, H1: it.h1, RequiresPython: it.info.requiresPython}
		m.Files = append(m.Files, f)
		byTarget[t] = &m.Files[len(m.Files)-1]
		took = append(took, psTaken{it, t})
		res.Taken, res.TakenBytes = res.Taken+1, res.TakenBytes+it.size
		switch it.kind {
		case "mod":
			if m.Requires == nil {
				_, m.Requires = psGoModInfo(it.gomod)
			}
		case "info":
			m.Time = it.time
		case "wheel":
			sum := sha256.Sum256(it.meta)
			m.Files = append(m.Files, PackageFile{Path: t + ".metadata", Kind: "metadata", Size: int64(len(it.meta)), SHA256: hex.EncodeToString(sum[:]), Of: t})
			if m.Requires == nil {
				m.Requires = it.info.requires
			}
		}
		for i := range m.Files { // appends move them
			byTarget[m.Files[i].Path] = &m.Files[i]
		}
	}
	if len(members) > psMembersMax {
		return nil, psErr("%d members; at most %d", len(members), psMembersMax)
	}
	// Closures.
	var lockList []PackageLock
	needed := map[string]bool{}
	for _, n := range slices.Sorted(maps.Keys(locks)) {
		paths, cond, missing, err := psClosure(members, needs[n])
		if err != nil {
			return nil, fmt.Errorf("lock %s: %w", n, err)
		}
		for _, m := range missing {
			res.Missing = append(res.Missing, n+": "+m)
		}
		for _, c := range cond {
			res.Conditional = append(res.Conditional, n+": "+c)
		}
		for _, p := range paths {
			needed[p] = true
		}
		sum := sha256.Sum256(locks[n])
		lockList = append(lockList, PackageLock{Name: n, Ecosystem: lockEco[n], Path: psLockDir + n, SHA256: hex.EncodeToString(sum[:]), Entries: len(needs[n]), Needs: paths, Conditional: cond})
	}
	if q.Prune {
		for k, m := range members {
			if !slices.ContainsFunc(m.Files, func(f PackageFile) bool { return needed[f.Path] }) {
				delete(members, k)
			}
		}
	}
	h := &PackageSetHead{Locks: lockList, Sources: refs, Derivation: q.Derivation}
	for _, m := range members {
		h.Content = append(h.Content, *m)
	}
	if base != nil {
		h.Parents = append(h.Parents, PackageSetRef{q.Tree, base.rd.root.Gen, base.head.Root, "base"})
	}
	for _, p := range q.Parents {
		g, err := s.psOpen(p.Tree, p.Generation)
		if err != nil {
			return nil, fmt.Errorf("parent %s@%d: %w", p.Tree, p.Generation, err)
		}
		root, gen := g.head.Root, g.rd.root.Gen
		g.close()
		if p.Root != "" && p.Root != root {
			return nil, fmt.Errorf("%w: parent %s@%d has root %s, not %s", errVolumeConflict, p.Tree, gen, root, p.Root)
		}
		h.Parents = append(h.Parents, PackageSetRef{p.Tree, gen, root, "declared"})
	}
	h.finish()
	res.Root, res.Members, res.Files, res.Bytes, res.Locks = h.Root, h.Members, h.Files, h.Bytes, len(h.Locks)
	inNew := map[string]bool{}
	for i := range h.Content {
		k := h.Content[i].key()
		inNew[k] = true
		if base == nil || q.Fresh || !slices.ContainsFunc(base.head.Content, func(m PackageMember) bool { return m.key() == k }) {
			res.Added++
		}
	}
	res.Extended = len(extended)
	if base != nil {
		for i := range base.head.Content {
			if !inNew[base.head.Content[i].key()] {
				res.Removed++
			}
		}
	}
	if len(res.Missing) > 0 {
		res.Status = "incomplete"
		if q.DryRun {
			return res, nil
		}
		return res, psConflict("the closure is not complete, %d missing: %s", len(res.Missing), strings.Join(res.Missing[:min(len(res.Missing), 20)], "; "))
	}
	if q.DryRun {
		return res, nil
	}
	ops := psOps(q.Tree, base, h, locks, took)
	for _, op := range ops {
		res.Written += int64(len(op.Data))
	}
	opt := FileTreeApplyOptions{Create: !exists}
	if head != nil {
		opt.Expect, opt.Commitment = head.Gen, head.commit
	}
	applied, err := s.FileTreeApply(q.Tree, opt, func(fn func(n int, op *FileTreeOp) error) error {
		for i := range ops {
			op := ops[i] // Apply changes some fields
			if op.File != "" {
				op.src, op.File = &psHostReader{path: op.File, want: op.SHA256}, ""
				op.SHA256 = ""
			}
			if err := fn(i+1, &op); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	res.Status, res.Generation, res.Commitment = applied.Status, applied.Root.Gen, hex.EncodeToString(applied.Root.commit[:])
	return res, nil
}

func mustStat(rd *FileTreeReader, p string) FileTreeInfo {
	i, _ := rd.Stat(p)
	return i
}

// psTaken is a file of a source that the generation takes.
type psTaken struct {
	it   *psItem
	path string
}

// psOps are the operations that make the generation of head out of base: removals, directories, files by reference or
// from the host, then what follows from the head.
func psOps(tree string, base *psGen, h *PackageSetHead, locks map[string][]byte, took []psTaken) []FileTreeOp {
	var removes, mkdirs, files []FileTreeOp
	dirs := map[string]bool{}
	dir := func(p string) {
		if d := path.Dir(p); d != "." {
			dirs[d] = true
		}
	}
	now := map[string]bool{}
	modules := map[string]bool{}
	for i := range h.Content {
		m := &h.Content[i]
		for _, f := range m.Files {
			now[f.Path] = true
		}
		if m.Ecosystem == "go" {
			modules[m.Name] = true
		}
	}
	derived := psDerived(h.Content)
	was := map[string][]byte{}
	if base != nil {
		was = psDerived(base.head.Content)
		gone := map[string]bool{}
		for i := range base.head.Content {
			m := &base.head.Content[i]
			for _, f := range m.Files {
				if !now[f.Path] {
					removes = append(removes, FileTreeOp{Op: "remove", Path: f.Path})
				}
			}
			if m.Ecosystem == "go" && !modules[m.Name] && !gone[m.Name] {
				gone[m.Name] = true
				removes = append(removes, FileTreeOp{Op: "remove", Path: psGoDir + psGoEscape(m.Name) + "/@v", All: true})
			}
		}
		for p := range was {
			if derived[p] == nil && !strings.HasSuffix(p, "/@v/list") { // a module's list goes with its @v
				removes = append(removes, FileTreeOp{Op: "remove", Path: p})
			}
		}
		for _, l := range base.head.Locks {
			if _, ok := locks[l.Name]; !ok {
				removes = append(removes, FileTreeOp{Op: "remove", Path: l.Path})
			}
		}
		// A removal below a directory that is removed whole is done by that one.
		removes = slices.DeleteFunc(removes, func(op FileTreeOp) bool {
			if i := strings.Index(op.Path, "/@v/"); i > 0 && !op.All {
				return gone[psGoModuleOfList(op.Path[:i]+"/@v/list")]
			}
			return false
		})
	}
	for _, t := range took {
		dir(t.path)
		if t.it.rd != nil {
			files = append(files, FileTreeOp{Op: "compose", Path: t.path, From: &ComposeSource{Tree: t.it.rd.root.Tree, Generation: t.it.rd.root.Gen, Path: t.it.rpath},
				SHA256: t.it.sha256, All: true, least: tableChunk})
		} else {
			files = append(files, FileTreeOp{Op: "put", Path: t.path, File: t.it.host, SHA256: t.it.sha256})
		}
		if t.it.kind == "wheel" {
			files = append(files, FileTreeOp{Op: "put", Path: t.path + ".metadata", Data: t.it.meta})
		}
	}
	for p, b := range derived {
		if !bytes.Equal(was[p], b) {
			dir(p)
			files = append(files, FileTreeOp{Op: "put", Path: p, Data: b})
		}
	}
	for _, l := range h.Locks {
		if base == nil || !slices.ContainsFunc(base.head.Locks, func(o PackageLock) bool { return o.Name == l.Name && o.SHA256 == l.SHA256 }) {
			dir(l.Path)
			files = append(files, FileTreeOp{Op: "put", Path: l.Path, Data: locks[l.Name]})
		}
	}
	dir(psStatementFile)
	files = append(files, FileTreeOp{Op: "put", Path: psStatementFile, Data: psStatement(tree, h)}, FileTreeOp{Op: "put", Path: psHeadFile, Data: h.encode()})
	for d := range dirs {
		mkdirs = append(mkdirs, FileTreeOp{Op: "mkdir", Path: d, All: true})
	}
	by := func(x, y FileTreeOp) int { return strings.Compare(x.Path, y.Path) }
	slices.SortFunc(removes, by)
	slices.SortFunc(mkdirs, by)
	slices.SortFunc(files[:len(files)-2], by)
	return append(append(removes, mkdirs...), files...)
}

// psGoModuleOfList is the module whose version list lies at p.
func psGoModuleOfList(p string) string {
	m, _ := psGoUnescape(strings.TrimSuffix(strings.TrimPrefix(p, psGoDir), "/@v/list"))
	return m
}

// ---- reading files back ----------------------------------------------------------------------------

// psFS is where the files of a generation are: a tree's generation, or an exported directory.
type psFS interface {
	open(p string) (io.ReaderAt, int64, func(), error)
}

type psTreeFS struct{ rd *FileTreeReader }

func (t psTreeFS) open(p string) (io.ReaderAt, int64, func(), error) {
	f, err := t.rd.Open(p)
	if err != nil {
		return nil, 0, nil, err
	}
	return f, f.Info.Size, func() {}, nil
}

type psDirFS struct{ dir string }

func (d psDirFS) open(p string) (io.ReaderAt, int64, func(), error) {
	f, err := os.Open(filepath.Join(d.dir, filepath.FromSlash(p)))
	if err != nil {
		return nil, 0, nil, err
	}
	i, err := f.Stat()
	if err == nil && !i.Mode().IsRegular() {
		err = fmt.Errorf("%s is not a regular file", p)
	}
	if err != nil {
		f.Close()
		return nil, 0, nil, err
	}
	return f, i.Size(), func() { f.Close() }, nil
}

func psReadAll(fsys psFS, p string, most int64) ([]byte, error) {
	ra, n, done, err := fsys.open(p)
	if err != nil {
		return nil, err
	}
	defer done()
	if n > most {
		return nil, psConflict("%s has %d bytes", p, n)
	}
	b := make([]byte, n)
	if _, err := ra.ReadAt(b, 0); err != nil && err != io.EOF {
		return nil, err
	}
	return b, nil
}

// PackagesVerified is the answer to a verification.
type PackagesVerified struct {
	OK      bool     `json:"ok"`
	Root    string   `json:"root"`
	Members int      `json:"members"`
	Files   int      `json:"files"`
	Bytes   int64    `json:"bytes"`
	Locks   int      `json:"locks"`
	Bad     []string `json:"bad,omitempty"`
	Micros  int64    `json:"micros"`
}

// psVerify reads every file a head names, and every file that follows from it, and compares.
func psVerify(ctx context.Context, fsys psFS, h *PackageSetHead, tree string) *PackagesVerified {
	t0 := time.Now()
	v := &PackagesVerified{OK: true, Root: h.Root, Members: h.Members, Files: h.Files, Bytes: h.Bytes, Locks: len(h.Locks)}
	var mu sync.Mutex
	bad := func(format string, a ...any) {
		mu.Lock()
		if len(v.Bad) < psListMax {
			v.Bad = append(v.Bad, fmt.Sprintf(format, a...))
		}
		v.OK = false
		mu.Unlock()
	}
	var items []*psItem
	want := map[*psItem]PackageFile{}
	metas := map[string]PackageFile{}
	for i := range h.Content {
		m := &h.Content[i]
		for _, f := range m.Files {
			if f.Kind == "metadata" {
				metas[f.Of] = f
				continue
			}
			it := &psItem{eco: m.Ecosystem, name: m.Name, version: m.Version, kind: f.Kind, rel: f.Path, size: f.Size, fsys: fsys}
			items = append(items, it)
			want[it] = f
		}
	}
	psEach(ctx, items, func(it *psItem) error {
		f := want[it]
		_, n, done, err := fsys.open(f.Path)
		if err != nil {
			bad("%s: %v", f.Path, err)
			return nil
		}
		done()
		if n != f.Size {
			bad("%s has %d bytes, the head says %d", f.Path, n, f.Size)
			return nil
		}
		if err := it.read(); err != nil {
			bad("%s: %v", f.Path, err)
			return nil
		}
		if it.sha256 != f.SHA256 || it.h1 != f.H1 {
			bad("%s: sha256 %s h1 %q, the head says %s %q", f.Path, it.sha256, it.h1, f.SHA256, f.H1)
		}
		if mf, ok := metas[f.Path]; f.Kind == "wheel" && ok {
			sum := sha256.Sum256(it.meta)
			b, err := psReadAll(fsys, mf.Path, psMetaMax)
			if err != nil || hex.EncodeToString(sum[:]) != mf.SHA256 || !bytes.Equal(b, it.meta) || int64(len(b)) != mf.Size {
				bad("%s is not the METADATA of %s", mf.Path, f.Path)
			}
		} else if f.Kind == "wheel" {
			bad("%s has no metadata file", f.Path)
		}
		return nil
	})
	for p, b := range psDerived(h.Content) {
		if got, err := psReadAll(fsys, p, psHeadMax); err != nil || !bytes.Equal(got, b) {
			bad("%s is not what the members give", p)
		}
	}
	members := map[string]*PackageMember{}
	for i := range h.Content {
		members[h.Content[i].key()] = &h.Content[i]
	}
	for _, l := range h.Locks {
		b, err := psReadAll(fsys, l.Path, psLockMax)
		if sum := sha256.Sum256(b); err != nil || hex.EncodeToString(sum[:]) != l.SHA256 {
			bad("lock %s: %s is not the lock the head names", l.Name, l.Path)
			continue
		}
		_, needs, _, err := psParseLock(b, l.Ecosystem)
		if err != nil {
			bad("lock %s: %v", l.Name, err)
			continue
		}
		paths, cond, missing, err := psClosure(members, needs)
		if err != nil || len(missing) > 0 || !slices.Equal(paths, l.Needs) || !slices.Equal(cond, l.Conditional) {
			bad("lock %s: the members do not hold its closure (%v; %d missing)", l.Name, err, len(missing))
		}
	}
	if st, err := psReadAll(fsys, psStatementFile, psHeadMax); err != nil {
		bad("%s: %v", psStatementFile, err)
	} else if !bytes.Equal(st, psStatement(tree, h)) {
		bad("%s is not the statement of this head", psStatementFile)
	}
	v.Micros = time.Since(t0).Microseconds()
	return v
}

// PackagesVerify checks a generation of a set against its head.
func (s *Store) PackagesVerify(ctx context.Context, tree string, gen uint64) (*PackagesVerified, error) {
	g, err := s.psOpen(tree, gen)
	if err != nil {
		return nil, err
	}
	defer g.close()
	return psVerify(ctx, psTreeFS{g.rd}, g.head, tree), nil
}

// psStatementSet reads which set a statement says it is of.
func psStatementSet(b []byte) string {
	var st struct {
		Predicate struct {
			Set string `json:"set"`
		} `json:"predicate"`
	}
	json.Unmarshal(b, &st)
	return st.Predicate.Set
}

// PackagesCheck verifies an exported directory: without a store, by the files alone.
func PackagesCheck(ctx context.Context, dir string) (*PackagesVerified, error) {
	fsys := psDirFS{dir}
	raw, err := psReadAll(fsys, psHeadFile, psHeadMax)
	if err != nil {
		return nil, err
	}
	h, err := parsePackageHead(raw)
	if err != nil {
		return nil, err
	}
	st, _ := psReadAll(fsys, psStatementFile, psHeadMax)
	return psVerify(ctx, fsys, h, psStatementSet(st)), nil
}

// ---- show, diff ------------------------------------------------------------------------------------

// PackagesShown is a head without its members' files.
type PackagesShown struct {
	Tree       string            `json:"tree"`
	Generation uint64            `json:"generation"`
	Commitment string            `json:"commitment"`
	Root       string            `json:"root"`
	Members    int               `json:"members"`
	Files      int               `json:"files"`
	Bytes      int64             `json:"bytes"`
	Ecosystems map[string]int    `json:"ecosystems"`
	Locks      []PackageLock     `json:"locks"`
	Sources    []PackageSource   `json:"sources,omitempty"`
	Parents    []PackageSetRef   `json:"parents,omitempty"`
	Derivation map[string]string `json:"derivation,omitempty"`
	Content    []string          `json:"content,omitempty"` // ECOSYSTEM NAME VERSION, with members=1
}

func (s *Store) PackagesShow(tree string, gen uint64, list bool) (*PackagesShown, error) {
	g, err := s.psOpen(tree, gen)
	if err != nil {
		return nil, err
	}
	defer g.close()
	h := g.head
	out := &PackagesShown{Tree: tree, Generation: g.rd.root.Gen, Commitment: hex.EncodeToString(g.rd.root.commit[:]), Root: h.Root, Members: h.Members, Files: h.Files,
		Bytes: h.Bytes, Ecosystems: map[string]int{}, Locks: h.Locks, Sources: h.Sources, Parents: h.Parents, Derivation: h.Derivation}
	for i := range out.Locks {
		out.Locks[i].Needs = nil
	}
	for i := range h.Content {
		out.Ecosystems[h.Content[i].Ecosystem]++
		if list {
			out.Content = append(out.Content, h.Content[i].key())
		}
	}
	return out, nil
}

// PackagesDiff is what changed between two generations, by member.
type PackagesDiff struct {
	From, To     PackageSetRef `json:"-"`
	Added        []string      `json:"added"`
	Removed      []string      `json:"removed"`
	Changed      []string      `json:"changed"` // files added to or removed from a member
	LocksAdded   []string      `json:"locks_added,omitempty"`
	LocksRemoved []string      `json:"locks_removed,omitempty"`
	LocksChanged []string      `json:"locks_changed,omitempty"`
	Bytes        int64         `json:"bytes_added"` // of files the second has and the first has not
}

func (s *Store) PackagesDiff(a, b PackageSetRef) (*PackagesDiff, error) {
	ga, err := s.psOpen(a.Tree, a.Generation)
	if err != nil {
		return nil, err
	}
	defer ga.close()
	gb, err := s.psOpen(b.Tree, b.Generation)
	if err != nil {
		return nil, err
	}
	defer gb.close()
	d := &PackagesDiff{Added: []string{}, Removed: []string{}, Changed: []string{}}
	index := func(h *PackageSetHead) (map[string]*PackageMember, map[string]string) {
		m, f := map[string]*PackageMember{}, map[string]string{}
		for i := range h.Content {
			m[h.Content[i].key()] = &h.Content[i]
			for _, x := range h.Content[i].Files {
				f[x.Path] = x.SHA256
			}
		}
		return m, f
	}
	ma, fa := index(ga.head)
	mb, fb := index(gb.head)
	for _, k := range slices.Sorted(maps.Keys(mb)) {
		switch o := ma[k]; {
		case o == nil:
			d.Added = append(d.Added, k)
		case !slices.EqualFunc(o.Files, mb[k].Files, func(x, y PackageFile) bool { return x.Path == y.Path && x.SHA256 == y.SHA256 }):
			d.Changed = append(d.Changed, k)
		}
	}
	for _, k := range slices.Sorted(maps.Keys(ma)) {
		if mb[k] == nil {
			d.Removed = append(d.Removed, k)
		}
	}
	for i := range gb.head.Content {
		for _, f := range gb.head.Content[i].Files {
			if fa[f.Path] != f.SHA256 {
				d.Bytes += f.Size
			}
		}
	}
	_ = fb
	la := map[string]string{}
	for _, l := range ga.head.Locks {
		la[l.Name] = l.SHA256
	}
	for _, l := range gb.head.Locks {
		switch o, ok := la[l.Name]; {
		case !ok:
			d.LocksAdded = append(d.LocksAdded, l.Name)
		case o != l.SHA256:
			d.LocksChanged = append(d.LocksChanged, l.Name)
		}
		delete(la, l.Name)
	}
	d.LocksRemoved = slices.Sorted(maps.Keys(la))
	return d, nil
}

// ---- selections and exports ---------------------------------------------------------------------------

// psSelect is the closure of one lock as a set of its own: the files the lock names, the .info of their Go versions and the
// metadata of their wheels, with the lock alone, and the generation it came from as its parent.
func psSelect(tree string, gen uint64, h *PackageSetHead, lock string) (*PackageSetHead, error) {
	if lock == "" {
		return h, nil
	}
	i := slices.IndexFunc(h.Locks, func(l PackageLock) bool { return l.Name == lock })
	if i < 0 {
		return nil, fmt.Errorf("%w: the set has no lock %q", errNoSuchPackageSet, lock)
	}
	l := h.Locks[i]
	need := map[string]bool{}
	for _, p := range l.Needs {
		need[p] = true
	}
	sel := &PackageSetHead{Locks: []PackageLock{l}, Parents: []PackageSetRef{{tree, gen, h.Root, "selected"}}}
	for _, m := range h.Content {
		var files []PackageFile
		for _, f := range m.Files {
			if need[f.Path] || f.Kind == "metadata" && need[f.Of] {
				files = append(files, f)
			}
		}
		if len(files) == 0 {
			continue
		}
		if f := m.file("info"); f != nil && !need[f.Path] && m.Ecosystem == "go" {
			files = append(files, *f)
		}
		m.Files = files
		sel.Content = append(sel.Content, m)
	}
	sel.finish()
	return sel, nil
}

// psExportFiles lists what a tar of a (selected) head holds, in order: the head first, then every file by path, each with its bytes
// if they follow from the head, or else to be read from the generation.
type psOut struct {
	path string
	data []byte
	f    *PackageFile
}

func psExportFiles(tree string, h *PackageSetHead, locks map[string][]byte) []psOut {
	var out []psOut
	for i := range h.Content {
		for k := range h.Content[i].Files {
			f := &h.Content[i].Files[k]
			out = append(out, psOut{path: f.Path, f: f})
		}
	}
	for p, b := range psDerived(h.Content) {
		out = append(out, psOut{path: p, data: b})
	}
	for _, l := range h.Locks {
		out = append(out, psOut{path: l.Path, data: locks[l.Name]})
	}
	out = append(out, psOut{path: psStatementFile, data: psStatement(tree, h)})
	slices.SortFunc(out, func(a, b psOut) int { return strings.Compare(a.path, b.path) })
	return append([]psOut{{path: psHeadFile, data: h.encode()}}, out...)
}

// psCopyChecked copies n bytes of r to w and fails, before the last of them is written, unless they have the SHA-256 want.
func psCopyChecked(w io.Writer, r io.Reader, n int64, want string) error {
	h := sha256.New()
	buf := make([]byte, 1<<20)
	var held []byte
	var got int64
	for {
		k, err := r.Read(buf)
		if k > 0 {
			if got += int64(k); got > n {
				return psConflict("more than %d bytes", n)
			}
			h.Write(buf[:k])
			if held != nil {
				if _, err := w.Write(held); err != nil {
					return err
				}
			}
			held = append(held[:0], buf[:k]...)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}
	if got != n || hex.EncodeToString(h.Sum(nil)) != want {
		return psConflict("%d bytes with sha256 %x, not %d with %s", got, h.Sum(nil), n, want)
	}
	if held != nil {
		_, err := w.Write(held)
		return err
	}
	return nil
}

// PackagesExport writes a tar of a generation, or of one lock's closure.
func (s *Store) PackagesExport(ctx context.Context, tree string, gen uint64, lock string, w io.Writer, started func()) error {
	g, err := s.psOpen(tree, gen)
	if err != nil {
		return err
	}
	defer g.close()
	h, err := psSelect(tree, g.rd.root.Gen, g.head, lock)
	if err != nil {
		return err
	}
	locks := map[string][]byte{}
	for _, l := range h.Locks {
		if locks[l.Name], err = treeReadAll(g.rd, l.Path, psLockMax); err != nil {
			return err
		}
	}
	if started != nil {
		started()
	}
	tw := tar.NewWriter(w)
	for _, o := range psExportFiles(tree, h, locks) {
		if err := ctx.Err(); err != nil {
			return err
		}
		size := int64(len(o.data))
		if o.f != nil {
			size = o.f.Size
		}
		if err := tw.WriteHeader(&tar.Header{Typeflag: tar.TypeReg, Name: o.path, Size: size, Mode: 0o644, ModTime: time.Unix(0, 0), Format: tar.FormatPAX}); err != nil {
			return err
		}
		if o.f == nil {
			if _, err := tw.Write(o.data); err != nil {
				return err
			}
			continue
		}
		f, err := g.rd.Open(o.path)
		if err != nil {
			return err
		}
		if err := psCopyChecked(tw, io.NewSectionReader(f, 0, f.Info.Size), o.f.Size, o.f.SHA256); err != nil {
			return fmt.Errorf("%s: %w", o.path, err)
		}
	}
	return tw.Close()
}

// psExtract writes a tar of PackagesExport into a new directory, each file checked against the head it begins with. Nothing is in
// out until all of it is.
func psExtract(r io.Reader, out string) (*PackageSetHead, error) {
	if _, err := os.Lstat(out); err == nil {
		return nil, fmt.Errorf("%s exists", out)
	}
	stage := out + ".partial"
	os.RemoveAll(stage)
	if err := os.MkdirAll(stage, 0o755); err != nil {
		return nil, err
	}
	fail := func(err error) (*PackageSetHead, error) {
		os.RemoveAll(stage)
		return nil, err
	}
	tr := tar.NewReader(r)
	var h *PackageSetHead
	sums := map[string]*PackageFile{}
	var derived map[string][]byte
	seen := map[string]bool{}
	for {
		hd, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fail(err)
		}
		p := hd.Name
		if hd.Typeflag != tar.TypeReg || p != path.Clean(p) || path.IsAbs(p) || strings.HasPrefix(p, "../") || p == ".." || seen[p] || strings.Contains(p, "\\") {
			return fail(psConflict("the export holds %q", p))
		}
		seen[p] = true
		if h == nil {
			if p != psHeadFile || hd.Size > psHeadMax {
				return fail(psConflict("the export does not begin with %s", psHeadFile))
			}
			b, err := readAllLimited(tr, psHeadMax)
			if err == nil {
				h, err = parsePackageHead(b)
			}
			if err == nil {
				err = os.WriteFile(filepath.Join(stage, psHeadFile), b, 0o644)
			}
			if err != nil {
				return fail(err)
			}
			for i := range h.Content {
				for k := range h.Content[i].Files {
					sums[h.Content[i].Files[k].Path] = &h.Content[i].Files[k]
				}
			}
			derived = psDerived(h.Content)
			continue
		}
		dst := filepath.Join(stage, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return fail(err)
		}
		f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			return fail(err)
		}
		bw := bufio.NewWriterSize(f, 1<<20)
		switch fe := sums[p]; {
		case fe != nil:
			err = psCopyChecked(bw, tr, fe.Size, fe.SHA256)
		case derived[p] != nil:
			var b []byte
			if b, err = readAllLimited(tr, psHeadMax); err == nil && !bytes.Equal(b, derived[p]) {
				err = psConflict("%s is not what the head gives", p)
			}
			if err == nil {
				_, err = bw.Write(b)
			}
		default: // locks and the statement: compared below
			_, err = io.Copy(bw, io.LimitReader(tr, psHeadMax))
		}
		if err == nil {
			err = bw.Flush()
		}
		if err = errors.Join(err, f.Close()); err != nil {
			return fail(fmt.Errorf("%s: %w", p, err))
		}
	}
	if h == nil {
		return fail(psConflict("an empty export"))
	}
	for p := range sums {
		if !seen[p] {
			return fail(psConflict("the export lacks %s", p))
		}
	}
	for p := range derived {
		if !seen[p] {
			return fail(psConflict("the export lacks %s", p))
		}
	}
	fsys := psDirFS{stage}
	for _, l := range h.Locks {
		b, err := psReadAll(fsys, l.Path, psLockMax)
		if sum := sha256.Sum256(b); err != nil || hex.EncodeToString(sum[:]) != l.SHA256 {
			return fail(psConflict("lock %s is not the one the head names", l.Name))
		}
	}
	st, err := psReadAll(fsys, psStatementFile, psHeadMax)
	if err != nil || !bytes.Equal(st, psStatement(psStatementSet(st), h)) {
		return fail(psConflict("%s is not the statement of the head", psStatementFile))
	}
	if err := os.Rename(stage, out); err != nil {
		return fail(err)
	}
	return h, nil
}

// ---- the server ------------------------------------------------------------------------------------

func (srv *Server) handlePackages(w http.ResponseWriter, r *http.Request, rawPath, rawQuery string, check payloadCheck, release func()) {
	s := srv.store
	sub := strings.TrimPrefix(rawPath, zeros3PackagesPath)
	if r.Method == http.MethodPost && sub == "" {
		body, ok := readBufferedBodyLimit(w, r, rawPath, check, 2*psLockMax*psSourcesMax/8)
		if !ok {
			return
		}
		var q PackagesBuild
		err := volJSON(body, &q)
		var res *PackagesBuilt
		if err == nil {
			res, err = s.PackagesBuild(r.Context(), q)
		}
		if err != nil {
			writeDatasetError(w, err)
			return
		}
		writeSyncJSON(w, http.StatusOK, res)
		return
	}
	if r.Method != http.MethodGet {
		writeVolumeError(w, psErr("%s %s is not served", r.Method, rawPath))
		return
	}
	p := parseVolQuery(rawQuery, "tree", "generation", "lock", "members", "with", "with_generation")
	tree, gen := p.q.Get("tree"), uint64(p.num("generation", false))
	if p.err != nil {
		writeVolumeError(w, p.err)
		return
	}
	var res any
	var err error
	switch sub {
	case "/show":
		res, err = s.PackagesShow(tree, gen, p.flag("members"))
	case "/verify":
		res, err = s.PackagesVerify(r.Context(), tree, gen)
	case "/diff":
		res, err = s.PackagesDiff(PackageSetRef{Tree: tree, Generation: gen}, PackageSetRef{Tree: cmp.Or(p.q.Get("with"), tree), Generation: uint64(p.num("with_generation", false))})
	case "/export":
		out := &firstWrite{w: w, start: func() {
			w.Header().Set("Content-Type", "application/x-tar")
			w.WriteHeader(http.StatusOK)
		}}
		bw := bufio.NewWriterSize(out, 1<<20)
		if err = s.PackagesExport(r.Context(), tree, gen, p.q.Get("lock"), bw, release); err == nil {
			err = bw.Flush()
		}
		if err != nil && out.begun {
			panic(http.ErrAbortHandler) // a tar that breaks off is not a shorter one
		} else if err != nil {
			writeDatasetError(w, err)
		}
		return
	default:
		err = psErr("%s is not served", rawPath)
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

// ---- serve: the ecosystems' own protocols on a local address ---------------------------------------

// psServer answers Go's module proxy protocol below /go/ and the simple repository API below /simple/ (files below /files/),
// out of one generation, or one lock's closure of it.
type psServer struct {
	head  *PackageSetHead
	open  func(ctx context.Context, p string) (io.ReadCloser, error)
	files map[string]*PackageFile // by path in the generation
	py    map[string][]*PackageMember
	lists map[string][]byte
	gover map[string][]string // module: versions with .info, in order
	mu    sync.Mutex
	stats PackagesServeStats
}

// PackagesServeStats counts what serve answered.
type PackagesServeStats struct {
	Requests int64 `json:"requests"`
	Files    int64 `json:"files"`
	Bytes    int64 `json:"bytes"`
	Missing  int64 `json:"not_found"`
	Failed   int64 `json:"failed"`
}

func newPSServer(h *PackageSetHead, open func(ctx context.Context, p string) (io.ReadCloser, error)) *psServer {
	x := &psServer{head: h, open: open, files: map[string]*PackageFile{}, py: map[string][]*PackageMember{}, lists: psDerived(h.Content), gover: map[string][]string{}}
	for i := range h.Content {
		m := &h.Content[i]
		for k := range m.Files {
			x.files[m.Files[k].Path] = &m.Files[k]
		}
		switch m.Ecosystem {
		case "pypi":
			x.py[m.Name] = append(x.py[m.Name], m)
		case "go":
			if m.file("info") != nil {
				x.gover[m.Name] = append(x.gover[m.Name], m.Version)
			}
		}
	}
	for _, l := range x.gover {
		slices.SortFunc(l, psSemverCmp)
	}
	return x
}

func (x *psServer) count(fn func(*PackagesServeStats)) {
	x.mu.Lock()
	fn(&x.stats)
	x.mu.Unlock()
}

func (x *psServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	x.count(func(s *PackagesServeStats) { s.Requests++ })
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "read only", http.StatusMethodNotAllowed)
		return
	}
	p := r.URL.Path
	notFound := func() {
		x.count(func(s *PackagesServeStats) { s.Missing++ })
		http.Error(w, "not in this package set", http.StatusNotFound)
	}
	switch {
	case strings.HasPrefix(p, "/go/"):
		rel := psGoDir + strings.TrimPrefix(p, "/go/")
		if b := x.lists[rel]; b != nil && strings.HasSuffix(rel, "/@v/list") {
			x.small(w, r, "text/plain; charset=utf-8", b)
			return
		}
		if esc, ok := strings.CutSuffix(strings.TrimPrefix(p, "/go/"), "/@latest"); ok {
			mod, ok := psGoUnescape(esc)
			if l := x.gover[mod]; ok && len(l) > 0 {
				x.file(w, r, psGoDir+esc+"/@v/"+psGoEscape(l[len(l)-1])+".info", "application/json")
				return
			}
			notFound()
			return
		}
		ct := map[string]string{".mod": "text/plain; charset=utf-8", ".zip": "application/zip", ".info": "application/json"}[path.Ext(rel)]
		if x.files[rel] == nil || ct == "" {
			notFound()
			return
		}
		x.file(w, r, rel, ct)
	case p == "/simple" || p == "/simple/":
		names := slices.Sorted(maps.Keys(x.py))
		if psWantsJSON(r) {
			type proj struct {
				Name string `json:"name"`
			}
			l := []proj{}
			for _, n := range names {
				l = append(l, proj{n})
			}
			b, _ := json.Marshal(struct {
				Meta     map[string]string `json:"meta"`
				Projects []proj            `json:"projects"`
			}{map[string]string{"api-version": "1.1"}, l})
			x.small(w, r, "application/vnd.pypi.simple.v1+json", b)
			return
		}
		x.small(w, r, "text/html; charset=utf-8", x.lists[psPySimple+"index.html"])
	case strings.HasPrefix(p, "/simple/"):
		name := strings.TrimSuffix(strings.TrimPrefix(p, "/simple/"), "/")
		if n := psPyNormalize(name); n != name || !strings.HasSuffix(p, "/") {
			http.Redirect(w, r, "/simple/"+n+"/", http.StatusMovedPermanently)
			return
		}
		ms := x.py[name]
		if len(ms) == 0 {
			notFound()
			return
		}
		if psWantsJSON(r) {
			x.small(w, r, "application/vnd.pypi.simple.v1+json", psPyJSON(name, ms, "../../files/"))
			return
		}
		x.small(w, r, "text/html; charset=utf-8", psPyPage(name, ms, "../../files/"))
	case strings.HasPrefix(p, "/files/"):
		rel := psPyFiles + strings.TrimPrefix(p, "/files/")
		if f := x.files[rel]; f == nil || f.Kind == "metadata" && !strings.HasSuffix(rel, ".metadata") {
			notFound()
			return
		}
		x.file(w, r, rel, "application/octet-stream")
	case p == "/":
		x.small(w, r, "text/plain; charset=utf-8", fmt.Appendf(nil, "package set %s: %d members, %d files\nGOPROXY=http://%s/go\npip --index-url http://%s/simple/\n",
			x.head.Root, x.head.Members, x.head.Files, r.Host, r.Host))
	default:
		notFound()
	}
}

func psWantsJSON(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept"), "application/vnd.pypi.simple.v1+json")
}

func (x *psServer) small(w http.ResponseWriter, r *http.Request, ct string, b []byte) {
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Content-Length", strconv.Itoa(len(b)))
	if r.Method != http.MethodHead {
		w.Write(b)
	}
}

// file sends a member's file; its bytes leave only once they have the head's SHA-256 (the last of them is held until then).
func (x *psServer) file(w http.ResponseWriter, r *http.Request, rel, ct string) {
	f := x.files[rel]
	if f == nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Content-Length", strconv.FormatInt(f.Size, 10))
	w.Header().Set("ETag", `"`+f.SHA256+`"`)
	if r.Method == http.MethodHead {
		return
	}
	body, err := x.open(r.Context(), rel)
	if err != nil {
		x.count(func(s *PackagesServeStats) { s.Failed++ })
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer body.Close()
	w.WriteHeader(http.StatusOK)
	if err := psCopyChecked(w, body, f.Size, f.SHA256); err != nil {
		x.count(func(s *PackagesServeStats) { s.Failed++ })
		panic(http.ErrAbortHandler)
	}
	x.count(func(s *PackagesServeStats) { s.Files, s.Bytes = s.Files+1, s.Bytes+f.Size })
}

// ---- the command ------------------------------------------------------------------------------------

const packagesUsage = `usage: zeros3 packages COMMAND [-endpoint URL | -store DIR] ...
  build [-create] [-only-locked] [-prune] [-fresh] [-plan] [-expect N] [-lock NAME=FILE]... [-unlock NAME]...
        [-remove go:MODULE@VERSION | pypi:PROJECT@VERSION]... [-parent SET@G]... [-derive KEY=VALUE]... SET [SOURCE...]
        the next generation of the set; SOURCE is tree:ID[@G][/DIR], or with -store a host directory (dir:PATH or PATH):
        Go's proxy layout or GOMODCACHE, wheels and source distributions anywhere below; a lock is go.sum or
        requirements with --hash; every file a lock names must be there, with that hash, or nothing changes
  show [-members] SET[@G]          the head
  verify SET[@G]                   every file against the head, the locks against the members
  diff SET[@G] [SET@]G             members added, removed and changed
  export [-lock NAME] -out NEWDIR SET[@G]
                                   the generation, or one lock's closure as a set of its own, checked as it is written;
                                   then GOPROXY=file://NEWDIR/go, pip --index-url file://NEWDIR/pypi/simple
  serve [-addr HOST:PORT] [-lock NAME] [-dir DIR] SET[@G]
                                   Go's module proxy (/go/) and the simple repository API (/simple/, /files/) for go and pip,
                                   from a server, a stopped store, or an exported directory (-dir, no SET)
  check DIR                        an exported directory, by itself: no store, no server`

func psArg(x string) (tree string, gen uint64, err error) { return corpusArg(x) }

func psNeeds(cfg syncClientConfig) error {
	d, err := discoverZeroS3(cfg)
	if err == nil && d.Packages < packagesAPI {
		err = errors.New("the server knows no package sets")
	}
	return err
}

func parsePackageSource(x string) (PackageSource, error) {
	if rest, ok := strings.CutPrefix(x, "tree:"); ok {
		id, dir, _ := strings.Cut(rest, "/")
		t, g, err := psArg(id)
		return PackageSource{Tree: t, Generation: g, Prefix: dir}, err
	}
	return PackageSource{Dir: strings.TrimPrefix(x, "dir:")}, nil
}

func runPackages(args []string) {
	cmds := []string{"build", "show", "verify", "diff", "export", "serve", "check"}
	if len(args) == 0 || !slices.Contains(cmds, args[0]) {
		fmt.Fprintln(os.Stderr, packagesUsage)
		os.Exit(2)
	}
	cmd := args[0]
	f := flag.NewFlagSet("packages "+cmd, flag.ExitOnError)
	f.Usage = func() { fmt.Fprintln(f.Output(), packagesUsage) }
	dir := f.String("store", "", "")
	create, only, prune, fresh, dry := f.Bool("create", false, ""), f.Bool("only-locked", false, ""), f.Bool("prune", false, ""), f.Bool("fresh", false, ""), f.Bool("plan", false, "")
	expect := f.Uint64("expect", 0, "")
	var locks, unlock, remove, parents, derive stringsFlag
	lockName := ""
	if cmd == "export" || cmd == "serve" {
		f.Var((*psStringFlag)(&lockName), "lock", "")
	} else {
		f.Var(&locks, "lock", "")
	}
	f.Var(&unlock, "unlock", "")
	f.Var(&remove, "remove", "")
	f.Var(&parents, "parent", "")
	f.Var(&derive, "derive", "")
	members, out, addr, from := f.Bool("members", false, ""), f.String("out", "", ""), f.String("addr", "127.0.0.1:8070", ""), f.String("dir", "", "")
	online := snapshotExportFlags(f)
	f.Parse(args[1:])
	cfg, remote := online()
	res, err := func() (res any, err error) {
		if cmd == "check" {
			if f.NArg() != 1 {
				f.Usage()
				os.Exit(2)
			}
			v, err := PackagesCheck(context.Background(), f.Arg(0))
			if err == nil && !v.OK {
				volPrint(v)
				return nil, errors.New("the directory is not the package set its head names")
			}
			return v, err
		}
		if cmd == "serve" && *from != "" {
			if f.NArg() != 0 || remote || *dir != "" {
				return nil, errors.New("serve -dir takes no SET, -store or -endpoint")
			}
			return nil, psServeDir(*from, lockName, *addr)
		}
		if archiveSources(*dir != "", remote) != 1 {
			return nil, errors.New("give one of -store and -endpoint")
		}
		if f.NArg() < 1 || cmd != "build" && cmd != "diff" && f.NArg() != 1 || cmd == "diff" && f.NArg() != 2 {
			f.Usage()
			os.Exit(2)
		}
		tree, gen, err := psArg(f.Arg(0))
		if err != nil {
			return nil, err
		}
		var s *Store
		if !remote {
			var done func() error
			if s, done, err = captureOpen(*dir, nil, cmd == "build"); err != nil {
				return nil, err
			}
			defer func() { err = errors.Join(err, done()) }()
			cfg = s.viewClient()
		} else if err := psNeeds(cfg); err != nil {
			return nil, err
		}
		q := url.Values{"tree": {tree}}
		if gen > 0 {
			q.Set("generation", fmt.Sprint(gen))
		}
		switch cmd {
		case "build":
			if gen != 0 {
				return nil, errors.New("build names a set, not a generation")
			}
			b := PackagesBuild{Version: packagesAPI, Tree: tree, Create: *create, Expect: *expect, Fresh: *fresh, Only: *only, Prune: *prune, DryRun: *dry,
				Unlock: unlock, Remove: remove, hostDirs: !remote}
			for _, x := range f.Args()[1:] {
				src, err := parsePackageSource(x)
				if err != nil {
					return nil, err
				}
				if src.Dir != "" && remote {
					return nil, fmt.Errorf("%s: a server reads no directories of this host; sync it into a tree first (zeros3 tree sync)", x)
				}
				b.Sources = append(b.Sources, src)
			}
			for _, x := range locks {
				name, file, ok := strings.Cut(x, "=")
				if !ok {
					name, file = filepath.Base(x), x
				}
				data, err := os.ReadFile(file)
				if err != nil {
					return nil, err
				}
				b.Locks = append(b.Locks, PackageLockIn{Name: name, Data: data})
			}
			for _, x := range parents {
				t, g, err := psArg(x)
				if err != nil || g == 0 {
					return nil, fmt.Errorf("-parent %q is not SET@G", x)
				}
				b.Parents = append(b.Parents, PackageSetRef{Tree: t, Generation: g})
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
			if s != nil {
				r, err := s.PackagesBuild(context.Background(), b)
				if err != nil && r != nil && len(r.Missing) > 0 {
					volPrint(r)
				}
				return r, err
			}
			body, err := json.Marshal(b)
			if err != nil {
				return nil, err
			}
			r := &PackagesBuilt{}
			return r, viewSend(cfg, http.MethodPost, zeros3PackagesPath, body, r)
		case "show":
			if *members {
				q.Set("members", "1")
			}
			r := &PackagesShown{}
			return r, viewSend(cfg, http.MethodGet, zeros3PackagesPath+"/show?"+q.Encode(), nil, r)
		case "verify":
			r := &PackagesVerified{}
			if err := viewSend(cfg, http.MethodGet, zeros3PackagesPath+"/verify?"+q.Encode(), nil, r); err != nil {
				return nil, err
			}
			if !r.OK {
				volPrint(r)
				return nil, errors.New("the set is damaged")
			}
			return r, nil
		case "diff":
			t, g, err := psArg(f.Arg(1))
			if err != nil {
				if g, err = strconv.ParseUint(f.Arg(1), 10, 64); err != nil {
					return nil, fmt.Errorf("%q is not [SET@]G", f.Arg(1))
				}
				t = tree
			}
			q.Set("with", t)
			q.Set("with_generation", fmt.Sprint(g))
			r := &PackagesDiff{}
			return r, viewSend(cfg, http.MethodGet, zeros3PackagesPath+"/diff?"+q.Encode(), nil, r)
		case "export":
			if *out == "" {
				return nil, errors.New("export needs -out NEWDIR")
			}
			if lockName != "" {
				q.Set("lock", lockName)
			}
			t0 := time.Now()
			resp, err := cfg.signAndDoStream(context.Background(), http.MethodGet, zeros3PackagesPath+"/export?"+q.Encode(), nil, nil)
			if err != nil {
				return nil, err
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				b, _ := readAllLimited(resp.Body, 64<<10)
				return nil, nativeError(resp, b)
			}
			h, err := psExtract(resp.Body, *out)
			if err != nil {
				return nil, err
			}
			return map[string]any{"out": *out, "root": h.Root, "members": h.Members, "files": h.Files, "bytes": h.Bytes, "seconds": time.Since(t0).Seconds()}, nil
		case "serve":
			return nil, psServeRemote(cfg, tree, gen, lockName, *addr)
		}
		return nil, nil
	}()
	if err != nil {
		fmt.Fprintf(os.Stderr, "zeros3: packages %s: %v\n", cmd, strings.ReplaceAll(err.Error(), errVolumeArgument.Error()+": packages: ", ""))
		os.Exit(1)
	}
	if res != nil {
		volPrint(res)
	}
}

type psStringFlag string

func (p *psStringFlag) String() string     { return string(*p) }
func (p *psStringFlag) Set(v string) error { *p = psStringFlag(v); return nil }

// psServeRemote serves a generation that a server (or a store this process opened) has, through the generation's S3 names.
func psServeRemote(cfg syncClientConfig, tree string, gen uint64, lock, addr string) error {
	x, err := psServerFor(cfg, tree, gen, lock)
	if err != nil {
		return err
	}
	return psListen(x, addr)
}

func psServerFor(cfg syncClientConfig, tree string, gen uint64, lock string) (*psServer, error) {
	if gen == 0 {
		var shown PackagesShown
		if err := viewSend(cfg, http.MethodGet, zeros3PackagesPath+"/show?"+url.Values{"tree": {tree}}.Encode(), nil, &shown); err != nil {
			return nil, err
		}
		gen = shown.Generation
	}
	bucket := treeBucketName(tree, gen)
	raw, err := expGetObject(cfg, bucket, psHeadFile, 0, -1)
	if err != nil {
		return nil, err
	}
	h, err := parsePackageHead(raw)
	if err != nil {
		return nil, err
	}
	if h, err = psSelect(tree, gen, h, lock); err != nil {
		return nil, err
	}
	return newPSServer(h, func(ctx context.Context, p string) (io.ReadCloser, error) {
		resp, err := cfg.signAndDoStream(ctx, http.MethodGet, syncObjectPath(bucket, p), nil, nil)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != http.StatusOK {
			b, _ := readAllLimited(resp.Body, 64<<10)
			resp.Body.Close()
			return nil, nativeError(resp, b)
		}
		return resp.Body, nil
	}), nil
}

func psServeDir(dir, lock, addr string) error {
	raw, err := os.ReadFile(filepath.Join(dir, psHeadFile))
	if err != nil {
		return err
	}
	h, err := parsePackageHead(raw)
	if err != nil {
		return err
	}
	st, _ := os.ReadFile(filepath.Join(dir, psStatementFile))
	if h, err = psSelect(psStatementSet(st), 0, h, lock); err != nil {
		return err
	}
	return psListen(newPSServer(h, func(_ context.Context, p string) (io.ReadCloser, error) {
		return os.Open(filepath.Join(dir, filepath.FromSlash(p)))
	}), addr)
}

func psListen(x *psServer, addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "zeros3: packages: %d members of %s on http://%s: GOPROXY=http://%s/go, pip --index-url http://%s/simple/\n",
		x.head.Members, x.head.Root[:16], ln.Addr(), ln.Addr(), ln.Addr())
	return (&http.Server{Handler: x, ReadHeaderTimeout: 30 * time.Second}).Serve(ln)
}
