package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	mrand "math/rand"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// df181Damage alters the stored bytes of every copy of a chunk in place.
func df181Damage(t *testing.T, s *Store, sum [32]byte) {
	t.Helper()
	flip := func(path string, off int64) {
		mustOK(t, os.Chmod(path, 0o600))
		f, err := os.OpenFile(path, os.O_RDWR, 0)
		mustOK(t, err)
		b := make([]byte, 1)
		_, err = f.ReadAt(b, off)
		mustOK(t, err)
		b[0]++ // not undone by a second time
		_, err = f.WriteAt(b, off)
		mustOK(t, errors.Join(err, f.Close()))
	}
	n := 0
	if fi, err := os.Stat(s.chunkPath(sum)); err == nil {
		flip(s.chunkPath(sum), fi.Size()/2)
		n++
	}
	st := s.packSnap()
	for _, loc := range st.appendLocs(nil, sum) {
		flip(st.packs[loc.pack].path, int64(loc.off)+st.locEntry(sum, loc).recHdr()+int64(loc.stored)/2)
		n++
	}
	if n == 0 {
		t.Fatalf("no copy of %x", sum[:4])
	}
	if _, err := s.casReadH(sum, nil, &packHandles{}); err == nil {
		t.Fatalf("%x can still be read", sum[:4])
	}
}

func df181Check(t *testing.T, s *Store, root, since archiveRoot) *RootCheck {
	t.Helper()
	var n atomic.Int64
	r, err := s.CheckRoot(context.Background(), root, since, &n)
	mustOK(t, err)
	return r
}

func df181Rows(rng *rand.Rand, n int) []snapshotEntryV1 {
	keys := map[string]bool{}
	for len(keys) < n {
		keys[fmt.Sprintf("d%d/%s%d", rng.IntN(4), strings.Repeat("ab", rng.IntN(5)), rng.IntN(5*n+1))] = true
	}
	if n > 2 {
		keys["é <&>\""] = true // not in the descriptor's plain form
	}
	var out []snapshotEntryV1
	for k := range keys {
		out = append(out, df181Row(rng, k))
	}
	slices.SortFunc(out, func(a, b snapshotEntryV1) int { return strings.Compare(a.Key, b.Key) })
	return out
}

func df181Row(rng *rand.Rand, k string) snapshotEntryV1 {
	sum := sha256.Sum256(df150Bytes(rng, 9))
	return snapshotEntryV1{Key: k, ManifestUUID: newUUIDv7(), ManifestSHA256: hex.EncodeToString(sum[:]), Size: rng.Int64N(1 << 40),
		ETag: []string{hex.EncodeToString(sum[:16]), hex.EncodeToString(sum[:16]) + "-7", ""}[rng.IntN(3)], ContentType: []string{"", "text/plain"}[rng.IntN(2)]}
}

// A descriptor comes back byte for byte out of its difference to any other one. A damaged difference, or one against
// something else, is refused. Manifests come back out of their edits.
func TestDF181Differences(t *testing.T) {
	rng := rand.New(rand.NewPCG(181, 1))
	desc := func(rows []snapshotEntryV1) (snapshotDescriptorV1, []byte) {
		d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: rows}
		f, err := encodeSnapshotDescriptor(d)
		mustOK(t, err)
		return d, f
	}
	for i := range 60 {
		rows := df181Rows(rng, []int{0, 1, 7, 300}[i%4])
		old, oldFrame := desc(rows)
		next := slices.Clone(rows)
		for range rng.IntN(1 + len(next)/4) {
			switch k := rng.IntN(len(next)); rng.IntN(4) {
			case 0:
				next = slices.Delete(next, k, k+1)
			case 1:
				next[k] = df181Row(rng, next[k].Key)
			case 2: // written again: another manifest, nothing else
				next[k].ManifestUUID, next[k].ManifestSHA256 = newUUIDv7(), df181Row(rng, "").ManifestSHA256
			case 3:
				next = append(next, df181Row(rng, fmt.Sprintf("d%d/new%d", rng.IntN(5), rng.IntN(1<<30))))
			}
			slices.SortFunc(next, func(a, b snapshotEntryV1) int { return strings.Compare(a.Key, b.Key) })
			if len(next) == 0 {
				break
			}
		}
		if i%7 == 6 {
			next = df181Rows(rng, 40) // nothing in common
		}
		d, frame := desc(next)
		b, err := encodeSnapDiff(&old, &d, oldFrame, frame)
		mustOK(t, err)
		if len(b) > 400+130*len(next) {
			t.Fatalf("%d bytes for %d entries", len(b), len(next))
		}
		got, gotFrame, err := decodeSnapDiff(b, &old, oldFrame)
		mustOK(t, err)
		if !bytes.Equal(gotFrame, frame) || len(got.Entries) != len(next) {
			t.Fatal("another descriptor")
		}
		if agreed, err := snapAgreed(&old, &d); err != nil {
			t.Fatal(err)
		} else {
			for _, e := range next {
				if agreed[e.ManifestUUID] != slices.Contains(rows, e) {
					t.Fatalf("%q", e.Key)
				}
			}
		}
		for range 30 {
			x := slices.Clone(b)
			if rng.IntN(3) == 0 {
				x = x[:rng.IntN(len(x))]
			} else {
				x[rng.IntN(len(x))] ^= byte(1 + rng.IntN(255))
			}
			if _, _, err := decodeSnapDiff(x, &old, oldFrame); !errors.Is(err, errVolumeArgument) && !errors.Is(err, errVolumeConflict) {
				t.Fatalf("a damaged difference: %v", err)
			}
		}
		if _, _, err := decodeSnapDiff(b, &d, frame); !errors.Is(err, errVolumeConflict) {
			t.Fatalf("against another snapshot: %v", err)
		}
	}
	// Two keys whose common part ends inside a character, and a snapshot of nothing, written as null or as [].
	accents := []snapshotEntryV1{df181Row(rng, "caf\u00e8"), df181Row(rng, "caf\u00e9")}
	for _, rows := range [][]snapshotEntryV1{accents, nil, {}} {
		old, oldFrame := desc(nil)
		d, frame := desc(rows)
		b, err := encodeSnapDiff(&old, &d, oldFrame, frame)
		mustOK(t, err)
		if _, got, err := decodeSnapDiff(b, &old, oldFrame); err != nil || !bytes.Equal(got, frame) {
			t.Fatalf("%v: %v", rows, err)
		}
	}
	// A manifest that rows of the old and of a new key share is not agreed.
	a, _ := desc([]snapshotEntryV1{df181Row(rng, "a")})
	e := a.Entries[0]
	e.Key, e.Size = "b", e.Size+1
	d, _ := desc([]snapshotEntryV1{a.Entries[0], e})
	if g, _ := snapAgreed(&a, &d); g[e.ManifestUUID] {
		t.Fatal("a row that nobody has looked at counts as agreed")
	}

	for i := range 400 {
		base := df150Bytes(rng, rng.IntN(3000))
		want := slices.Clone(base)
		for range rng.IntN(5) {
			at := rng.IntN(len(want) + 1)
			switch rng.IntN(3) {
			case 0:
				want = slices.Insert(want, at, df150Bytes(rng, rng.IntN(90))...)
			case 1:
				want = slices.Delete(want, at, min(len(want), at+rng.IntN(200)))
			case 2:
				copy(want[at:], df150Bytes(rng, 20))
			}
		}
		if i%9 == 8 {
			want = df150Bytes(rng, rng.IntN(300))
		}
		b := appendByteEdits(nil, base, want)
		r := binaryManifestReader{rest: b}
		if got := takeByteEdits(&r, base); r.err != nil || len(r.rest) != 0 || !bytes.Equal(got, want) {
			t.Fatalf("round %d: %v", i, r.err)
		}
		if i%9 != 8 && len(base) > 1500 && len(b) > 700 {
			t.Fatalf("round %d: %d bytes of edits for %d", i, len(b), len(want))
		}
	}
}

// df181Pair is a source and a destination; block refuses requests to the latter.
type df181Pair struct {
	a, b   *Store
	ca, cb syncClientConfig
	block  func(r *http.Request) bool
	seen   []string
	up     int64
}

func df181Servers(t *testing.T, a, b *Store) *df181Pair {
	t.Helper()
	p := &df181Pair{a: a, b: b, ca: df145Serve(t, a)}
	srv, signer := newTestServerAndSignerFor(t, b)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if p.block != nil && p.block(r) {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		atomic.AddInt64(&p.up, max(0, r.ContentLength))
		srv.ServeHTTP(w, r)
	}))
	t.Cleanup(ts.Close)
	p.cb = p.ca
	p.cb.Endpoint, p.cb.Creds = ts.URL, Credentials{AccessKeyID: signer.accessKey, SecretAccessKey: signer.secretKey}
	return p
}

func df181Same(t *testing.T, a, b *Store, id string) {
	t.Helper()
	_, x, err := a.readSnapshotFrame(id)
	mustOK(t, err)
	d, y, err := b.readSnapshotFrame(id)
	mustOK(t, err)
	if !bytes.Equal(x, y) {
		t.Fatal("another descriptor")
	}
	v := &SnapshotView{s: b, d: d}
	for i := range d.Entries {
		if !v.proves(&d.Entries[i]) {
			t.Fatalf("%q does not come out right", d.Entries[i].Key)
		}
	}
}

// Snapshots go as differences: only edits of manifests travel when everything is written again, next to nothing when little
// is, in several messages if they are many. Without a common snapshot, with an old server, or if anything goes wrong on
// the way, the whole snapshot goes, with the same result. No manifest becomes a file of its own.
func TestDF181SnapshotTransfer(t *testing.T) {
	t.Setenv("ZEROS3_SNAPSHOT_CATALOGS", "off") // descriptors; catalogs go by their nodes: TestDF183CatalogTransfer
	rng := rand.New(rand.NewPCG(181, 2))
	a, b := df163Open(t, t.TempDir()), df163Open(t, t.TempDir())
	p := df181Servers(t, a, b)
	mustOK(t, a.CreateBucket("b"))
	put := func(k string, v []byte) {
		_, err := a.PutObject("b", k, v, "text/x", map[string]string{"k": k})
		mustOK(t, err)
	}
	content := map[string][]byte{"long": df150Bytes(rng, 12<<20)}
	for i := range 200 {
		content[fmt.Sprintf("d%d/%03d", i%7, i)] = df150Bytes(rng, 200+rng.IntN(3000))
	}
	write := func() {
		for k, v := range content {
			put(k, v)
		}
	}
	write()
	send := func(id, since string) RootTransferResult {
		t.Helper()
		p.up = 0
		res, err := transferRoot(rootTransferConfig{Source: p.ca, Dest: p.cb, Snapshot: true, ID: id, Since: since, Workers: 2})
		mustOK(t, err)
		if res.Status != "imported" {
			t.Fatalf("%+v", res)
		}
		df181Same(t, a, b, id)
		return res
	}
	s0 := df140Snap(t, a, "b")
	if r := send(s0, ""); r.Since != "" || r.Manifests != 201 {
		t.Fatalf("%+v", r)
	}
	if l, err := os.ReadDir(filepath.Join(b.root, "manifests")); err != nil || len(l) > 1 {
		t.Fatalf("%d manifests are files of their own (%v)", len(l), err)
	}

	batch := snapManifestBatch
	defer func() { snapManifestBatch = batch }()
	snapManifestBatch = 20 << 10
	write() // the same content under new manifests
	content["d1/new"] = df150Bytes(rng, 4000)
	put("d1/new", content["d1/new"])
	s1 := df140Snap(t, a, "b")
	r := send(s1, "")
	if r.Since != s0 || r.Manifests != 202 || r.Bytes < 4000 || r.Bytes > 5000 || p.up > 50_000 {
		t.Fatalf("%+v, %d bytes up", r, p.up)
	}
	snapManifestBatch = batch
	put("d2/002", []byte("edited"))
	long := slices.Insert(slices.Clone(content["long"]), 4<<20, []byte("in the middle")...)
	put("long", long)
	mustOK(t, a.DeleteObject("b", "d3/003"))
	s2 := df140Snap(t, a, "b")
	if r = send(s2, ""); r.Since != s1 || r.Manifests != 2 || p.up-r.Bytes > 12_000 {
		t.Fatalf("%+v, %d bytes up", r, p.up)
	}
	if r, err := transferRoot(rootTransferConfig{Source: p.ca, Dest: p.cb, Snapshot: true, ID: s2, Workers: 1}); err != nil || r.Status != "present" {
		t.Fatalf("%+v %v", r, err)
	}

	// Messages that are not what they say. Many small edits cannot stand for more than one message holds.
	msg := func(n int, rec ...byte) []byte {
		out := append([]byte(snapManMagic), 0, byte(n))
		for range n {
			out = append(out, rec...)
		}
		return out
	}
	huge := binary.AppendUvarint(nil, 60<<20)
	for i, m := range [][]byte{nil, []byte("ZSSM"), msg(1, 0, 2, '{', '}'), msg(1, 0, 9, 'x'), msg(1, 1, 3, 4, 0, 0), msg(1, 255), msg(9, append([]byte{1, byte(len(huge))}, huge...)...)} {
		if _, err := b.snapshotImportDiff("manifests", s2, m); !errors.Is(err, errVolumeArgument) || i == 6 && !strings.Contains(err.Error(), "too many") {
			t.Fatalf("message %d: %v", i, err)
		}
	}

	// The named snapshot is gone at the source, or at the destination: another one, or the whole.
	put("d4/004", []byte("again"))
	s3 := df140Snap(t, a, "b")
	mustOK(t, a.deleteSnapshot(s1))
	if r = send(s3, s1); r.Since != s2 {
		t.Fatalf("%+v", r)
	}
	put("d4/004", []byte("and again"))
	s4 := df140Snap(t, a, "b")
	mustOK(t, b.deleteSnapshot(s0))
	if r = send(s4, s0); r.Since != "" {
		t.Fatalf("%+v", r)
	}
	// Every step of a difference refused in turn.
	for i, part := range []string{"import=manifests&since", "import=snapshot&since", "/snapshot/list"} {
		put("d5/005", fmt.Appendf(nil, "round %d", i))
		id := df140Snap(t, a, "b")
		hit := 0
		p.block = func(r *http.Request) bool {
			if strings.Contains(r.RequestURI, part) {
				hit++
				return true
			}
			return false
		}
		r = send(id, "")
		if p.block = nil; r.Since != "" || hit == 0 {
			t.Fatalf("%s: %+v", part, r)
		}
	}
	// A server from before.
	put("d5/005", []byte("old"))
	id := df140Snap(t, a, "b")
	sd, err := discoverZeroS3Sync(p.ca)
	mustOK(t, err)
	dd := sd
	dd.Replica = 0
	if r, err := transferSnapshot(rootTransferConfig{Source: p.ca, Dest: p.cb, Snapshot: true, ID: id, Workers: 1}, sd, dd); err != nil || r.Status != "imported" || r.Since != "" {
		t.Fatalf("%+v %v", r, err)
	}
	df181Same(t, a, b, id)

	// The destination's older snapshot is under the same ID, but another one.
	put("d6/006", []byte("x"))
	id = df140Snap(t, a, "b")
	d, _, err := a.readSnapshotFrame(id)
	mustOK(t, err)
	d.SnapshotID, d.Entries = newUUIDv7(), slices.Clone(d.Entries)
	mustOK(t, a.publishSnapshot(d))
	d.Entries = d.Entries[1:]
	keep := d.SnapshotID
	mustOK(t, b.publishSnapshot(d))
	if r = send(id, keep); r.Since != "" {
		t.Fatalf("%+v", r)
	}
	mustOK(t, b.deleteSnapshot(keep))
	df145Verify(t, b)
}

// A check reads what a root needs, or with since only the rest; it finds exactly what was damaged, in chunks, map nodes and
// manifests; a mend replaces that and nothing else.
func TestDF181CheckAndMend(t *testing.T) {
	rng := rand.New(rand.NewPCG(181, 3))
	a, b := df163Open(t, t.TempDir()), df163Open(t, t.TempDir())
	p := df181Servers(t, a, b)
	x := df179Make(t, a, rng)
	c1 := df179Take(t, a, "", x.members...)
	x.step(t, rng)
	c2 := df179Take(t, a, c1.Series)
	c := replicaConfig{Source: p.ca, Dest: p.cb, Series: c1.Series, Workers: 2, Verify: "new"}
	res, err := updateReplica(c)
	mustOK(t, err)
	if len(res.Sent) != 2 || len(res.Checked) != 2 || res.Checked[0].Since != 0 || res.Checked[1].Since != 1 {
		t.Fatalf("%+v", res)
	}

	needs := func(m *CaptureMember) map[[32]byte]bool { // what the export of the member would hold
		out := map[[32]byte]bool{}
		var l []bundleChunkDesc
		var err error
		switch m.Kind {
		case "snapshot":
			pl, perr := b.planBundleSnapshot(m.ID)
			l, err = pl.plan, perr
		case "volume":
			r, rerr := b.VolumeRootAt(m.ID, m.Generation)
			mustOK(t, rerr)
			l, err = b.volNeeds(r, nil)
		case "tree":
			r, rerr := b.FileTreeRootAt(m.ID, m.Generation)
			mustOK(t, rerr)
			l, err = b.ftNeeds(r, nil)
		}
		mustOK(t, err)
		for _, x := range l {
			out[x.sha] = true
		}
		return out
	}
	for i := range c2.Members {
		m, old := &c2.Members[i], &c1.Members[i]
		now, was := needs(m), needs(old)
		full, part := df181Check(t, b, m.root(), archiveRoot{}), df181Check(t, b, m.root(), old.root())
		chunks := int64(len(now))
		if m.Kind == "snapshot" {
			chunks += full.Nodes
		}
		if full.Damage+part.Damage > 0 || full.Commitment != m.Commitment || full.Chunks != chunks || full.StoreID != b.formatSnapshot().StoreID {
			t.Fatalf("%s: %+v, %d chunks expected", m.Name, full, chunks)
		}
		fresh := 0
		var old1, new1 [][32]byte
		for sum := range now {
			if was[sum] {
				old1 = append(old1, sum)
			} else {
				fresh++
				new1 = append(new1, sum)
			}
		}
		if m.Kind == "snapshot" {
			fresh += int(part.Nodes)
		}
		if part.Chunks != int64(fresh) || part.Bytes >= full.Bytes {
			t.Fatalf("%s: %+v, %d of %d chunks are new", m.Name, part, fresh, len(now))
		}
		// Damage in what is shared is seen by the full check alone, in what is new by both.
		for k, sum := range [][32]byte{old1[rng.IntN(len(old1))], new1[rng.IntN(len(new1))]} {
			df181Damage(t, b, sum)
			full, part := df181Check(t, b, m.root(), archiveRoot{}), df181Check(t, b, m.root(), old.root())
			if full.Damage != 1 || full.Damaged[0].SHA256 != hex.EncodeToString(sum[:]) || part.Damage != int64(k) {
				t.Fatalf("%s, %d: %+v, %+v", m.Name, k, full, part)
			}
			before := b.packSnap()
			n, err := mendRoot(context.Background(), p.ca, p.cb, full)
			mustOK(t, err)
			if n != 1 || b.packSnap() != before {
				t.Fatalf("%d chunks mended", n)
			}
			if again := df181Check(t, b, m.root(), archiveRoot{}); again.Damage != 0 {
				t.Fatalf("%+v", again)
			}
			if n, err = mendRoot(context.Background(), p.ca, p.cb, full); err != nil || n != 0 {
				t.Fatalf("a healthy copy was replaced: %d, %v", n, err)
			}
		}
	}

	// The root node of a tree and a manifest hide what lies below them; an update with mend goes on until all is well.
	r, err := b.FileTreeRootAt(c2.Members[2].ID, c2.Members[2].Generation)
	mustOK(t, err)
	top := r.refs()[0].sum
	below := df181Below(t, b, r.refs()[0])
	df181Damage(t, b, top)
	if len(below) > 0 {
		df181Damage(t, b, below[0])
	}
	d, err := b.readSnapshot(c2.Members[1].ID)
	mustOK(t, err)
	e := d.Entries[len(d.Entries)/2]
	msum, _ := decodeHexSHA256(e.ManifestSHA256)
	df181Damage(t, b, msum)
	if full := df181Check(t, b, c2.Members[1].root(), archiveRoot{}); full.Damage != 1 || len(full.Manifests) != 1 || full.Manifests[0][1] != 1 {
		t.Fatalf("%+v", full)
	}
	c.Verify, c.Record = "full", filepath.Join(t.TempDir(), "r")
	if _, err := updateReplica(c); !errors.Is(err, errReplicaDamage) {
		t.Fatalf("%v", err)
	}
	if rec, err := readReplicaRecord(c.Record, c.Series); err != nil || len(rec.Proofs) != 0 {
		t.Fatalf("damage was recorded as a proof: %+v %v", rec, err)
	}
	c.Mend = true
	res, err = updateReplica(c)
	mustOK(t, err)
	if len(res.Sent) != 0 || len(res.Checked) != 1 || res.Checked[0].Damage != 0 || res.Checked[0].Mended < 2 {
		t.Fatalf("%+v", res.Checked)
	}
	if rec, err := readReplicaRecord(c.Record, c.Series); err != nil || len(rec.Proofs) != 1 {
		t.Fatalf("%+v %v", rec, err)
	}
	df145Verify(t, b)

	// A map of several levels: everything below its root is read, and since a write only the path to it.
	img := df150Bytes(rng, 12<<20)
	for i := 0; i < len(img); i += 8192 {
		clear(img[i : i+4096]) // so that every block is a row of its own
	}
	v, err := b.VolumeImport(bytes.NewReader(img), int64(len(img)), VolumeGeometry{4096, 16})
	mustOK(t, err)
	w, err := b.VolumeOpenWriter(v.Volume, 0)
	mustOK(t, err)
	_, err = w.WriteAt(df150Bytes(rng, 700_000), 1<<20)
	mustOK(t, err)
	_, err = w.Commit()
	mustOK(t, errors.Join(err, w.Close()))
	for gen := uint64(1); gen <= 2; gen++ {
		r, err := b.VolumeRootAt(v.Volume, gen)
		mustOK(t, err)
		l, err := b.volNeeds(r, nil)
		mustOK(t, err)
		if c := df181Check(t, b, archiveRoot{Kind: "volume", ID: v.Volume, Generation: gen}, archiveRoot{}); c.Damage != 0 || c.Chunks != int64(len(l)) || c.Nodes < 5 {
			t.Fatalf("%+v, %d chunks expected", c, len(l))
		}
	}
	if c := df181Check(t, b, archiveRoot{Kind: "volume", ID: v.Volume}, archiveRoot{Generation: 1}); c.Bytes < 700_000 || c.Bytes > 900_000 {
		t.Fatalf("%+v", c)
	}
	if c := df181Check(t, b, archiveRoot{Kind: "volume", ID: v.Volume, Generation: 1}, archiveRoot{Generation: 1}); c.Chunks != 0 {
		t.Fatalf("%+v", c)
	}

	// A frame that is not what it says changes nothing.
	for _, body := range [][]byte{nil, []byte("ZSBK"), appendBulkHeader(nil, bulkKindData, 1, 5)} {
		if resp, _, err := p.cb.signAndDo(context.Background(), http.MethodPost, zeros3RootMendPath, body, nil); err != nil || resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("%v %v", resp, err)
		}
	}
	for _, q := range []string{"", "tree=" + c1.Series + "&volume=" + c1.Series, "tree=x", "tree=" + c1.Series + "&since=x", "snapshot=" + newUUIDv7(), "tree=" + newUUIDv7(),
		"tree=" + c1.Series + "&since=77", "snapshot=" + c1.Members[1].ID + "&since=" + newUUIDv7()} {
		if resp, _, err := p.cb.signAndDo(context.Background(), http.MethodGet, zeros3RootCheckPath+"?"+q, nil, nil); err != nil || resp.StatusCode != 400 && resp.StatusCode != 404 {
			t.Fatalf("%s: %v %v", q, resp, err)
		}
	}
	if len(b.vols.readers) != 0 || len(b.snapPins) != 0 {
		t.Fatalf("holds are left: %v %v", b.vols.readers, b.snapPins)
	}
}

// df181Below lists the nodes directly below a tree's node.
func df181Below(t *testing.T, s *Store, ref volRef) (out [][32]byte) {
	t.Helper()
	p, err := s.volParse(ref, volGeo{}, nil)
	mustOK(t, err)
	for _, n := range p.nodes {
		out = append(out, n.sum)
	}
	return out
}

// Objects that a store keeps as optimized bodies without their chunks are proved by their content.
func TestDF181CheckBodies(t *testing.T) {
	rng := rand.New(rand.NewPCG(181, 4))
	l := newAuthLab(t)
	old := df150Bytes(rng, 900_000)
	next := slices.Concat(old[:400_000], []byte("edit"), old[400_000:])
	l.put("one", old)
	l.put("two", next)
	id := df140Snap(t, l.s, "b")
	if rep := b8Optimize(t, l, OptimizePolicy{Profile: "archive"}); rep.Failed != 0 {
		t.Fatalf("%+v", rep.Changes)
	}
	l.reclaim()
	gone := 0
	for _, c := range l.man("one").Chunks {
		if sum, _ := decodeHexSHA256(c.SHA256); !l.s.knownPresent(sum, int(c.Length)) {
			gone++
		}
	}
	if gone == 0 {
		t.Fatal("every chunk is still there")
	}
	if r := df181Check(t, l.s, archiveRoot{Kind: "snapshot", ID: id}, archiveRoot{}); r.Damage != 0 || r.Bytes < 900_000 {
		t.Fatalf("%+v", r)
	}
	// The live objects go; the snapshot alone keeps the bodies.
	mustOK(t, l.s.DeleteObject("b", "one"))
	mustOK(t, l.s.DeleteObject("b", "two"))
	if r := df181Check(t, l.s, archiveRoot{Kind: "snapshot", ID: id}, archiveRoot{}); r.Damage != 0 {
		t.Fatalf("%+v", r)
	}
	sha, _ := decodeHexSHA256(func() string {
		d, err := l.s.readSnapshot(id)
		mustOK(t, err)
		v := &SnapshotView{s: l.s, d: d}
		f, err := v.open(&d.Entries[0])
		mustOK(t, err)
		return f.sm.man.ObjectSHA256
	}())
	rec, err := l.s.authLoad(sha)
	mustOK(t, err)
	comps, err := l.s.authRecordChunks(rec)
	mustOK(t, err)
	hit := false
	for _, c := range comps {
		if sum, _ := decodeHexSHA256(c.SHA256); l.s.knownPresent(sum, int(c.Length)) {
			df181Damage(t, l.s, sum)
			hit = true
			break
		}
	}
	if r := df181Check(t, l.s, archiveRoot{Kind: "snapshot", ID: id}, archiveRoot{}); !hit || r.Damage == 0 {
		t.Fatalf("%v %+v", hit, r)
	}
}

// What only a protection set can still decode is served, but a check calls it damaged.
func TestDF181CheckProtected(t *testing.T) {
	g1CDCSpecific(t, "layout")
	l := newDF141Lab(t, 0, 8, 2)
	s, _ := df157Serve(t, l.dir)
	root := archiveRoot{Kind: "snapshot", ID: df140Snap(t, s, "b")}
	if r := df181Check(t, s, root, archiveRoot{}); r.Damage != 0 {
		t.Fatalf("%+v", r)
	}
	pack := l.packs(t)[0]
	df141Overwrite(t, pack, int64(len(df141Read(t, pack))/3), make([]byte, 9000))
	r := df181Check(t, s, root, archiveRoot{})
	if n := df157Exact(t, s, l.roots); n != 0 || len(r.Damaged) == 0 {
		t.Fatalf("%d objects cannot be read, %+v", n, r)
	}
	mustOK(t, s.Close())
}

// A replica follows its source through pruning, interruption and deletions, keeps older captures restorable, proves each
// one, and refuses what only looks like progress.
func TestDF181Replica(t *testing.T) {
	rng := rand.New(rand.NewPCG(181, 5))
	dirA, host := t.TempDir(), t.TempDir()
	a, err := openStoreWith(dirA, true, true, true)
	mustOK(t, err)
	b := df163Open(t, t.TempDir())
	p := df181Servers(t, a, b)
	x := df179Make(t, a, rng)
	var want []map[string]string
	series := ""
	take := func() {
		t.Helper()
		c := df179Take(t, a, series, x.members[:len(x.members)*(1-min(len(want), 1))]...)
		series = c.Series
		dir := filepath.Join(host, fmt.Sprint("a", len(want)))
		_, err := a.CaptureRestore(series, c.Generation, dir, nil, false)
		mustOK(t, err)
		want = append(want, df179Dir(t, dir))
		x.step(t, rng)
	}
	take()
	take()
	c := replicaConfig{Source: p.ca, Dest: p.cb, Series: series, Workers: 2, Verify: "new", Record: filepath.Join(host, "record.json")}
	status := func(state string, missing ...uint64) ReplicaStatus {
		t.Helper()
		st, err := replicaStatus(c)
		mustOK(t, err)
		if st.State != state || !slices.Equal(st.Missing, missing) {
			t.Fatalf("%+v, want %s %v", st, state, missing)
		}
		return st
	}
	update := func(sent int, since ...uint64) ReplicaUpdated {
		t.Helper()
		r, err := updateReplica(c)
		mustOK(t, err)
		var got []uint64
		for _, x := range r.Checked {
			got = append(got, x.Since)
		}
		if len(r.Sent) != sent || !slices.Equal(got, since) || r.Status.State != "current" {
			t.Fatalf("%+v", r)
		}
		return r
	}
	status("absent", 1, 2)
	update(2, 0, 1)
	if st := status("current"); st.Proven.Generation != 2 || st.Proven.Since != 1 || !st.Proven.OldestRead.Before(st.Proven.At) || st.Proven.OldestRead.IsZero() || st.LagSeconds != 0 {
		t.Fatalf("%+v", st)
	}
	update(0)

	// Cut at every kind of request, with collections between the attempts: what is visible is always whole.
	take()
	take()
	status("behind", 3, 4)
	for try, n := 0, 0; ; try++ {
		p.block = func(r *http.Request) bool {
			n++
			return n > 6 && rng.IntN(12) == 0
		}
		_, err := updateReplica(c)
		if p.block = nil; err == nil {
			break
		}
		if try > 100 {
			t.Fatal(err)
		}
		h, err := b.CaptureHistory(series)
		mustOK(t, err)
		if got, err := b.CaptureVerify(series, h.head().Generation); err != nil || len(got.Missing) > 0 {
			t.Fatalf("%+v %v", got, err)
		}
		if try%2 == 0 {
			_, err := b.maintainOnline(context.Background(), MaintOptions{GC: true, Repack: true, MaxLivePercent: 90, TargetBytes: 1 << 20})
			mustOK(t, err)
		}
	}
	if st := status("current"); st.Proven.Generation != 4 {
		t.Fatalf("%+v", st)
	}

	// The source prunes what the replica stands on; the next capture's roots still name it.
	take()
	c4, err := a.CaptureAt(series, 4, false)
	mustOK(t, err)
	_, err = a.CapturePrune(series, 1)
	mustOK(t, err)
	mustOK(t, a.FileTreeDeleteGeneration(x.tree, c4.Members[2].Generation))
	st := status("behind", 5)
	if !slices.Equal(st.Retained, []uint64{1, 2, 3, 4}) {
		t.Fatalf("%+v", st)
	}
	update(1, 4)
	mustOK(t, a.Close())
	mustOK(t, os.RemoveAll(dirA))
	for i := range want {
		dir := filepath.Join(host, fmt.Sprint("b", i))
		_, err := b.CaptureRestore(series, uint64(i+1), dir, nil, false)
		mustOK(t, err)
		if got := df179Dir(t, dir); !equalMaps(got, want[i]) {
			t.Fatalf("capture %d is restored differently", i+1)
		}
	}
	df145Verify(t, b)
}

// Pruning at the source keeps the chain of parents as long as no generation of a member is missing in it.
func TestDF181Prune(t *testing.T) {
	rng := rand.New(rand.NewPCG(181, 6))
	host := t.TempDir()
	a, b := df163Open(t, t.TempDir()), df163Open(t, t.TempDir())
	p := df181Servers(t, a, b)
	mustOK(t, a.CreateBucket("b"))
	put := func(i int) {
		_, err := a.PutObject("b", fmt.Sprint("k", i), df150Bytes(rng, 50_000), "", nil)
		mustOK(t, err)
	}
	put(0)
	series := df179Take(t, a, "", CaptureMember{Name: "docs", Kind: "snapshot", Bucket: "b"}).Series
	c := replicaConfig{Source: p.ca, Dest: p.cb, Series: series, Workers: 2, Verify: "new", Record: filepath.Join(host, "r")}
	up := func(sent int) (ReplicaUpdated, error) {
		r, err := updateReplica(c)
		if err == nil && len(r.Sent) != sent {
			t.Fatalf("%+v", r)
		}
		return r, err
	}
	_, err := up(1)
	mustOK(t, err)
	for i := range 3 {
		put(i + 1)
		df179Take(t, a, series)
	}
	mustOK(t, func() error { _, err := a.CapturePrune(series, 3); return err }())
	r, err := up(3) // 2, 3 and 4; 2 names 1 as its parent
	mustOK(t, err)
	if !slices.Equal(r.Status.Retained, []uint64{1}) {
		t.Fatalf("%+v", r.Status)
	}
	put(5)
	df179Take(t, a, series)
	put(6)
	df179Take(t, a, series)
	c.Latest, c.Keep = true, 2
	r, err = up(1)
	mustOK(t, err)
	if r.Status.State != "current" || !slices.Equal(r.Status.Skipped, []uint64{2, 3, 5}) || r.Pruned.Captures != 3 || r.Status.Replica.Captures != 2 || r.Status.Proven.Generation != 6 {
		t.Fatalf("%+v %+v", r.Status, r.Pruned)
	}
	c.FullEvery = time.Hour // capture 1, the only one read completely, is gone; the proof still knows when that was
	if r, err = up(0); err != nil || len(r.Checked) != 0 {
		t.Fatalf("%+v %v", r, err)
	}
	c.FullEvery = time.Nanosecond
	if r, err = up(0); err != nil || len(r.Checked) != 1 || r.Checked[0].Since != 0 || r.Status.Proven.OldestRead != r.Status.Proven.At {
		t.Fatalf("%+v %v", r, err)
	}
	c.FullEvery = 0
	put(7)
	df179Take(t, a, series)
	put(8)
	df179Take(t, a, series)
	mustOK(t, func() error { _, err := a.CapturePrune(series, 1); return err }())
	if _, err = up(1); err == nil || !strings.Contains(err.Error(), "no longer has generation 6") {
		t.Fatalf("a gap was bridged: %v", err)
	}

	// A member deleted at the replica is noticed, and comes back.
	at, err := b.CaptureAt(series, 0, false)
	mustOK(t, err)
	d := df163Open(t, t.TempDir())
	q := df181Servers(t, b, d) // the replica feeds another one: any server that has the series can
	c2 := replicaConfig{Source: q.ca, Dest: q.cb, Series: series, Workers: 1, Verify: "new"}
	_, err = updateReplica(c2)
	mustOK(t, err)
	mustOK(t, d.deleteSnapshot(at.Members[0].ID))
	if st, err := replicaStatus(c2); err != nil || st.State != "incomplete" {
		t.Fatalf("%+v %v", st, err)
	}
	if _, err := c2.checkCaptureAt(at.Generation, 0); err == nil {
		t.Fatal("a capture without its member was proven")
	}
	r, err = updateReplica(c2)
	mustOK(t, err)
	if len(r.Sent) != 1 || len(r.Checked) != 1 || r.Checked[0].Damage != 0 {
		t.Fatalf("%+v", r)
	}
	if st, err := replicaStatus(c2); err != nil || st.State != "current" {
		t.Fatalf("%+v %v", st, err)
	}
	// The source is set back: the replica is ahead and stays as it is. Then it goes another way.
	mustOK(t, b.FileTreeDelete(series))
	if _, err := updateReplica(c2); err == nil || !strings.Contains(err.Error(), "no captures") {
		t.Fatalf("%v", err)
	}
	put(9)
	_, err = b.PutObject("b", "x", nil, "", nil)
	if errors.Is(err, errNoSuchBucket) {
		err = b.CreateBucket("b")
	}
	mustOK(t, err)
	df181Fresh(t, b, series)
	if _, err := updateReplica(c2); err == nil || !strings.Contains(err.Error(), "ahead") {
		t.Fatalf("%v", err)
	}
	for range at.Generation - 1 {
		df179Take(t, b, series)
	}
	if st, err := replicaStatus(c2); err != nil || st.State != "diverged" {
		t.Fatalf("%+v %v", st, err)
	}
	if _, err := updateReplica(c2); err == nil || !strings.Contains(err.Error(), "diverged") {
		t.Fatalf("%v", err)
	}
	if got, err := d.CaptureVerify(series, at.Generation); err != nil || got.Commitment != at.Commitment {
		t.Fatalf("%+v %v", got, err)
	}
}

func df181Fresh(t *testing.T, s *Store, series string) {
	t.Helper()
	_, err := s.CaptureTake(CaptureRequest{Version: 1, Series: series, New: true, Name: "app", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "docs", Kind: "snapshot", Bucket: "b"}}}, nil)
	mustOK(t, err)
}

// A stream whose last segment is full, with its index ended, but not in the catalog yet, is whole: nothing is reported or
// repaired, and the next append goes on. A capture beside a writer finds this moment now and then. An index of such a segment
// that is wrong is still reported.
func TestDF181StreamBeforeItsRow(t *testing.T) {
	l := newDF177Lab(t)
	data := df177Lines(mrand.New(mrand.NewSource(181)), 1500)
	c := l.client("s")
	writes := 0
	c.cfg.HTTPClient = &http.Client{Transport: &df177Break{http.DefaultTransport, func(r *http.Request) bool {
		if r.Method == http.MethodPut && strings.Contains(r.URL.String(), "catalog") {
			writes++
		}
		return writes >= 3 // the header, the first segment, and not the second
	}, false}}
	if _, err := c.append(context.Background(), bytes.NewReader(data), df177Config()); err == nil {
		t.Fatal("nothing was cut")
	}
	st, err := l.client("s").status(context.Background())
	mustOK(t, err)
	for _, repair := range []bool{false, true} {
		v, err := l.client("s").verify(context.Background(), repair)
		mustOK(t, err)
		if len(v.Problems) > 0 || v.Repaired != 0 || v.Segments != 2 || v.Bytes != st.End || v.Indexed != st.End {
			t.Fatalf("%+v, the stream ends at %d", v, st.End)
		}
	}
	cat, err := l.client("s").catalog(context.Background())
	mustOK(t, err)
	key := l.client("s").key("idx", cat.end)
	idx := l.get(key)
	put := func(b []byte) {
		resp, _, err := l.cfg.signAndDo(context.Background(), http.MethodPut, syncObjectPath("b", key), b, nil)
		mustOK(t, err)
		if resp.StatusCode != http.StatusOK {
			t.Fatal(resp.Status)
		}
	}
	bad := bytes.Clone(idx)
	bad[len(bad)-40] ^= 1
	put(bad)
	if v, err := l.client("s").verify(context.Background(), false); err == nil && len(v.Problems) != 1 {
		t.Fatalf("%+v", v)
	}
	put(idx)
	run := df177Config()
	run.At = st.End
	l.add("s", data[st.End:], run)
	l.check("s", data, 1, 1500)
	l.verified("s", 0)
}

// The record is believed only about the store and the captures it names.
func TestDF181Record(t *testing.T) {
	path := filepath.Join(t.TempDir(), "r")
	id := newUUIDv7()
	r, err := readReplicaRecord(path, id)
	mustOK(t, err)
	h := &CaptureHistory{StoreID: "s", Series: id, Generations: []CaptureGeneration{{1, "a", time.Now()}, {2, "b", time.Now()}, {4, "d", time.Now()}}}
	r.about(h)
	at := time.Now().UTC().Add(-time.Hour)
	r.add(&ReplicaProof{Generation: 1, Commitment: "a", At: at})
	r.add(&ReplicaProof{Generation: 2, Commitment: "b", At: time.Now(), Since: 1})
	r.add(&ReplicaProof{Generation: 4, Commitment: "d", At: time.Now(), Since: 2})
	r.add(&ReplicaProof{Generation: 2, Commitment: "b", At: time.Now(), Since: 1})
	mustOK(t, r.write(path))
	r, err = readReplicaRecord(path, id)
	mustOK(t, err)
	r.about(h)
	if last := r.newest(); last.Generation != 4 || !last.OldestRead.Equal(at) || len(r.Proofs) != 3 {
		t.Fatalf("%+v", r)
	}
	h.Generations[2].Commitment = "other"
	h.Generations = h.Generations[1:]
	r.about(h)
	if last := r.newest(); last.Generation != 2 || !last.OldestRead.Equal(at) || len(r.Proofs) != 1 {
		t.Fatalf("%+v", r)
	}
	r.add(&ReplicaProof{Generation: 4, At: time.Now(), Since: 3})
	if last := r.newest(); !last.OldestRead.IsZero() {
		t.Fatalf("a proof over nothing: %+v", last)
	}
	h.StoreID = "another"
	if r.about(h); len(r.Proofs) != 0 || r.Replica != "another" {
		t.Fatalf("%+v", r)
	}
	if _, err := readReplicaRecord(path, newUUIDv7()); err == nil {
		t.Fatal("the record of another series was taken")
	}
	mustOK(t, os.WriteFile(path, []byte("{}"), 0o600))
	if _, err := readReplicaRecord(path, id); err == nil {
		t.Fatal("something else was taken for a record")
	}
}

func FuzzDF181Parsers(f *testing.F) {
	rng := rand.New(rand.NewPCG(181, 9))
	rows := df181Rows(rng, 5)
	old := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: "01a2aa04-8dd7-726d-bfc8-7ee2e4b1b234", Entries: rows}
	oldFrame, err := encodeSnapshotDescriptor(old)
	if err != nil {
		f.Fatal(err)
	}
	d := old
	d.Entries = append(slices.Clone(rows[1:4]), df181Row(rng, "zz"))
	d.Entries[1].Size++
	frame, _ := encodeSnapshotDescriptor(d)
	b, err := encodeSnapDiff(&old, &d, oldFrame, frame)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(b)
	base := bytes.Repeat([]byte("manifest"), 20)
	f.Add(appendByteEdits(nil, base, append([]byte("x"), base[9:]...)))
	f.Add(binary.AppendUvarint(nil, 1<<25))
	f.Fuzz(func(t *testing.T, b []byte) {
		if d, frame, err := decodeSnapDiff(b, &old, oldFrame); err == nil {
			if again, err := encodeSnapshotDescriptor(d); err != nil || !bytes.Equal(again, frame) {
				t.Fatal("a descriptor that is not its frame")
			}
		}
		r := binaryManifestReader{rest: b}
		if out := takeByteEdits(&r, base); r.err == nil && len(out) > maxBundleManifest {
			t.Fatal("too long")
		}
	})
}
