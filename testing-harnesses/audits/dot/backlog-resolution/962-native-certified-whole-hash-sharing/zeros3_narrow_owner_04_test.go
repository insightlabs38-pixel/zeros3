package main

// Exact owner test helper declarations extracted from zeros3_layout_test.go.
import (
	"bytes"
	"path/filepath"
	"encoding/hex"
	"math"
	"os"
	"strings"
	"sync"
	"testing"
	"unicode"
	"unicode/utf8"
)

type layoutRecord struct {
	Test     string         `json:"test"`
	Declared []string       `json:"declared"` // explicit policies requested by the test ("loose", "production")
	Reasons  []string       `json:"reasons,omitempty"`
	Observed map[string]int `json:"observed,omitempty"` // physical publications by kind
}

var layoutMu sync.Mutex

var layoutDeclared = map[string]*layoutRecord{}

func tempName(testName string) string {
	mapper := func(r rune) rune {
		if r < utf8.RuneSelf {
			const allowed = "!#$%&()+,-.=@^_{}~ "
			if '0' <= r && r <= '9' || 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' {
				return r
			}
			if strings.ContainsRune(allowed, r) {
				return r
			}
		} else if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return r
		}
		return -1
	}
	return strings.Map(mapper, testName)
}

func declareLayout(t *testing.T, policy, reason string) {
	layoutMu.Lock()
	defer layoutMu.Unlock()
	key := tempName(t.Name())
	r := layoutDeclared[key]
	if r == nil {
		r = &layoutRecord{Test: t.Name()}
		layoutDeclared[key] = r
	}
	r.Declared = append(r.Declared, policy)
	if reason != "" {
		r.Reasons = append(r.Reasons, reason)
	}
}

func useLooseLayout(t *testing.T, reason string) {
	t.Helper()
	declareLayout(t, "loose", reason)
	old := directPackMinBytes
	directPackMinBytes = math.MaxInt64
	t.Cleanup(func() { directPackMinBytes = old })
	setSmallObjectPolicyForTest(t, false)
	// subprocess servers and CLIs started by the test follow the same policy
	t.Setenv("ZEROS3_SMALL_OBJECT_STORAGE", "off")
	t.Setenv("ZEROS3_DIRECT_PACK_KIB", "65536")
}

func useProductionLayout(t *testing.T) {
	t.Helper()
	declareLayout(t, "production", "")
}

func forEachLayout(t *testing.T, fn func(t *testing.T)) {
	t.Helper()
	t.Run("loose", func(t *testing.T) { useLooseLayout(t, "forEachLayout loose half"); fn(t) })
	t.Run("production", func(t *testing.T) { useProductionLayout(t); fn(t) })
}

func packsHolding(s *Store, sum [32]byte) []int32 {
	seen := map[int32]bool{}
	var out []int32
	for _, l := range s.packLocs(sum) {
		if !seen[l.pack] {
			seen[l.pack] = true
			out = append(out, l.pack)
		}
	}
	return out
}

func removeChunkAnyLayout(t *testing.T, s *Store, sum [32]byte) (wasLoose bool, packsRewritten int) {
	t.Helper()
	s.sealSegments() // an open segment cannot be rewritten: make it an ordinary pack first
	if err := os.Remove(s.chunkPath(sum)); err == nil {
		wasLoose = true
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
	for _, p := range packsHolding(s, sum) {
		st := s.packSnap()
		src := st.packs[p]
		_, entries, err := loadPackFile(src.path)
		if err != nil {
			t.Fatal(err)
		}
		f, err := os.ReadFile(src.path)
		if err != nil {
			t.Fatal(err)
		}
		b, err := s.newPackBuilder(src.tier, nil, len(entries))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if e.sha == sum || isRefRecord(e.codec) {
				continue // DF132: a rewritten record is stored alone, so the reference goes
			}
			raw := f[e.off : e.off+uint64(e.stored)]
			if e.codec == packCodecRaw {
				// copied verbatim, so an already-corrupted neighbour stays corrupted
				b.Add(e.sha, append([]byte(nil), raw...))
				continue
			}
			data, err := decodePackPayloadD(e.codec, raw, e.logical, e.sha, nil, fileDictFunc(bytes.NewReader(f), entries), false)
			if err != nil {
				t.Fatal(err)
			}
			b.Add(e.sha, data)
		}
		if b.Records() == 0 {
			b.Abort()
		} else {
			// Published without validation on purpose: a neighbour may be corrupted.
			path, _, err := b.Finish()
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(path, filepath.Join(filepath.Dir(src.path), hex.EncodeToString(b.sum[:])+packFileSuffix)); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Remove(src.path); err != nil {
			t.Fatal(err)
		}
		packsRewritten++
		if err := s.reloadPacks(); err != nil {
			t.Fatal(err)
		}
	}
	if !wasLoose && packsRewritten == 0 {
		t.Fatalf("chunk %x is stored nowhere", sum)
	}
	return
}

func corruptChunkAnyLayout(t *testing.T, s *Store, sum [32]byte) {
	t.Helper()
	s.sealSegments()
	n := 0
	if info, err := os.Stat(s.chunkPath(sum)); err == nil {
		garbage := bytes.Repeat([]byte{0x99}, int(info.Size()))
		if err := os.WriteFile(s.chunkPath(sum), garbage, 0o644); err != nil {
			t.Fatal(err)
		}
		n++
	}
	for _, l := range s.packLocs(sum) {
		path := s.packSnap().packs[l.pack].path
		f, err := os.OpenFile(path, os.O_RDWR, 0)
		if err != nil {
			t.Fatal(err)
		}
		garbage := bytes.Repeat([]byte{0x99}, int(l.stored))
		if _, err := f.WriteAt(garbage, int64(l.off)); err != nil {
			t.Fatal(err)
		}
		f.Close()
		n++
	}
	if n == 0 {
		t.Fatalf("chunk %x is stored nowhere", sum)
	}
}

func setSmallObjectPolicyForTest(t *testing.T, on bool) {
	t.Helper()
	old := smallObjectSegments
	smallObjectSegments = on
	t.Cleanup(func() { smallObjectSegments = old })
}
