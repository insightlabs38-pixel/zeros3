package main

// Exact owner test helper declarations extracted from zeros3_layout_test.go.
import (
	"math"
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

func setSmallObjectPolicyForTest(t *testing.T, on bool) {
	t.Helper()
	old := smallObjectSegments
	smallObjectSegments = on
	t.Cleanup(func() { smallObjectSegments = old })
}
