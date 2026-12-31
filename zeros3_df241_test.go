package main

import (
	"encoding/xml"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
	"time"
)

// Tests of DF241: transitions of S3 lifecycle rules as tiers, and lifecycle rules for generations of volumes, trees and record
// collections, with plans that name what stays and why.

// df241Observed is what a full scan with the observer gives each live chunk under the policy of day now.
func df241Observed(t *testing.T, s *Store, now time.Time) map[[32]byte]chunkWant {
	t.Helper()
	pol, err := s.tierPolicyAt(now)
	mustOK(t, err)
	tg := &tierTargets{want: map[string]chunkWant{}}
	_, err = s.computeReachabilityObserved(false, tg.observer(pol.resolver()))
	mustOK(t, err)
	out := make(map[[32]byte]chunkWant, len(tg.want))
	for hx, w := range tg.want {
		sum, err := decodeHexSHA256(hx)
		mustOK(t, err)
		out[sum] = w
	}
	return out
}

// df241Root is one root of the model: its chunks, and the tier the rules give it, told without the engine's resolver.
type df241Root struct {
	key    string
	chunks [][32]byte
	tier   func(now time.Time) tier
}

// Objects and retained versions under rules with transitions: the tier of every chunk, by a delta mark, by a rebuilt graph and by the
// observer of a full scan, is that of the model on each day; S3 clients see the classes; a store with such rules is marked.
func TestDF241Transitions(t *testing.T) {
	s, dir := df48Store(t)
	defer s.Close()
	rng := rand.New(rand.NewPCG(241, 1))
	body := func(n int) []byte {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(rng.Uint32())
		}
		return b
	}
	// Retained versions stay hot by the policy file, so that a transition of them is seen.
	mustOK(t, saveTierPolicy(dir, tierPolicy{rules: []tierPolicyRule{{Scope: "history", Bucket: "b", Tier: "hot"}}}))
	l := newDF203Lab(t, s)
	l.rules("b",
		df203Rule("<Prefix>a/</Prefix>", "<Transition><Days>0</Days><StorageClass>STANDARD_IA</StorageClass></Transition>"+
			"<Transition><Days>3</Days><StorageClass>GLACIER_IR</StorageClass></Transition>"+
			"<NoncurrentVersionTransition><NoncurrentDays>1</NoncurrentDays><StorageClass>STANDARD_IA</StorageClass></NoncurrentVersionTransition>"),
		df203Rule("<And><Prefix>s/</Prefix><ObjectSizeGreaterThan>60000</ObjectSizeGreaterThan></And>", "<Transition><Days>1</Days><StorageClass>GLACIER_IR</StorageClass></Transition>"))
	if !s.hasFeature(lifecycleShiftFeature) {
		t.Fatal("a store with transitions is not marked")
	}
	day := func(t time.Time) time.Time { return t.UTC().Truncate(24 * time.Hour) }
	t0 := time.Now()
	var roots []df241Root
	chunksOf := func(bucket, key string) [][32]byte {
		e, err := s.lookupObject(bucket, key)
		mustOK(t, err)
		var out [][32]byte
		man, _, err := s.readManifestSHA(e.manifestUUID, e.manifestSHA256)
		mustOK(t, err)
		for _, c := range man.Chunks {
			out = append(out, must2(decodeHexSHA256(c.SHA256)))
		}
		return out
	}
	current := func(key string, size int) {
		must2(s.PutObject("b", key, body(size), "", nil))
		made := t0
		roots = append(roots, df241Root{key: key, chunks: chunksOf("b", key), tier: func(now time.Time) tier {
			age := int(day(now).Sub(day(made)) / (24 * time.Hour)) // days since the midnight before it was made
			switch {
			case strings.HasPrefix(key, "a/") && age >= 4:
				return tierCold
			case strings.HasPrefix(key, "a/") && age >= 1:
				return tierWarm
			case strings.HasPrefix(key, "s/") && size > 60000 && age >= 2:
				return tierCold
			}
			return tierHot
		}})
	}
	for i := range 6 {
		current(fmt.Sprintf("a/%d", i), 20_000+i)
		current(fmt.Sprintf("s/%d", i), 40_000+i*10_000)
		current(fmt.Sprintf("z/%d", i), 30_000)
	}
	// Overwritten keys leave retained versions, which turn by the time they were replaced.
	for i := range 3 {
		for _, k := range []string{fmt.Sprintf("a/%d", i), fmt.Sprintf("z/%d", i)} {
			old := chunksOf("b", k)
			roots = slicesDeleteKey(roots, k)
			replaced, prefix := time.Now(), k[:2]
			roots = append(roots, df241Root{key: k + "@old", chunks: old, tier: func(now time.Time) tier {
				if prefix == "a/" && day(now).Sub(day(replaced)) >= 2*24*time.Hour {
					return tierWarm
				}
				return tierHot
			}})
			current(k, 25_000)
		}
	}
	// A chunk that a young object shares with an old one stays at the hotter tier.
	shared := body(70_000)
	must2(s.PutObject("b", "a/shared", shared, "", nil))
	must2(s.PutObject("b", "z/shared", shared, "", nil))
	roots = append(roots, df241Root{key: "z/shared", chunks: chunksOf("b", "z/shared"), tier: func(time.Time) tier { return tierHot }})

	seen, marks := map[tier]int{}, map[string]int{}
	for _, offset := range []int{0, 1, 2, 3, 4, 5} {
		now := t0.Add(time.Duration(offset) * 24 * time.Hour)
		tierClock = func() time.Time { return now }
		want := map[[32]byte]tier{}
		for _, r := range roots {
			for _, c := range r.chunks {
				if w, ok := want[c]; !ok || r.tier(now) < w {
					want[c] = r.tier(now)
				}
			}
		}
		for _, reuse := range []bool{true, false, true} {
			s.maintMu.Lock()
			ep, err := s.maintBegin()
			mustOK(t, err)
			opt := defaultMaintOptions()
			opt.reuse = reuse
			var rep MaintReport
			tg, _ := s.maintPlacementTargets(&PlacementReport{})
			jEnd, _ := s.journalEnd()
			rr, err := s.markLive(ep, &maintMark{ep: ep, jEnd: jEnd}, opt, tg, &rep)
			s.maintEnd(ep)
			s.maintMu.Unlock()
			if err != nil || !rr.OK() {
				t.Fatalf("day %d: %v %+v", offset, err, rr.Issues)
			}
			marks[strings.TrimSuffix(strings.Fields(rep.GraphMark+" -")[0], ":")]++
			for c, w := range want {
				seen[w]++
				if got, live := tg.of(c); !live || got.t != w {
					t.Fatalf("day %d reuse %v (%s): chunk %x at %v, want %v", offset, reuse, rep.GraphMark, c[:4], got.t, w)
				}
			}
		}
		obs := df241Observed(t, s, now)
		for c, w := range want {
			if obs[c].t != w {
				t.Fatalf("day %d: the scan has chunk %x at %v, want %v", offset, c[:4], obs[c].t, w)
			}
		}
	}
	tierClock = time.Now
	if seen[tierHot] == 0 || seen[tierWarm] == 0 || seen[tierCold] == 0 || marks["delta"] == 0 || marks["rebuild"] < 6 {
		t.Fatalf("tiers %v, marks %v", seen, marks)
	}

	// The classes that clients see now, and in a plan of a later day.
	var list struct {
		Contents []struct{ Key, StorageClass string }
	}
	mustOK(t, xml.Unmarshal(l.want(200, "GET", "/b?list-type=2", "").Body.Bytes(), &list))
	for _, c := range list.Contents {
		if c.StorageClass != "STANDARD" {
			t.Fatalf("%s is %s on the day it was made", c.Key, c.StorageClass)
		}
	}
	later := time.Now().Add(5 * 24 * time.Hour)
	plan := must2(s.planLifecycle(t.Context(), lifecycleRequest{Bucket: "b", At: &later}))
	if c := plan.Classes["GLACIER_IR"]; c == nil || c.Objects != 6+4 || c.Tier != "cold" || plan.Classes["STANDARD_IA"].Versions != 3 {
		t.Fatalf("%+v %+v", plan.Classes["GLACIER_IR"], plan.Classes["STANDARD_IA"])
	}
	if h := l.want(200, "HEAD", "/b/a/3", "").Header().Get("x-amz-storage-class"); h != "" {
		t.Fatalf("class %q on the first day", h)
	}

	// What S3 has and the store cannot keep readable is refused, and the rules stay.
	for _, bad := range []struct{ code, rule string }{
		{"NotImplemented", "<Transition><Days>1</Days><StorageClass>DEEP_ARCHIVE</StorageClass></Transition>"},
		{"NotImplemented", "<NoncurrentVersionTransition><NoncurrentDays>1</NoncurrentDays><NewerNoncurrentVersions>2</NewerNoncurrentVersions><StorageClass>STANDARD_IA</StorageClass></NoncurrentVersionTransition>"},
		{"InvalidStorageClass", "<Transition><Days>1</Days><StorageClass>COLD</StorageClass></Transition>"},
		{"MalformedXML", "<Transition><Days>1</Days><Date>2031-01-01T00:00:00Z</Date><StorageClass>GLACIER_IR</StorageClass></Transition>"},
		{"InvalidArgument", "<Transition><Days>1</Days><StorageClass>GLACIER_IR</StorageClass></Transition><Transition><Days>2</Days><StorageClass>GLACIER_IR</StorageClass></Transition>"},
	} {
		if w := l.do("PUT", "/b?lifecycle", df203XML(df203Rule("", bad.rule))); w.Code < 400 || !strings.Contains(w.Body.String(), "<Code>"+bad.code+"<") {
			t.Fatalf("%s: %d %s", bad.rule, w.Code, w.Body)
		}
	}
	got := l.want(200, "GET", "/b?lifecycle", "").Body.String()
	if !strings.Contains(got, "<Transition><Days>3</Days><StorageClass>GLACIER_IR</StorageClass></Transition>") || !strings.Contains(got, "<NoncurrentVersionTransition><NoncurrentDays>1</NoncurrentDays>") {
		t.Fatal(got)
	}
}

func slicesDeleteKey(roots []df241Root, key string) []df241Root {
	out := roots[:0]
	for _, r := range roots {
		if r.key != key {
			out = append(out, r)
		}
	}
	return out
}
