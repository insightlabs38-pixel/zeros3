package main

// DF78: seam-aware multipart assembly. The canonical oracle is an ordinary
// ingest of the independently concatenated bytes: the completed object must
// have exactly its chunk list and object SHA-256, whatever the seams.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// df78Body returns n bytes of the given family: novel (random), zero (only
// maximum-length cuts), text (low-entropy repeats with content cuts).
func df78Body(family string, seed uint64, n int) []byte {
	switch family {
	case "zero":
		return make([]byte, n)
	case "text":
		r := rand.New(rand.NewPCG(seed, 78))
		words := []string{"alpha ", "beta ", "gamma ", "delta\n", "epsilon ", "zeta, ", "eta ", "theta.\n"}
		var b bytes.Buffer
		for b.Len() < n {
			b.WriteString(words[r.IntN(len(words))])
			if r.IntN(64) == 0 {
				fmt.Fprintf(&b, "%d ", r.Uint32())
			}
		}
		return b.Bytes()[:n]
	}
	return df57Body(seed, n)
}

// df78Oracle is the canonical chunk list and digest of body ingested whole.
func df78Oracle(t testing.TB, body []byte) ingestResult {
	t.Helper()
	store, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ing, err := store.ingestStream(bytes.NewReader(body), false, ingestOptions{size: int64(len(body))})
	if err != nil {
		t.Fatal(err)
	}
	if err := ing.finishIngest(); err != nil {
		t.Fatal(err)
	}
	return ing
}

func df78Complete(t testing.TB, store *Store, key string, parts [][]byte) manifestV1 {
	t.Helper()
	id, err := store.CreateMultipartUpload("b", key, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	var done []completedPart
	for i, p := range parts {
		etag, err := store.UploadPart("b", key, id, i+1, p)
		if err != nil {
			t.Fatal(err)
		}
		done = append(done, completedPart{PartNumber: i + 1, ETag: etag})
	}
	_, man, err := store.CompleteMultipartUpload("b", key, id, done)
	if err != nil {
		t.Fatal(err)
	}
	return man
}

// df78Check asserts that the completed object key (bucket b) is canonical: its
// length, digest and chunk list are those of body ingested whole, and it reads
// back exactly. In the retire-all lane the commit hook may have retired the
// object's CDC chunks onto an authoritative body; the object is then read
// through that body and only the physical check (the stored chunks reproduce
// the object) is left out, because those chunks are gone (checked, not assumed).
func df78Check(t *testing.T, store *Store, name string, body []byte, man manifestV1) {
	t.Helper()
	want := df78Oracle(t, body)
	if man.TotalLength != int64(len(body)) || man.ObjectSHA256 != hex.EncodeToString(want.objSHA256[:]) {
		t.Fatalf("%s: size/digest %d %s, want %d %x", name, man.TotalLength, man.ObjectSHA256, len(body), want.objSHA256)
	}
	if len(man.Chunks) != len(want.chunks) {
		t.Fatalf("%s: %d chunks, canonical %d", name, len(man.Chunks), len(want.chunks))
	}
	for i := range man.Chunks {
		if man.Chunks[i] != want.chunks[i] {
			t.Fatalf("%s: chunk %d = %v, canonical %v", name, i, man.Chunks[i], want.chunks[i])
		}
	}
	if _, got, err := store.GetObject("b", name); err != nil || !bytes.Equal(got, body) {
		t.Fatalf("%s: the completed object does not read back exactly: %v", name, err)
	}
	for _, c := range man.Chunks {
		if sum, _ := decodeHexSHA256(c.SHA256); store.chunkRetired(sum) {
			df78Retired.Add(1)
			return
		}
	}
	got := sha256.New()
	for _, c := range man.Chunks {
		sum, _ := decodeHexSHA256(c.SHA256)
		data, err := store.casRead(sum)
		if err != nil {
			t.Fatalf("%s: chunk unreadable: %v", name, err)
		}
		got.Write(data)
	}
	if hex.EncodeToString(got.Sum(nil)) != man.ObjectSHA256 {
		t.Fatalf("%s: stored chunks do not reproduce the object", name)
	}
}

// TestDF78AssemblyCanonical: random and adversarial seams, data families,
// repeated and edited parts, both read modes (workers and inline).
func TestDF78AssemblyCanonical(t *testing.T) {
	df78AuthorityLane(t)
	const mp = minMultipartPartSize
	for _, mode := range []string{"workers", "inline", "noprefix"} {
		t.Run(mode, func(t *testing.T) {
			oldPipe, oldPrefix := ingestAblate.noPipe, ingestAblate.noPrefix
			ingestAblate.noPipe, ingestAblate.noPrefix = mode == "inline", mode == "noprefix"
			defer func() { ingestAblate.noPipe, ingestAblate.noPrefix = oldPipe, oldPrefix }()
			store, err := OpenStore(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			if err := store.CreateBucket("b"); err != nil {
				t.Fatal(err)
			}
			r := rand.New(rand.NewPCG(78, 1))
			for _, family := range []string{"novel", "zero", "text"} {
				body := df78Body(family, r.Uint64(), 3*mp+700<<10)
				canon := df78Oracle(t, body)
				// A seam exactly on a canonical cut, one just after, one inside a chunk.
				var at []int
				off := 0
				for _, c := range canon.chunks {
					off += int(c.Length)
					if off >= mp && len(at) == 0 {
						at = append(at, off)
					}
					if off >= 2*mp+cdcMaxChunkSize && len(at) == 1 {
						at = append(at, off+1)
						break
					}
				}
				cases := map[string][]int{
					"random":    {mp + r.IntN(300<<10), 2*mp + 400<<10 + r.IntN(300<<10)},
					"canonical": at,
					"maxstride": {mp / cdcMaxChunkSize * cdcMaxChunkSize, 2*mp + 2*cdcMaxChunkSize},
					"single":    nil,
				}
				for name, cuts := range cases {
					parts := df78Split(body, cuts)
					key := family + "-" + name
					man := df78Complete(t, store, key, parts)
					df78Check(t, store, key, body, man)
				}
				// Repeated part (part 2 = part 1) and an edited copy of the object.
				rep := append(append(append([]byte{}, body[:mp+1234]...), body[:mp+1234]...), body[2*mp:]...)
				df78Check(t, store, family+"-repeat", rep, df78Complete(t, store, family+"-repeat", df78Split(rep, []int{mp + 1234, 2*mp + 2468})))
				edit := append([]byte{}, body...)
				for i := 0; i < 5; i++ {
					edit[r.IntN(len(edit))] ^= 0x5a
				}
				edit = append(edit[:mp/2], append([]byte("inserted bytes"), edit[mp/2:]...)...)
				df78Check(t, store, family+"-edit", edit, df78Complete(t, store, family+"-edit", df78Split(edit, []int{mp + 77, 2*mp + 99999})))
			}
		})
	}
}

// df78Retired counts df78Check calls whose object had retired CDC chunks.
var df78Retired atomic.Int64

// df78AuthorityLane makes a test that runs in the retire-all lane prove that
// it exercised retirement: at least one object it checked was served from an
// authoritative body after its CDC chunks were retired.
func df78AuthorityLane(t *testing.T) {
	if authCommitHook == nil {
		return
	}
	before := df78Retired.Load()
	t.Cleanup(func() {
		n := df78Retired.Load() - before
		if !t.Failed() && n == 0 {
			t.Error("retire-all lane: no checked object had its CDC chunks retired; the authority path was not exercised")
		}
		t.Logf("retire-all lane: %d checked objects read from retired content", n)
	})
}

// df78WaitPrefix waits until uploadID's background prefix covers n parts and
// has stopped (or fails after a while).
func df78WaitPrefix(t *testing.T, s *Store, uploadID string, n int) {
	t.Helper()
	for range 2000 {
		s.mu.Lock()
		up := s.uploads[uploadID]
		ok := up != nil && up.prefix != nil && !up.prefix.running && len(up.prefix.parts) == n
		s.mu.Unlock()
		if ok {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("prefix of %s never covered %d parts", uploadID, n)
}

func df78CountReads(t *testing.T) *atomic.Int64 {
	var reads atomic.Int64
	old := testHook
	testHook = func(point string) {
		if point == hookMultipartSourcePayload {
			reads.Add(1)
		}
		if old != nil {
			old(point)
		}
	}
	t.Cleanup(func() { testHook = old })
	return &reads
}

// TestDF78Prefix: a completion whose parts the background prefix covers reads
// only seam chunks and still yields the canonical object; a replaced part, a
// subset selection and an aborted upload never use a stale prefix.
func TestDF78Prefix(t *testing.T) {
	df78AuthorityLane(t)
	const mp = minMultipartPartSize
	store, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	body := df78Body("novel", 7801, 3*mp+12345)
	parts := df78Split(body, []int{mp + 999, 2*mp + 77777})
	upload := func(key string, parts [][]byte) (string, []completedPart) {
		id, err := store.CreateMultipartUpload("b", key, "", nil)
		if err != nil {
			t.Fatal(err)
		}
		var done []completedPart
		for i, p := range parts {
			etag, err := store.UploadPart("b", key, id, i+1, p)
			if err != nil {
				t.Fatal(err)
			}
			done = append(done, completedPart{PartNumber: i + 1, ETag: etag})
		}
		return id, done
	}

	t.Run("seams-only", func(t *testing.T) {
		id, done := upload("p", parts)
		df78WaitPrefix(t, store, id, len(parts))
		reads := df78CountReads(t)
		_, man, err := store.CompleteMultipartUpload("b", "p", id, done)
		if err != nil {
			t.Fatal(err)
		}
		df78Check(t, store, "p", body, man)
		chunks := len(man.Chunks)
		if n := reads.Load(); n == 0 || n > int64(4*(len(parts)-1)+1) {
			t.Fatalf("prefix completion read %d part chunks of %d (want only seam chunks)", n, chunks)
		}
		t.Logf("prefix completion read %d of %d chunks", reads.Load(), chunks)
	})

	t.Run("replaced", func(t *testing.T) {
		id, done := upload("r", parts)
		df78WaitPrefix(t, store, id, len(parts))
		// Replace part 2 with other bytes: the hashed chain must not be used.
		alt := df78Body("novel", 7802, len(parts[1]))
		etag, err := store.UploadPart("b", "r", id, 2, alt)
		if err != nil {
			t.Fatal(err)
		}
		done[1].ETag = etag
		want := append(append(append([]byte{}, parts[0]...), alt...), parts[2]...)
		_, man, err := store.CompleteMultipartUpload("b", "r", id, done)
		if err != nil {
			t.Fatal(err)
		}
		df78Check(t, store, "r", want, man)
	})

	t.Run("subset", func(t *testing.T) {
		id, done := upload("s", parts)
		df78WaitPrefix(t, store, id, len(parts))
		sel := []completedPart{done[0], done[2]} // parts 1 and 3
		want := append(append([]byte{}, parts[0]...), parts[2]...)
		_, man, err := store.CompleteMultipartUpload("b", "s", id, sel)
		if err != nil {
			t.Fatal(err)
		}
		df78Check(t, store, "s", want, man)
		id2, done2 := upload("s2", parts)
		df78WaitPrefix(t, store, id2, len(parts))
		_, man, err = store.CompleteMultipartUpload("b", "s2", id2, done2[:2]) // a leading subset
		if err != nil {
			t.Fatal(err)
		}
		df78Check(t, store, "s2", body[:len(parts[0])+len(parts[1])], man)
	})

	t.Run("abort-and-close", func(t *testing.T) {
		id, _ := upload("a", parts)
		if err := store.AbortMultipartUpload("b", "a", id); err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		s2, err := OpenStore(dir)
		if err != nil {
			t.Fatal(err)
		}
		if err := s2.CreateBucket("b"); err != nil {
			t.Fatal(err)
		}
		id2, err := s2.CreateMultipartUpload("b", "c", "", nil)
		if err != nil {
			t.Fatal(err)
		}
		var done []completedPart
		for i, p := range parts {
			etag, err := s2.UploadPart("b", "c", id2, i+1, p)
			if err != nil {
				t.Fatal(err)
			}
			done = append(done, completedPart{PartNumber: i + 1, ETag: etag})
		}
		if err := s2.Close(); err != nil { // waits for a running extension
			t.Fatal(err)
		}
		s2, err = OpenStore(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer s2.Close()
		reads := df78CountReads(t)
		_, man, err := s2.CompleteMultipartUpload("b", "c", id2, done)
		if err != nil {
			t.Fatal(err)
		}
		if reads.Load() == 0 {
			t.Fatal("a reopened store completed without reading: the prefix must not survive a restart")
		}
		df78Check(t, s2, "c", body, man)
	})
}

// TestDF78PrefixRaces: part uploads and replacements, two completions and an
// abort race the background prefix. At most one completion succeeds, and its
// object is canonical for exactly the bytes it references.
func TestDF78PrefixRaces(t *testing.T) {
	df78AuthorityLane(t)
	const mp = minMultipartPartSize
	store, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	r := rand.New(rand.NewPCG(78, 2))
	variants := [][]byte{df78Body("novel", 1, mp+5000), df78Body("text", 2, mp+7000), df78Body("novel", 3, mp+9000)}
	for round := range 6 {
		key := fmt.Sprintf("race%d", round)
		id, err := store.CreateMultipartUpload("b", key, "", nil)
		if err != nil {
			t.Fatal(err)
		}
		etags := make([]string, 3)
		for n := range 3 {
			if etags[n], err = store.UploadPart("b", key, id, n+1, variants[n]); err != nil {
				t.Fatal(err)
			}
		}
		var wg sync.WaitGroup
		var wins atomic.Int64
		replace := r.IntN(3)
		wg.Add(4)
		go func() { // replace one part with another variant's bytes (same ETag only if same bytes)
			defer wg.Done()
			store.UploadPart("b", key, id, replace+1, variants[(replace+1)%3])
		}()
		for range 2 {
			go func() {
				defer wg.Done()
				done := []completedPart{{1, etags[0]}, {2, etags[1]}, {3, etags[2]}}
				if _, _, err := store.CompleteMultipartUpload("b", key, id, done); err == nil {
					wins.Add(1)
				}
			}()
		}
		go func() {
			defer wg.Done()
			if round%2 == 0 {
				store.AbortMultipartUpload("b", key, id)
			}
		}()
		wg.Wait()
		if wins.Load() > 1 {
			t.Fatalf("round %d: %d completions succeeded", round, wins.Load())
		}
		if wins.Load() == 1 {
			_, man, err := store.HeadObject("b", key)
			if err != nil {
				t.Fatal(err)
			}
			_, body, err := store.GetObject("b", key)
			if err != nil {
				t.Fatal(err)
			}
			want := append(append(append([]byte{}, variants[0]...), variants[1]...), variants[2]...)
			if !bytes.Equal(body, want) {
				t.Fatalf("round %d: completed object differs from the parts its ETags named", round)
			}
			df78Check(t, store, key, body, man)
		}
	}
}

// TestDF78ReopenPagedParts: parts recorded inline and as research part pages
// (J2 store), the second set uploaded with the research SHA frontier, then a
// reopen by the default engine; completion is canonical with either record
// form and without a prefix (none survives the reopen).
func TestDF78ReopenPagedParts(t *testing.T) {
	df78AuthorityLane(t)
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	dir := t.TempDir()
	s, err := openStoreWithFeatures(dir, true, true, false, false, false, storeResearch{multipartPages: true, multipartAdopt: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CreateBucket("b"); err != nil {
		t.Fatal(err)
	}
	body := df78Body("novel", 7803, 2*minMultipartPartSize+(5<<20)+4321)
	cuts := []int{minMultipartPartSize + (4 << 20) + 17, 2*minMultipartPartSize + (5 << 20) - 99}
	parts := df78Split(body, cuts)
	id, err := s.CreateMultipartUpload("b", "paged", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	var done []completedPart
	for i, p := range parts {
		etag, err := s.UploadPart("b", "paged", id, i+1, p)
		if err != nil {
			t.Fatal(err)
		}
		done = append(done, completedPart{PartNumber: i + 1, ETag: etag})
	}
	ps, err := s.ListParts("b", "paged", id)
	if err != nil {
		t.Fatal(err)
	}
	if ps[0].pages == "" {
		t.Fatalf("fixture: part 1 (%d chunks) was not paged", len(ps[0].chunks))
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	reads := df78CountReads(t)
	_, man, err := s.CompleteMultipartUpload("b", "paged", id, done)
	if err != nil {
		t.Fatal(err)
	}
	if reads.Load() == 0 {
		t.Fatal("completion after reopen read nothing")
	}
	df78Check(t, s, "paged", body, man)
}

// FuzzDF78Assemble drives assembleMultipart directly (the part-size minimum
// is the handler's rule, not the assembler's) over arbitrary splits of
// generated bodies, with and without a prefix state, against the ordinary
// ingest of the whole body.
func FuzzDF78Assemble(f *testing.F) {
	f.Add(uint64(1), uint32(300<<10), uint8(0), []byte{10, 200, 3})
	f.Add(uint64(2), uint32(1<<20), uint8(1), []byte{0, 0, 255})
	f.Add(uint64(3), uint32(700<<10), uint8(2), []byte{128})
	f.Add(uint64(4), uint32(0), uint8(0), []byte{})
	f.Add(uint64(5), uint32(cdcMaxChunkSize*3), uint8(1), []byte{85, 170})
	store, err := OpenStore(f.TempDir())
	if err != nil {
		f.Fatal(err)
	}
	f.Cleanup(func() { store.Close() })
	f.Fuzz(func(t *testing.T, seed uint64, size uint32, family uint8, splits []byte) {
		n := int(size % (2 << 20))
		body := df78Body([]string{"novel", "zero", "text"}[family%3], seed, n)
		var cuts []int
		for i, b := range splits {
			if i >= 6 {
				break
			}
			c := int(b) * n / 255
			if len(cuts) > 0 && c < cuts[len(cuts)-1] {
				c = cuts[len(cuts)-1]
			}
			cuts = append(cuts, c)
		}
		var parts []*multipartPart
		obj := sha256.New()
		var states [][]byte
		for i, p := range df78Split(body, cuts) {
			ing, err := store.ingestStream(bytes.NewReader(p), true, ingestOptions{size: int64(len(p))})
			if err != nil {
				t.Fatal(err)
			}
			if err := ing.finishIngest(); err != nil {
				t.Fatal(err)
			}
			parts = append(parts, &multipartPart{partNumber: i + 1, size: int64(len(p)), chunks: ing.chunks})
			obj.Write(p)
			st, _ := obj.(interface{ MarshalBinary() ([]byte, error) }).MarshalBinary()
			states = append(states, st)
		}
		want := df78Oracle(t, body)
		for _, pre := range []int{0, int(seed % uint64(len(parts)+1))} {
			var state *mpState
			if pre > 0 {
				state = &mpState{sha: states[pre-1]}
			}
			got, err := store.assembleMultipart(parts, int64(n), nil, pre, state)
			if err != nil {
				t.Fatal(err)
			}
			if got.objSHA256 != want.objSHA256 || len(got.chunks) != len(want.chunks) {
				t.Fatalf("pre=%d: digest/chunk count differ (%d vs %d)", pre, len(got.chunks), len(want.chunks))
			}
			for i := range got.chunks {
				if got.chunks[i] != want.chunks[i] {
					t.Fatalf("pre=%d: chunk %d differs", pre, i)
				}
			}
		}
	})
}

// TestDF78SeamStats (DF78_SEAMS=1): per data family, how many bytes and
// chunks the canonical scan re-reads at each seam (part's last chunk until
// resynchronisation) and how many canonical chunks are new at seams.
func TestDF78SeamStats(t *testing.T) {
	if os.Getenv("DF78_SEAMS") == "" {
		t.Skip("DF78_SEAMS unset")
	}
	store, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	for _, family := range []string{"novel", "text", "zero"} {
		var seams, scanned, scannedChunks, fresh int
		var total int
		for trial := range 8 {
			cuts, size := df78Cuts(8, uint64(trial)+100)
			body := df78Body(family, uint64(trial), size)
			total += size
			canon := df78Oracle(t, body)
			type span struct{ off, n int64 }
			adoptable := map[span]bool{}
			partChunks := map[string]bool{}
			off := int64(0)
			for _, p := range df78Split(body, cuts) {
				ing, err := store.ingestStream(bytes.NewReader(p), true, ingestOptions{size: int64(len(p))})
				if err != nil {
					t.Fatal(err)
				}
				ing.finishIngest()
				for i, c := range ing.chunks {
					partChunks[c.SHA256] = true
					if i < len(ing.chunks)-1 {
						adoptable[span{off, c.Length}] = true
					}
					off += c.Length
				}
			}
			seams += len(cuts)
			off = 0
			for i, c := range canon.chunks {
				last := i == len(canon.chunks)-1
				if !adoptable[span{off, c.Length}] && !last {
					scanned += int(c.Length)
					scannedChunks++
				}
				if !partChunks[c.SHA256] {
					fresh++
				}
				off += c.Length
			}
		}
		t.Logf("%s: %d seams, scanned %.1f KiB (%.2f chunks) per seam = %.3f%% of bytes, %.2f new canonical chunks per seam",
			family, seams, float64(scanned)/1024/float64(seams), float64(scannedChunks)/float64(seams),
			100*float64(scanned)/float64(total), float64(fresh)/float64(seams))
	}
}

// TestDF78PhysicalParity (DF78_PHYS=1): the same uploads completed by the
// incumbent re-ingest and by assembly leave the same chunk set and the same
// stored bytes (new seam chunks follow the same sink policy).
func TestDF78PhysicalParity(t *testing.T) {
	if os.Getenv("DF78_PHYS") == "" {
		t.Skip("DF78_PHYS unset")
	}
	measure := func(noAssemble bool) (int64, int) {
		old := ingestAblate.noAssemble
		ingestAblate.noAssemble = noAssemble
		defer func() { ingestAblate.noAssemble = old }()
		dir := t.TempDir()
		store, err := OpenStore(dir)
		if err != nil {
			t.Fatal(err)
		}
		if err := store.CreateBucket("b"); err != nil {
			t.Fatal(err)
		}
		chunks := map[string]bool{}
		for i, family := range []string{"novel", "text", "novel"} {
			cuts, size := df78Cuts(8, uint64(i))
			man := df78Complete(t, store, fmt.Sprintf("k%d", i), df78Split(df78Body(family, uint64(i), size), cuts))
			for _, c := range man.Chunks {
				chunks[c.SHA256] = true
			}
		}
		store.Close()
		var bytes int64
		filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && (strings.Contains(p, "/chunks/") || strings.Contains(p, "/packs/")) {
				if fi, err := d.Info(); err == nil {
					bytes += fi.Size()
				}
			}
			return nil
		})
		return bytes, len(chunks)
	}
	ib, ic := measure(true)
	ab, ac := measure(false)
	t.Logf("incumbent: %d stored bytes, %d object chunks; assembly: %d stored bytes, %d object chunks", ib, ic, ab, ac)
	if ib != ab || ic != ac {
		t.Fatal("physical result differs")
	}
}
