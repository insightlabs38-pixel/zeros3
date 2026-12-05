//go:build f21

package main

// F21 step 1 applier and read-back (research, not a regression test). F21_OPS is a TSV of ops in order
// (op, key, file, sha256): put stores the file's bytes as a new version of key (the previous version is archived as
// history), delete archives the current version. TestF21Apply applies ops [F21_FROM, F21_TO) to F21_STORE through the
// in-process PutObject and DeleteObject paths and closes the store; maintenance runs afterwards as CLI processes of the
// pristine engine. TestF21Read replays ops [0, F21_TO) as a model and reads every current version (served GET path)
// and every history version of every key in full: SHA-256 must equal the model and each manifest's recorded digest.
//
//	F21_STORE F21_OPS F21_FROM F21_TO F21_OUT F21_LABEL
//
// go test -tags f21 -run '^TestF21(Apply|Read)$' -count=1 -timeout 0

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

type f21Op struct{ op, key, file, sha string }

func f21Ops(t testing.TB) []f21Op {
	f, err := os.Open(os.Getenv("F21_OPS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []f21Op
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		r := strings.Split(sc.Text(), "\t")
		for len(r) < 4 {
			r = append(r, "")
		}
		out = append(out, f21Op{r[0], r[1], r[2], r[3]})
	}
	return out
}

func f21Range(t testing.TB, n int) (int, int) {
	from, _ := strconv.Atoi(os.Getenv("F21_FROM"))
	to := n
	if v := os.Getenv("F21_TO"); v != "" {
		to, _ = strconv.Atoi(v)
	}
	if from < 0 || to > n || from > to {
		t.Fatalf("bad range %d..%d of %d", from, to, n)
	}
	return from, to
}

func f21CPU() float64 {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return float64(ru.Utime.Sec+ru.Stime.Sec) + float64(ru.Utime.Usec+ru.Stime.Usec)/1e6
}

func f21Emit(t testing.TB, m map[string]any) {
	out := os.Getenv("F21_OUT")
	if out == "" {
		return
	}
	f, err := os.OpenFile(out, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	m["label"] = os.Getenv("F21_LABEL")
	b, _ := json.Marshal(m)
	f.Write(append(b, '\n'))
}

func TestF21Apply(t *testing.T) {
	root := os.Getenv("F21_STORE")
	if root == "" {
		t.Skip("F21_STORE unset")
	}
	ops := f21Ops(t)
	from, to := f21Range(t, len(ops))
	fresh := false
	if _, err := os.Stat(root); os.IsNotExist(err) {
		fresh = true
	}
	s, err := OpenStore(root)
	if err != nil {
		t.Fatal(err)
	}
	if fresh {
		if err := s.CreateBucket("b"); err != nil {
			t.Fatal(err)
		}
	}
	c0, w0 := f21CPU(), time.Now()
	var puts, dels int
	var logical int64
	for _, o := range ops[from:to] {
		switch o.op {
		case "put":
			data, err := os.ReadFile(o.file)
			if err != nil {
				t.Fatal(err)
			}
			if sum := sha256.Sum256(data); hex.EncodeToString(sum[:]) != o.sha {
				t.Fatalf("%s: source file digest differs from the op list", o.file)
			}
			if _, err := s.PutObject("b", o.key, data, "application/octet-stream", nil); err != nil {
				t.Fatalf("%s: %v", o.key, err)
			}
			puts++
			logical += int64(len(data))
		case "delete":
			if err := s.DeleteObject("b", o.key); err != nil {
				t.Fatalf("delete %s: %v", o.key, err)
			}
			dels++
		default:
			t.Fatalf("unknown op %q", o.op)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	f21Emit(t, map[string]any{"kind": "F21_APPLY", "from": from, "to": to, "puts": puts, "deletes": dels, "logical": logical,
		"cpu_s": f21CPU() - c0, "wall_s": time.Since(w0).Seconds()})
}

func f21ReadAll(rd objectReader) ([]byte, error) {
	defer rd.close()
	var out []byte
	for {
		b, err := rd.next()
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		out = append(out, b...)
	}
}

func TestF21Read(t *testing.T) {
	root := os.Getenv("F21_STORE")
	if root == "" {
		t.Skip("F21_STORE unset")
	}
	ops := f21Ops(t)
	_, to := f21Range(t, len(ops))
	cur, hist, seenKey := map[string]string{}, map[string][]string{}, map[string]bool{}
	var keys []string
	for _, o := range ops[:to] {
		if !seenKey[o.key] {
			seenKey[o.key] = true
			keys = append(keys, o.key)
		}
		if c, ok := cur[o.key]; ok {
			hist[o.key] = append(hist[o.key], c)
			delete(cur, o.key)
		}
		if o.op == "put" {
			cur[o.key] = o.sha
		}
	}
	s, err := OpenStore(root)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	c0, w0 := f21CPU(), time.Now()
	var objects, mismatch, readErr, stateErr int
	var bytes int64
	digest := func(what string, got []byte, err error, manSHA string) string {
		objects++
		if err != nil {
			readErr++
			t.Errorf("%s: %v", what, err)
			return ""
		}
		sum := sha256.Sum256(got)
		h := hex.EncodeToString(sum[:])
		if manSHA != "" && h != manSHA {
			mismatch++
			t.Errorf("%s: read %s, manifest says %s", what, h, manSHA)
		}
		bytes += int64(len(got))
		return h
	}
	for _, k := range keys {
		want, live := cur[k]
		entry, sm, err := s.headServed("b", k)
		if !live {
			if err == nil && entry != nil {
				stateErr++
				t.Errorf("%s: deleted key still served", k)
			}
		} else {
			var got []byte
			if err == nil {
				got, err = f21ReadAll(s.openServedReader(sm, byteRange{0, entry.size - 1}))
			}
			if h := digest(k, got, err, ""); h != want {
				stateErr++
				t.Errorf("%s: current %s, model says %s", k, h, want)
			}
		}
		hs, _, err := s.ListVersions("b", k)
		if err != nil {
			readErr++
			t.Errorf("%s: versions: %v", k, err)
			continue
		}
		var seen []string
		for _, hv := range hs {
			man, err := s.readVerifiedManifest(hv.manifestUUID, hv.manifestSHA256)
			var got []byte
			manSHA := ""
			if err == nil {
				manSHA = man.ObjectSHA256
				got, err = f21ReadAll(s.openObjectReader(man, byteRange{0, man.TotalLength - 1}))
			}
			seen = append(seen, digest(k+" history", got, err, manSHA))
		}
		exp := slices.Clone(hist[k])
		slices.Sort(exp)
		slices.Sort(seen)
		if !slices.Equal(exp, seen) {
			stateErr++
			t.Errorf("%s: history %d versions, model says %d (or contents differ)", k, len(seen), len(exp))
		}
	}
	f21Emit(t, map[string]any{"kind": "F21_READ", "to": to, "keys": len(keys), "objects": objects, "bytes": bytes,
		"mismatch": mismatch, "read_errors": readErr, "state_errors": stateErr, "cpu_s": f21CPU() - c0,
		"wall_s": time.Since(w0).Seconds()})
}
