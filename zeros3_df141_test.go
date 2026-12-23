package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// ---- DF141: pack protection sets ---------------------------------------------------------------------------------

// df141Mul is GF(2^8) multiplication by shift and add, independent of the engine's tables and word doublings.
func df141Mul(a, b byte) (p byte) {
	for ; b != 0; b >>= 1 {
		if b&1 != 0 {
			p ^= a
		}
		hi := a & 0x80
		if a <<= 1; hi != 0 {
			a ^= 0x1d
		}
	}
	return p
}

func df141Coef(k, i, j int) byte {
	c := byte(1)
	for range i * (k - 1 - j) {
		c = df141Mul(c, 2)
	}
	return c
}

// TestDF141Code checks the encoder against reference arithmetic, and that every erasure pattern of up to m columns
// decodes, for every geometry a configuration accepts.
func TestDF141Code(t *testing.T) {
	r := rand.New(rand.NewPCG(141, 1))
	const n = 21 // both the word loop and its tail
	for m := 1; m <= protMaxParity; m++ {
		for k := 1; k <= protMaxData; k++ {
			data := make([][]byte, k)
			acc := make([][]byte, m)
			for i := range acc {
				acc[i] = make([]byte, n)
			}
			for j := range data {
				data[j] = make([]byte, n)
				short := n
				if j == k-1 {
					short = 13 // a short last column reads as zeros
				}
				for x := range short {
					data[j][x] = byte(r.Uint32())
				}
				for i := range acc {
					protFold(acc[i], i, 0, data[j][:short])
					for range i {
						protDouble(acc[i][short:])
					}
				}
			}
			for i := range acc {
				for x := range n {
					var want byte
					for j := range k {
						want ^= df141Mul(df141Coef(k, i, j), data[j][x])
					}
					if acc[i][x] != want {
						t.Fatalf("k=%d m=%d parity %d byte %d: %x, reference %x", k, m, i, x, acc[i][x], want)
					}
				}
			}
			cols := append(slices.Clone(data), acc...)
			var walk func(from int, lost []int)
			walk = func(from int, lost []int) {
				var use []int
				for c := 0; c < k+m && len(use) < k; c++ {
					if !slices.Contains(lost, c) {
						use = append(use, c)
					}
				}
				inv, err := protDecoder(k, use)
				if err != nil {
					t.Fatalf("k=%d m=%d lost %v: %v", k, m, lost, err)
				}
				for _, j := range lost {
					if j >= k {
						continue
					}
					v := make([]byte, n)
					for i := range use {
						protMulAdd(v, cols[use[i]], inv[j][i])
					}
					if !bytes.Equal(v, data[j]) {
						t.Fatalf("k=%d m=%d lost %v: column %d differs", k, m, lost, j)
					}
				}
				if len(lost) < m {
					for c := from; c < k+m; c++ {
						walk(c+1, append(slices.Clone(lost), c))
					}
				}
			}
			walk(0, nil)
		}
	}
	if _, err := protDecoder(2, []int{1, 1}); err == nil {
		t.Fatal("dependent columns were accepted")
	}
}

// TestDF141Geometry: columns never overlap or leave a byte out, a local set tolerates the damage status promises, and
// the shape chosen for a domain set never needs more domains or tolerates fewer losses than configured.
func TestDF141Geometry(t *testing.T) {
	local := &protectConfig{K: 16, M: 2, Slice: protDefaultSlice, Column: protDefaultColumn}
	single := &protectConfig{K: 16, M: 1, Slice: protDefaultSlice, Column: protDefaultColumn}
	doms := &protectConfig{K: 4, M: 2, Slice: protDefaultSlice, Column: protDefaultColumn, Domains: make([]protDomainConf, 6)}
	last := 0.0
	for _, size := range []int64{packFixedBytes, 4096, 5000, 40 << 10, 300 << 10, 1 << 20, 3<<20 + 1, 8 << 20, 32 << 20, 64<<20 - 1, 300 << 20} {
		for _, c := range []*protectConfig{single, local, doms} {
			g := c.geom(size)
			var sum int64
			for j := range g.k {
				sum += g.colBytes(j)
			}
			if !g.valid() || sum != size || g.m != c.M || g.k > c.K {
				t.Fatalf("size %d: %+v covers %d bytes", size, g, sum)
			}
			if c.local() {
				// A run of mL less a slice touches at most m columns of any row, and m >= k columns are the pack.
				if g.k > g.m && g.colLen() < c.Column {
					t.Fatalf("size %d: %+v has columns of %d bytes, promised %d", size, g, g.colLen(), c.Column)
				}
				if c == local && size > 1<<20 {
					o := float64(g.allocated(true)) / float64(size)
					if last > 0 && o > last+0.01 {
						t.Fatalf("size %d costs %.3f, more than a smaller pack's %.3f", size, o, last)
					}
					last = o
				}
			}
		}
	}
	for _, c := range []protectConfig{
		{FormatVersion: 1, K: 17, M: 2, Slice: 16384, Column: 4096}, {FormatVersion: 1, K: 4, M: 0, Slice: 16384, Column: 4096},
		{FormatVersion: 1, K: 4, M: 5, Slice: 16384, Column: 4096}, {FormatVersion: 1, K: 4, M: 2, Slice: 1000, Column: 4096},
		{FormatVersion: 2, K: 4, M: 2, Slice: 16384, Column: 4096},
	} {
		if c.validate() == nil {
			t.Fatalf("accepted %+v", c)
		}
	}
}

type df141Lab struct {
	*df120Lab
	doms []string
}

// newDF141Lab is the DF120 fixture (several packs, inline manifests, retained versions, a snapshot) with sets of small
// columns, locally or over n domain directories on this one device.
func newDF141Lab(t *testing.T, n, k, m int) *df141Lab {
	t.Helper()
	l := &df141Lab{df120Lab: newDF120Lab(t, 48, true)}
	base := t.TempDir()
	for i := range n {
		l.doms = append(l.doms, filepath.Join(base, fmt.Sprintf("d%d", i)))
	}
	l.init(t, protInitOptions{K: k, M: m, Domains: l.doms, SharedDevice: true})
	if rep := l.sync(t); rep.Encoded.Packs < 3 || rep.Uncovered != 0 || len(rep.Bad) != 0 {
		t.Fatalf("first sync: %+v", rep)
	}
	return l
}

func (l *df141Lab) init(t *testing.T, o protInitOptions) {
	t.Helper()
	if err := protectInit(l.dir, o); err != nil {
		t.Fatal(err)
	}
	// Fixture packs are about 100 KiB: shrink the column floor in place (the file keeps its inode).
	path := filepath.Join(l.dir, protConfigName)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	b = bytes.Replace(b, []byte(fmt.Sprint(`"column_bytes": `, protDefaultColumn)), []byte(`"column_bytes": 8192`), 1)
	b = bytes.Replace(b, []byte(fmt.Sprint(`"slice_bytes": `, protDefaultSlice)), []byte(`"slice_bytes": 4096`), 1)
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

func (l *df141Lab) sync(t *testing.T) protSyncReport {
	t.Helper()
	s, err := OpenStore(l.dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	rep, err := s.protectSync(context.Background(), 0, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

func (l *df141Lab) status(t *testing.T) protStatus {
	t.Helper()
	st, err := protectStatus(l.dir)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func (l *df141Lab) check(t *testing.T) (rep protRepairReport) {
	t.Helper()
	if err := protectRepairFiles(context.Background(), l.dir, nil, false, &rep); err != nil {
		t.Fatal(err)
	}
	return rep
}

func (l *df141Lab) repair(t *testing.T) (protRepairReport, bool) {
	t.Helper()
	rep, vr, err := protectRepair(context.Background(), l.dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	return rep, vr.OK()
}

// exact checks the deep verify and every current, retained and snapshot root against the fixture's oracle.
func (l *df141Lab) exact(t *testing.T) {
	t.Helper()
	s, err := OpenStore(l.dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if vr, err := s.Verify(true); err != nil || !vr.OK() {
		t.Fatalf("deep verify: %v %+v", err, vr.Issues)
	}
	for _, r := range l.roots {
		if b, err := df120ReadRoot(s, r); err != nil || sha256.Sum256(b) != r.want {
			t.Fatalf("root %s@%s is not exact: %v", r.key, r.version, err)
		}
	}
}

func (l *df141Lab) packs(t *testing.T) (paths []string) {
	t.Helper()
	for _, p := range df120Packs(t, l.dir) {
		paths = append(paths, filepath.Join(l.dir, p))
	}
	slices.SortFunc(paths, func(a, b string) int { return int(allocatedSize(b) - allocatedSize(a)) })
	return paths
}

func (l *df141Lab) setFiles(t *testing.T, pack string) (paths []string) {
	t.Helper()
	id := strings.TrimSuffix(filepath.Base(pack), packFileSuffix)
	for _, dir := range append([]string{l.dir}, l.doms...) {
		filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
			if err == nil && strings.HasPrefix(d.Name(), id) && strings.HasSuffix(p, protFileExt) {
				paths = append(paths, p)
			}
			return nil
		})
	}
	slices.SortFunc(paths, func(a, b string) int { return strings.Compare(filepath.Base(a), filepath.Base(b)) })
	return paths
}

func df141Overwrite(t *testing.T, path string, off int64, b []byte) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteAt(b, off); err != nil {
		t.Fatal(err)
	}
	f.Close()
}

func df141Read(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestDF141LocalRepair: a contiguous burst anywhere in a pack, its header, index and footer included, and damage to
// the parity file are found and repaired to the original bytes; damage beyond the class changes nothing.
func TestDF141LocalRepair(t *testing.T) {
	g1CDCSpecific(t, "layout")
	l := newDF141Lab(t, 0, 8, 2)
	pack := l.packs(t)[0]
	size := allocatedSize(pack)
	set := l.setFiles(t, pack)
	if len(set) != 1 {
		t.Fatalf("local set files: %v", set)
	}
	orig, parity := df141Read(t, pack), df141Read(t, set[0])
	g := (&protectConfig{K: 8, M: 2, Slice: 4096, Column: 8192}).geom(size)
	if g.k < 4 || g.colLen() < 2*4096 {
		t.Fatalf("fixture geometry %+v for %d bytes", g, size)
	}
	burst := g.colLen() + 1 // always within two columns
	for _, off := range []int64{0, g.colLen() - 1, size / 3, size - burst} {
		df141Overwrite(t, pack, off, make([]byte, burst))
		if c := l.check(t); len(c.DamagedPacks) != 1 || len(c.DamagedFiles) != 0 || c.RepairedPacks != 0 {
			t.Fatalf("check after a burst at %d: %+v", off, c)
		}
		rep, ok := l.repair(t)
		if !ok || rep.RepairedPacks != 1 || len(rep.Unrecoverable) != 0 {
			t.Fatalf("burst at %d: %+v", off, rep)
		}
		if !bytes.Equal(df141Read(t, pack), orig) {
			t.Fatalf("burst at %d: the repaired pack has other bytes", off)
		}
	}
	os.Truncate(pack, size-g.colLen()) // a torn file: the last column
	if rep, ok := l.repair(t); !ok || rep.RepairedPacks != 1 || !bytes.Equal(df141Read(t, pack), orig) {
		t.Fatalf("truncated pack: %+v", rep)
	}
	// The parity file: a slice, its first meta, its last.
	for _, off := range []int64{int64(len(parity)) / 2, 70, int64(len(parity)) - 40} {
		df141Overwrite(t, set[0], off, []byte{parity[off] ^ 0x5a})
		if c := l.check(t); len(c.DamagedFiles) != 1 || len(c.DamagedPacks) != 0 {
			t.Fatalf("check of a damaged set file at %d: %+v", off, c)
		}
		if rep, ok := l.repair(t); !ok || rep.RepairedFiles != 1 || !bytes.Equal(df141Read(t, set[0]), parity) {
			t.Fatalf("damaged set file at %d: %+v", off, rep)
		}
	}
	// With its first meta gone the set still repairs its pack.
	df141Overwrite(t, set[0], 0, make([]byte, 200))
	df141Overwrite(t, pack, 100, []byte{^orig[100]})
	if rep, ok := l.repair(t); !ok || rep.RepairedPacks != 1 || rep.RepairedFiles != 1 || !bytes.Equal(df141Read(t, pack), orig) {
		t.Fatalf("repair from the last meta: %+v", rep)
	}
	// A damaged parity slice is an erasure: with it two damaged columns are beyond the class, one is not.
	metaLen := g.metaLen(g.k, g.m, true)
	df141Overwrite(t, set[0], metaLen+10, []byte{^parity[metaLen+10]})
	df141Overwrite(t, pack, 100, []byte{^orig[100]})
	df141Overwrite(t, pack, g.colLen()+100, []byte{^orig[g.colLen()+100]})
	damaged := df141Read(t, pack)
	if rep, ok := l.repair(t); ok || len(rep.Unrecoverable) != 1 || rep.Refused == 0 || rep.RepairedPacks != 0 {
		t.Fatalf("beyond the class: %+v", rep)
	}
	if !bytes.Equal(df141Read(t, pack), damaged) {
		t.Fatal("a refused repair changed the pack")
	}
	df141Overwrite(t, pack, 100, orig[100:101])
	if rep, ok := l.repair(t); !ok || rep.RepairedPacks != 1 || rep.RepairedFiles != 1 {
		t.Fatalf("one damaged column and a damaged parity slice: %+v", rep)
	}
	l.exact(t)
}

// TestDF141DomainsRebuild: every pack file and any m domains lost at once are rebuilt from the columns alone, inline
// manifests included; one more lost domain is refused and publishes nothing.
func TestDF141DomainsRebuild(t *testing.T) {
	g1CDCSpecific(t, "layout")
	l := newDF141Lab(t, 5, 3, 2)
	if st := l.status(t); st.Covered != st.Packs || !st.Owner || len(st.SharedDevice) != 5 || st.Outside["journal"] == 0 {
		t.Fatalf("status: %+v", st)
	}
	packs := l.packs(t)
	orig := map[string][]byte{}
	for _, p := range packs {
		orig[p] = df141Read(t, p)
		if n := len(l.setFiles(t, p)); n != 5 {
			t.Fatalf("%d set files for five domains", n)
		}
	}
	away := t.TempDir()
	lose := func(ds ...int) (back func()) {
		for _, p := range packs {
			os.Remove(p)
		}
		for _, d := range ds {
			if err := os.Rename(l.doms[d], filepath.Join(away, fmt.Sprint(d))); err != nil {
				t.Fatal(err)
			}
		}
		return func() {
			for _, d := range ds {
				os.Rename(filepath.Join(away, fmt.Sprint(d)), l.doms[d])
			}
		}
	}
	for _, pair := range [][]int{{0, 1}, {2, 4}} {
		back := lose(pair...)
		rep, ok := l.repair(t)
		if !ok || len(rep.RebuiltPacks) == 0 || len(rep.Unrecoverable) != 0 || len(rep.Missing) != 2 {
			t.Fatalf("domains %v lost: %+v", pair, rep)
		}
		for p, want := range orig {
			if b, err := os.ReadFile(p); err == nil && !bytes.Equal(b, want) {
				t.Fatalf("%s came back with other bytes", p)
			}
		}
		l.exact(t)
		back()
	}
	lose(0, 1, 3)
	rep, ok := l.repair(t)
	if ok || len(rep.RebuiltPacks) != 0 || len(l.packs(t)) != 0 {
		t.Fatalf("three of five domains lost must be refused: %+v", rep)
	}
}

// TestDF141DomainRepairAndReplacement: a pack damaged beyond m columns is repaired from the domains' own copies; a
// domain that is away defers work and drops nothing; a new domain in its place gets exactly the columns it lacks.
func TestDF141DomainRepairAndReplacement(t *testing.T) {
	g1CDCSpecific(t, "layout")
	l := newDF141Lab(t, 4, 2, 2)
	pack := l.packs(t)[0]
	orig := df141Read(t, pack)
	df141Overwrite(t, pack, 0, make([]byte, len(orig)))
	set := l.setFiles(t, pack)
	df141Overwrite(t, set[1], allocatedSize(set[1])/2, []byte("damaged column"))
	if rep, ok := l.repair(t); !ok || rep.RepairedPacks != 1 || rep.RepairedFiles != 1 || !bytes.Equal(df141Read(t, pack), orig) {
		t.Fatalf("wholly overwritten pack: %+v", rep)
	}
	if err := os.RemoveAll(l.doms[1]); err != nil {
		t.Fatal(err)
	}
	if rep := l.sync(t); len(rep.Missing) != 1 || rep.Encoded.Packs != 0 || rep.Retired != 0 || rep.Degraded == 0 {
		t.Fatalf("a missing domain: %+v", rep)
	}
	before := l.status(t)
	l.doms[1] += "-new"
	l.init(t, protInitOptions{K: 2, M: 2, Domains: l.doms, SharedDevice: true})
	rep := l.sync(t)
	if rep.Encoded.Packs != before.Packs || rep.Encoded.Files != before.Packs || rep.Covered != before.Packs || len(rep.Bad) != 0 {
		t.Fatalf("replacing a domain: %+v, %d packs", rep, before.Packs)
	}
	os.RemoveAll(l.doms[0])
	os.RemoveAll(l.doms[3])
	for _, p := range l.packs(t) {
		os.Remove(p)
	}
	if rep, ok := l.repair(t); !ok || len(rep.Unrecoverable) != 0 {
		t.Fatalf("two more losses after the replacement: %+v", rep)
	}
	l.exact(t)
}

// TestDF141LocalToDomains: a store that moves from local parity to domains gets whole sets there before the parity
// beside the store goes, and moving back leaves the domains alone.
func TestDF141LocalToDomains(t *testing.T) {
	g1CDCSpecific(t, "layout")
	l := newDF141Lab(t, 0, 2, 1)
	base := t.TempDir()
	for i := range 3 {
		l.doms = append(l.doms, filepath.Join(base, fmt.Sprint(i)))
	}
	l.init(t, protInitOptions{K: 2, M: 1, Domains: l.doms, SharedDevice: true})
	if st := l.status(t); st.Covered != 0 || st.Mode != "domains" {
		t.Fatalf("local parity passes for domains: %+v", st)
	}
	rep, st := l.sync(t), l.status(t)
	if rep.Covered != st.Packs || rep.Retired != st.Packs || st.Covered != st.Packs {
		t.Fatalf("after the move: %+v %+v", rep, st)
	}
	inStore, inDomains := 0, 0
	count := func() {
		inStore, inDomains = 0, 0
		for _, p := range l.packs(t) {
			for _, f := range l.setFiles(t, p) {
				if strings.HasPrefix(f, l.dir) {
					inStore++
				} else {
					inDomains++
				}
			}
		}
	}
	if count(); inStore != 0 || inDomains != 3*st.Packs {
		t.Fatalf("%d files in the store, %d in the domains", inStore, inDomains)
	}
	l.init(t, protInitOptions{K: 2, M: 1})
	l.sync(t)
	if count(); inStore != st.Packs || inDomains != 3*st.Packs {
		t.Fatalf("after moving back: %d files in the store, %d in the domains", inStore, inDomains)
	}
	l.exact(t)
}

// TestDF141Refusals: an incomplete promise is refused when it is made, and a copied store cannot touch the sets of
// the original until it takes them over, after which the original cannot.
func TestDF141Refusals(t *testing.T) {
	g1CDCSpecific(t, "layout")
	l := newDF141Lab(t, 3, 2, 1)
	if err := protectInit(l.dir, protInitOptions{K: 2, M: 2, Domains: l.doms, SharedDevice: true}); err == nil {
		t.Fatal("four columns over three domains were accepted")
	}
	if err := protectInit(l.dir, protInitOptions{M: -1, Domains: l.doms}); err == nil || !strings.Contains(err.Error(), "device") {
		t.Fatalf("domains on one device: %v", err)
	}
	if err := protectInit(l.dir, protInitOptions{M: -1, Domains: []string{l.doms[0], l.doms[0], l.doms[1]}, SharedDevice: true}); err == nil {
		t.Fatal("one domain named twice was accepted")
	}
	copyDir := l.clone(t)
	c := &df141Lab{df120Lab: &df120Lab{dir: copyDir, roots: l.roots}, doms: l.doms}
	if c.status(t).Owner {
		t.Fatal("the copy says it owns the sets")
	}
	s, err := OpenStore(copyDir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.protectSync(context.Background(), 0, nil, nil); !errors.Is(err, errProtNotOwner) {
		t.Fatalf("sync of a copy: %v", err)
	}
	s.Close()
	for _, p := range c.packs(t) { // it may read them to repair itself
		os.Remove(p)
	}
	if rep, ok := c.repair(t); !ok || len(rep.RebuiltPacks) == 0 {
		t.Fatalf("repair of a copy: %+v", rep)
	}
	c.exact(t)
	o := protInitOptions{K: 2, M: 1, Domains: l.doms, SharedDevice: true}
	if err := protectInit(copyDir, o); !errors.Is(err, errProtNotOwner) {
		t.Fatalf("init of a copy: %v", err)
	}
	o.Adopt = true
	c.init(t, o)
	c.sync(t)
	if s, err = OpenStore(l.dir); err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.protectSync(context.Background(), 0, nil, nil); !errors.Is(err, errProtNotOwner) {
		t.Fatalf("sync of the original after the takeover: %v", err)
	}
}

// TestDF141Lifecycle: online maintenance encodes what it publishes within its budget, drops the sets of packs it
// retires once their records are covered again, and leaves a store without a configuration alone.
func TestDF141Lifecycle(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, n := range []int{0, 3} {
		t.Run(fmt.Sprint(n, "domains"), func(t *testing.T) {
			l := newDF141Lab(t, n, 2, 1)
			before := l.packs(t)
			s, err := openStoreWith(l.dir, true, true, true)
			if err != nil {
				t.Fatal(err)
			}
			for i := 0; i < 48; i += 3 {
				if err := s.DeleteObject("b", fmt.Sprintf("k%03d", i)); err != nil {
					t.Fatal(err)
				}
			}
			s.maintPruneHistory(0)
			old := protectPassBytes
			protectPassBytes = 1 // one pack per pass
			defer func() { protectPassBytes = old }()
			opt := defaultMaintOptions()
			opt.Wait = time.Minute
			var last *protSyncReport
			retired := 0
			pass := func() {
				t.Helper()
				rep, err := s.maintainOnline(context.Background(), opt)
				if err != nil || rep.Protect == nil || len(rep.Protect.Bad) != 0 {
					t.Fatalf("pass: %v %+v", err, rep.Protect)
				}
				last = rep.Protect
				retired += last.Retired
			}
			for range 8 {
				pass()
			}
			if last.Uncovered != 0 || last.Kept != 0 || retired == 0 {
				t.Fatalf("after eight passes (retired %d): %+v", retired, last)
			}
			for _, p := range l.packs(t)[:2] {
				for _, f := range l.setFiles(t, p) {
					os.Remove(f)
				}
			}
			if pass(); !last.More || last.Uncovered != 1 || last.Encoded.Packs != 1 || s.maintIdle() {
				t.Fatalf("over the pass budget (idle %v): %+v", s.maintIdle(), last)
			}
			if pass(); last.More || last.Uncovered != 0 {
				t.Fatalf("the pass after it: %+v", last)
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			if slices.Equal(before, l.packs(t)) {
				t.Fatal("maintenance retired no pack: the fixture shows nothing")
			}
			if st := l.status(t); st.Covered != st.Packs || st.AbsentPackSets != 0 {
				t.Fatalf("status: %+v", st)
			}
			if c := l.check(t); len(c.DamagedFiles)+len(c.DamagedPacks) != 0 || c.Packs == 0 {
				t.Fatalf("check: %+v", c)
			}
			if rep := l.sync(t); rep.Encoded.Packs != 0 || rep.Retired != 0 {
				t.Fatalf("a second sync found work: %+v", rep)
			}
		})
	}
	plain := newDF120Lab(t, 12, true)
	s, err := openStoreWith(plain.dir, true, true, true)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if rep, err := s.maintainOnline(context.Background(), defaultMaintOptions()); err != nil || rep.Protect != nil || protExists(filepath.Join(plain.dir, protLocalDir)) {
		t.Fatalf("a store without protection: %v %+v", err, rep.Protect)
	}
}

// TestDF141KeepsWhatIsNotCovered: the set of an absent pack stays while the store is damaged, and in a whole store
// while a record it holds sits in a pack without a set. A crash before publication leaves only staging behind.
func TestDF141KeepsWhatIsNotCovered(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, n := range []int{0, 3} {
		l := newDF141Lab(t, n, 2, 1)
		pack := l.packs(t)[0]
		aside := filepath.Join(t.TempDir(), "pack")
		if err := os.Rename(pack, aside); err != nil {
			t.Fatal(err)
		}
		if rep := l.sync(t); rep.Kept != 1 || rep.Retired != 0 {
			t.Fatalf("sync over a lost pack (%d domains): %+v", n, rep)
		}
		if err := os.Rename(aside, pack); err != nil {
			t.Fatal(err)
		}
		l.exact(t)
	}
	// A file lost under a running store: the pass's mark goes by the locator and calls the store whole.
	for _, n := range []int{0, 3} {
		l := newDF141Lab(t, n, 2, 1)
		s, err := openStoreWith(l.dir, true, true, true)
		if err != nil {
			t.Fatal(err)
		}
		packs := l.packs(t)
		pack := packs[0]
		id := strings.TrimSuffix(filepath.Base(pack), packFileSuffix)
		aside := filepath.Join(t.TempDir(), "pack")
		if err := os.Rename(pack, aside); err != nil {
			t.Fatal(err)
		}
		opt := defaultMaintOptions()
		opt.Repack, opt.Wait = false, time.Minute // it must not touch the packs that are left
		rep, err := s.maintainOnline(context.Background(), opt)
		// The pass may notice by itself, when it needs a manifest of that pack; then no protection step runs.
		if err == nil && (rep.Protect == nil || rep.Protect.Kept != 1 || rep.Protect.Retired != 0) || len(l.setFiles(t, id+packFileSuffix)) == 0 {
			t.Fatalf("a pass over a file lost while serving (%d domains): %v %+v", n, err, rep.Protect)
		}
		os.Rename(aside, pack)
		s.Close()
	}
	l := newDF141Lab(t, 3, 2, 1)
	s, err := OpenStore(l.dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	info, entries, err := loadPackFile(l.packs(t)[0])
	if err != nil {
		t.Fatal(err)
	}
	covered, absent := map[string]bool{info.id: true}, sha256.Sum256([]byte("absent"))
	dead := liveSetFromMap(nil)
	if !s.protExposed(entries[0].sha, dead, nil, nil) || !s.protExposed(absent, liveSetFromMap(map[string]bool{hex.EncodeToString(absent[:]): true}), nil, nil) {
		t.Fatal("a record in a pack without a set, or a live one held nowhere, is not exposed")
	}
	if s.protExposed(entries[0].sha, dead, covered, nil) || s.protExposed(entries[0].sha, dead, nil, covered) || s.protExposed(absent, dead, nil, nil) {
		t.Fatal("a covered, remote or dead record is exposed")
	}
	for _, f := range l.setFiles(t, l.packs(t)[0]) {
		os.Remove(f)
	}
	crash := errors.New("crash")
	testHook = func(p string) {
		if p == "protect-before-publish" {
			panic(crash)
		}
	}
	func() {
		defer func() {
			testHook = nil
			if r := recover(); r != crash {
				t.Fatalf("recovered %v", r)
			}
		}()
		s.protectSync(context.Background(), 0, nil, nil)
	}()
	if n := len(l.setFiles(t, l.packs(t)[0])); n != 0 {
		t.Fatalf("%d files were published before the crash", n)
	}
	if rep := l.sync(t); rep.Encoded.Packs != 1 || rep.Covered != l.status(t).Packs {
		t.Fatalf("sync after the crash: %+v", rep)
	}
}

// TestDF141LongColumns: a pack whose parity does not fit the window is read again in parts and gives the same files.
func TestDF141LongColumns(t *testing.T) {
	g1CDCSpecific(t, "layout")
	l := newDF141Lab(t, 0, 4, 3)
	pack := l.packs(t)[0]
	set := l.setFiles(t, pack)[0]
	want := df141Read(t, set)
	old := protWindow
	defer func() { protWindow = old }()
	protWindow = 3 * 4096
	os.Remove(set)
	rep := l.sync(t)
	if rep.Encoded.Packs != 1 || rep.Encoded.ReadBytes < 2*rep.Encoded.PackBytes-rep.Encoded.PackBytes/8 {
		t.Fatalf("sync: %+v", rep)
	}
	if !bytes.Equal(df141Read(t, set), want) {
		t.Fatal("a windowed encode wrote other bytes")
	}
}

// TestDF141CurrentPacks: packs of every current record form (raw, static, numeric, reference pages and relative records;
// ids that are the root of the index and ids that are the body's digest) come back byte for byte from two of three
// domains after all of them are lost.
func TestDF141CurrentPacks(t *testing.T) {
	useProductionLayout(t)
	g1CDCSpecific(t, "layout")
	walk, r := 0.0, rand.New(rand.NewPCG(5, 141))
	objs := df132Collection(141, 60)
	objs["grid"] = df139Array(400000, 2, 0, true, df139Terrain(400000, 1201))
	objs["walk"] = df139Array(150000, 4, 80, false, func(int) uint64 { walk += r.NormFloat64(); return uint64(int64(walk * 100)) })
	objs["text"], objs["noise"] = b5Text(141, 400<<10), genRandomBytes(141, 300<<10)
	current := df132Store(t, objs)
	s, err := OpenStore(current)
	mustOK(t, err)
	objs["late"] = genRandomBytes(142, 2<<20) // a new upload's pack is rooted
	df130Put(t, s, "late", objs["late"])
	mustOK(t, s.Close())
	legacy := t.TempDir() // written before rooted packs and packref2
	if out, err := exec.Command("tar", "-C", legacy, "-xzf", "testdata/df137/packref1-store.tar.gz").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	codecs, rooted := map[byte]int{}, map[bool]int{}
	for i, dir := range []string{current, legacy} {
		if i == 1 {
			objs = df132Collection(137, 16)
		}
		l := &df141Lab{df120Lab: &df120Lab{dir: dir}}
		base := t.TempDir()
		for i := range 3 {
			l.doms = append(l.doms, filepath.Join(base, fmt.Sprint(i)))
		}
		if err := protectInit(dir, protInitOptions{M: -1, Domains: l.doms, SharedDevice: true}); err != nil {
			t.Fatal(err)
		}
		rep := l.sync(t)
		if rep.Uncovered+len(rep.Bad) != 0 || rep.Covered == 0 {
			t.Fatalf("sync: %+v", rep)
		}
		orig := map[string][]byte{}
		for _, p := range l.packs(t) {
			_, es, err := loadPackFile(p)
			mustOK(t, err)
			for _, e := range es {
				codecs[e.codec]++
			}
			rooted[df130Rooted(t, p)]++
			orig[p] = df141Read(t, p)
			os.Remove(p)
		}
		if err := os.RemoveAll(l.doms[i]); err != nil {
			t.Fatal(err)
		}
		if rep, ok := l.repair(t); !ok || len(rep.RebuiltPacks) == 0 {
			t.Fatalf("repair: %+v", rep)
		}
		for _, p := range l.packs(t) {
			for q, b := range orig { // a rebuilt pack goes to the hot tier
				if filepath.Base(p) == filepath.Base(q) && !bytes.Equal(df141Read(t, p), b) {
					t.Fatalf("%s came back with other bytes", p)
				}
			}
		}
		df132Check(t, dir, objs)
	}
	for _, c := range []byte{packCodecRaw, packCodecStatic, packCodecNum, packCodecRefPage, packCodecRel, packCodecRefPage2, packCodecRel2} {
		if codecs[c] == 0 {
			t.Errorf("no record of codec %d in the fixture: %v", c, codecs)
		}
	}
	if rooted[true] == 0 || rooted[false] == 0 {
		t.Errorf("rooted packs: %v", rooted)
	}
}

// TestDF141RemoteAndBackup: an offloaded pack is named as outside the sets, a managed backup carries the configuration
// but not the sets, and the restored store encodes its own (local) or is refused (domains).
func TestDF141RemoteAndBackup(t *testing.T) {
	r := newDF22Remote(t)
	dir, _ := df38Setup(t, r, "df141/backup", 6, 0)
	dom := filepath.Join(t.TempDir(), "d")
	for _, doms := range [][]string{nil, {dom}} {
		l := &df141Lab{df120Lab: &df120Lab{dir: dir}, doms: doms}
		if err := protectInit(dir, protInitOptions{M: -1, Domains: doms, SharedDevice: true}); err != nil {
			t.Fatal(err)
		}
		rep, st := l.sync(t), l.status(t)
		if rep.RemotePacks == 0 || st.Outside["remote pack bodies"] == 0 {
			t.Fatalf("an offloaded store: %+v %+v", rep, st)
		}
		mustOK(t, os.MkdirAll(filepath.Join(dir, protLocalDir), 0o755))
		mustOK(t, os.WriteFile(filepath.Join(dir, protLocalDir, "marker"), nil, 0o644))
		art, dest := filepath.Join(t.TempDir(), "art"), filepath.Join(t.TempDir(), "dest")
		df38Backup(t, dir, art)
		if _, err := RemoteBackupRestore(RemoteRestoreOptions{Artifact: art, Dest: dest, Mode: "local"}); err != nil {
			t.Fatal(err)
		}
		if !protExists(filepath.Join(dest, protConfigName)) || protExists(filepath.Join(dest, protLocalDir, "marker")) {
			t.Fatal("the backup must carry the configuration and not the sets")
		}
		s, err := OpenStore(dest)
		mustOK(t, err)
		rep, err = s.protectSync(context.Background(), 0, nil, nil)
		s.Close()
		if doms == nil && (err != nil || rep.Encoded.Packs == 0 || rep.Uncovered != 0) || doms != nil && !errors.Is(err, errProtNotOwner) {
			t.Fatalf("sync of the restored store (domains %v): %v %+v", doms, err, rep)
		}
	}
}

// TestDF141BesideAServer: sync, check and status run while clients write, read and delete and passes rewrite packs. A
// full disk stops encoding, not the removal of retired sets.
func TestDF141BesideAServer(t *testing.T) {
	g1CDCSpecific(t, "layout")
	l := newDF141Lab(t, 3, 2, 1)
	s, err := openStoreWith(l.dir, true, true, true)
	mustOK(t, err)
	opt := defaultMaintOptions()
	opt.Wait = time.Minute
	stop := make(chan struct{})
	var wg sync.WaitGroup
	for w := range 3 {
		wg.Go(func() {
			for i := 0; ; i++ {
				select {
				case <-stop:
					return
				default:
				}
				key := fmt.Sprintf("w%d-%d", w, i%7)
				body := genRandomBytes(int64(w*1000+i), 60000)
				if _, err := s.PutObject("b", key, body, "", nil); err != nil {
					t.Errorf("put: %v", err)
					return
				}
				if _, b, err := s.GetObject("b", key); err != nil || !bytes.Equal(b, body) {
					t.Errorf("get %s: %v", key, err)
				}
				if i%3 == 2 {
					s.DeleteObject("b", key)
				}
			}
		})
	}
	wg.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			var rep protRepairReport
			if err := protectRepairFiles(context.Background(), l.dir, nil, false, &rep); err != nil || len(rep.DamagedPacks)+len(rep.DamagedFiles) != 0 {
				t.Errorf("check beside the server: %v %+v", err, rep)
			}
			if _, err := protectStatus(l.dir); err != nil {
				t.Errorf("status beside the server: %v", err)
			}
		}
	})
	for i := range 6 {
		s.sealSegments()
		s.maintPruneHistory(0)
		rep, err := s.maintainOnline(context.Background(), opt)
		if err != nil || rep.Deferred == "" && (rep.Protect == nil || len(rep.Protect.Bad) != 0) {
			t.Errorf("pass %d: %v %+v", i, err, rep.Protect)
		}
	}
	close(stop)
	wg.Wait()
	mustOK(t, s.Close())
	if rep := l.sync(t); rep.Uncovered != 0 || rep.Kept != 0 {
		t.Fatalf("the last sync: %+v", rep)
	}
	if st := l.status(t); st.Covered != st.Packs || st.AbsentPackSets != 0 {
		t.Fatalf("status: %+v", st)
	}
}

// TestDF141FullDisk: at the free-space floor nothing is encoded, and the sets of retired packs still go.
func TestDF141FullDisk(t *testing.T) {
	g1CDCSpecific(t, "layout")
	l := newDF141Lab(t, 0, 2, 1)
	packs := l.packs(t)
	for _, f := range l.setFiles(t, packs[0]) {
		os.Remove(f)
	}
	stale := strings.Repeat("ab", 32)
	set := l.setFiles(t, packs[1])[0]
	name := strings.Replace(filepath.Base(set), strings.TrimSuffix(filepath.Base(packs[1]), packFileSuffix), stale, 1)
	mustOK(t, os.WriteFile(filepath.Join(filepath.Dir(set), name), df141Read(t, set), 0o644))
	s, err := OpenStore(l.dir)
	mustOK(t, err)
	defer s.Close()
	s.space.floor = 1 << 62
	rep, err := s.protectSync(context.Background(), 0, nil, nil)
	if err != nil || rep.SpaceDeferred != 1 || rep.Uncovered != 1 || rep.Encoded.Packs != 0 || rep.Retired != 1 || protExists(filepath.Join(filepath.Dir(set), name)) {
		t.Fatalf("at the floor: %v %+v", err, rep)
	}
}

// df141Meta is a meta with consistent digests for g and columns of zeros and ones.
func df141Meta(g protGeom, first, count int, all bool) *protMeta {
	m := &protMeta{g: g, first: first, count: count, all: all, id: sha256.Sum256([]byte("pack"))}
	m.sums = make([][][32]byte, g.k+g.m)
	for j := range m.sums {
		for s := range g.slices(j) {
			m.sums[j] = append(m.sums[j], sha256.Sum256([]byte{byte(j), byte(s)}))
		}
		m.cols = append(m.cols, protColumnDigest(m.sums[j]))
		if !all && (j < first || j >= first+count) {
			m.sums[j] = nil
		}
	}
	return m
}

// FuzzDF141SetFile: a meta parses only to what marshals back to the same bytes, and no header makes the reader
// allocate or read beyond the file.
func FuzzDF141SetFile(f *testing.F) {
	for _, m := range []*protMeta{
		df141Meta(protGeom{k: 4, m: 2, slice: 16384, size: 200000}, 4, 2, true),
		df141Meta(protGeom{k: 3, m: 1, slice: 4096, size: 30000}, 2, 1, false),
		df141Meta(protGeom{k: 1, m: 0, slice: 4096, size: packFixedBytes}, 0, 1, false),
	} {
		b := m.marshal()
		file := append(slices.Clone(b), make([]byte, m.g.payload(m.first, m.count))...)
		file = append(binary.LittleEndian.AppendUint32(append(file, b...), uint32(len(b))), protTailMagic...)
		if got, err := readProtMeta(bytes.NewReader(file), int64(len(file))); err != nil || !bytes.Equal(got.marshal(), b) {
			f.Fatalf("%+v does not round trip: %v", m.g, err)
		}
		f.Add(file)
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		reseal := func(b []byte) []byte { // let mutations past the seal
			if m, n, err := parseProtFixed(b); err == nil && m != nil && n <= int64(len(b)) {
				b = slices.Clone(b)
				d := sha256.Sum256(b[:n-32])
				copy(b[n-32:], d[:])
			}
			return b
		}
		for _, b := range [][]byte{b, reseal(b)} {
			m, err := readProtMeta(io.NewSectionReader(bytes.NewReader(b), 0, int64(len(b))), int64(len(b)))
			if err != nil {
				continue
			}
			if !m.g.valid() || m.g.fileLen(m.first, m.count, m.all) != int64(len(b)) {
				t.Fatalf("accepted %+v for %d bytes", m, len(b))
			}
			if again, err := parseProtMeta(m.marshal()); err != nil || again.id != m.id {
				t.Fatalf("accepted meta does not round trip: %v", err)
			}
		}
		name := protFileName(hex.EncodeToString(make([]byte, 32)), protGeom{k: 3, m: 1, slice: 4096}, 2)
		if pf, ok := parseProtFileName(string(b)); ok && protFileName(pf.id, protGeom{k: pf.k, m: pf.m, slice: pf.slice}, pf.first) != string(b) {
			t.Fatalf("name %q parsed as %+v", b, pf)
		}
		if _, ok := parseProtFileName(name); !ok {
			t.Fatal("a set file's own name does not parse")
		}
	})
}
