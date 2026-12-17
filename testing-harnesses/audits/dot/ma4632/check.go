package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

func checkBundleRoster4632(key string, tr, want []remoteBundleMember) error {
	strict := len(tr) >= 64 && len(want) >= 8
	if strict {
		for i := 1; i < len(tr); i++ {
			if tr[i-1].Offset >= tr[i].Offset {
				strict = false
				break
			}
		}
	}
	for _, m := range want {
		var ok bool
		if strict {
			lo, hi := 0, len(tr)
			for lo < hi {
				mid := lo + (hi-lo)/2
				if tr[mid].Offset < m.Offset {
					lo = mid + 1
				} else {
					hi = mid
				}
			}
			ok = lo < len(tr) && tr[lo] == m
		} else {
			ok = slices.Contains(tr, m)
		}
		if !ok {
			return fmt.Errorf("remote bundle %s does not hold pack %s at %d+%d", key, m.ID, m.Offset, m.Size)
		}
	}
	return nil
}

func oldBundleRoster4632(key string, tr, want []remoteBundleMember) error {
	for _, m := range want {
		if !slices.Contains(tr, m) {
			return fmt.Errorf("remote bundle %s does not hold pack %s at %d+%d", key, m.ID, m.Offset, m.Size)
		}
	}
	return nil
}

func makeRoster4632(n, step int) []remoteBundleMember {
	tr := make([]remoteBundleMember, n)
	for i := range tr {
		tr[i] = remoteBundleMember{ID: fmt.Sprintf("%064x", i+1), Offset: int64(i * step), Size: int64(step)}
	}
	return tr
}

func TestMA4632RosterExact(t *testing.T) {
	rng := rand.New(rand.NewPCG(4632, 0x55))
	for i := 0; i < 4096; i++ {
		tr := makeRoster4632(rng.IntN(513), 23)
		if i%4 == 1 && len(tr) > 1 {
			tr[0], tr[1] = tr[1], tr[0]
		}
		if i%4 == 2 && len(tr) > 2 {
			tr[1].Offset = tr[0].Offset
		}
		n := rng.IntN(145)
		want := make([]remoteBundleMember, n)
		for j := range want {
			if len(tr) > 0 {
				want[j] = tr[rng.IntN(len(tr))]
			}
		}
		if n > 0 && i%2 == 1 {
			want[rng.IntN(n)].Size++
		}
		if a, b := fmt.Sprint(oldBundleRoster4632("proof", tr, want)), fmt.Sprint(checkBundleRoster4632("proof", tr, want)); a != b {
			t.Fatal(i, a, b)
		}
	}
	t.Log("MA4632 exact_cases=4096")
	for _, n := range []int{32, 64, 256, 1024, 4096} {
		all := makeRoster4632(n, 23)
		for _, m := range []int{1, min(n, 16), n} {
			q := append([]remoteBundleMember(nil), all[n-m:]...)
			rng.Shuffle(len(q), func(i, j int) { q[i], q[j] = q[j], q[i] })
			for arm, f := range []func(string, []remoteBundleMember, []remoteBundleMember) error{oldBundleRoster4632, checkBundleRoster4632} {
				var dt []int64
				for round := 0; round < 5; round++ {
					start := time.Now()
					for i := 0; i < 32; i++ {
						if e := f("proof", all, q); e != nil {
							t.Fatal(e)
						}
					}
					dt = append(dt, time.Since(start).Nanoseconds())
				}
				slices.Sort(dt)
				t.Logf("MA4632 width=%d want=%d arm=%d ns32=%d", n, m, arm, dt[2])
			}
		}
	}
}

func TestMA4632SignedRoster(t *testing.T) {
	r := newDF22Remote(t)
	dir, _ := df38Setup(t, r, "ma4632", 6, 2<<20)
	cfg, e := readRemoteConfig(dir)
	if e != nil {
		t.Fatal(e)
	}
	rs := newRemoteStore(cfg)
	defer rs.close()
	objs, e := imageRemoteInventory(dir)
	if e != nil || len(objs) == 0 {
		t.Fatal("inventory", e, len(objs))
	}
	compare := func(k string, o *imageObject) (string, error) {
		t.Helper()
		before := rs.snapshot()
		a := verifyRemoteObject(t.Context(), rs, k, o)
		b := verifyRemoteObjectMA4632(t.Context(), rs, k, o)
		after := rs.snapshot()
		if fmt.Sprint(a) != fmt.Sprint(b) || after.Gets-before.Gets != 2 || after.GetBytes-before.GetBytes != 2*o.entry.Size {
			t.Fatal("proof mismatch", a, b, before, after)
		}
		return k, b
	}
	realBundles := 0
	for k, o := range objs {
		if _, e := compare(k, o); e != nil {
			t.Fatal(e)
		}
		if o.entry.Kind == 2 {
			realBundles++
		}
	}
	if realBundles == 0 {
		t.Fatal("no real bundle")
	}
	for _, shape := range []string{"ordered", "unordered", "wrong-local-tuple"} {
		want := makeRoster4632(2048, 128)
		tr := append([]remoteBundleMember(nil), want...)
		switch shape {
		case "unordered":
			tr[0], tr[1] = tr[1], tr[0]
		case "wrong-local-tuple":
			want[17].Size++
			want[88].Size++
		}
		body := make([]byte, 2048*128)
		tail, e := json.Marshal(remoteBundleTrailer{Members: tr})
		if e != nil {
			t.Fatal(e)
		}
		body = append(body, tail...)
		body = binary.LittleEndian.AppendUint64(body, uint64(len(tail)))
		body = append(body, remoteBundleMagic...)
		sum := sha256.Sum256(body)
		key := fmt.Sprintf("bundles/%x%s", sum, remoteBundleSuffix)
		if e = rs.upload(t.Context(), key, bytes.NewReader(body), int64(len(body))); e != nil {
			t.Fatal(e)
		}
		entry, ok := remoteEntryForKey(key)
		if !ok {
			t.Fatal(key)
		}
		entry.Size, entry.SHA256 = int64(len(body)), sum
		_, e = compare(key, &imageObject{entry: entry, members: want})
		if (e != nil) != (shape == "wrong-local-tuple") {
			t.Fatal(shape, e)
		}
		t.Logf("MA4632 signed shape=%s roster=%d full_bytes=%d", shape, len(tr), len(body))
	}
}
