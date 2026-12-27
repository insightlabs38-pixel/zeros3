package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func lineRanges2250(src ComposeSource, old, new []byte) (ranges []RootRange, literal int64) {
	type span struct{ off, n int64 }
	m := map[string]span{}
	var at int64
	for _, b := range bytes.SplitAfter(old, []byte{10}) {
		if len(b) == 0 {
			continue
		}
		key := string(b)
		if _, ok := m[key]; !ok {
			m[key] = span{at, int64(len(b))}
		}
		at += int64(len(b))
	}
	for _, b := range bytes.SplitAfter(new, []byte{10}) {
		if len(b) == 0 {
			continue
		}
		if z, ok := m[string(b)]; ok {
			if n := len(ranges); n > 0 && ranges[n-1].From != nil && ranges[n-1].Offset+*ranges[n-1].Length == z.off {
				v := *ranges[n-1].Length + z.n
				ranges[n-1].Length = &v
				continue
			}
			ln := z.n
			ranges = append(ranges, RootRange{From: &src, Offset: z.off, Length: &ln})
		} else {
			literal += int64(len(b))
			if n := len(ranges); n > 0 && ranges[n-1].Data != nil {
				ranges[n-1].Data = append(ranges[n-1].Data, b...)
			} else {
				ranges = append(ranges, RootRange{Data: bytes.Clone(b)})
			}
		}
	}
	return
}

type consumerFiles2250 struct {
	files  map[string][]byte
	info   map[string]FileTreeInfo
	chunks map[[32]byte]int64
	gen    uint64
	commit [32]byte
}

func captureConsumer2250(s *Store, tree string) (out consumerFiles2250, e error) {
	rd, e := s.FileTreeOpenReader(tree, 0)
	if e != nil {
		return out, e
	}
	defer rd.Close()
	out = consumerFiles2250{files: map[string][]byte{}, info: map[string]FileTreeInfo{}, chunks: map[[32]byte]int64{}, gen: rd.root.Gen, commit: rd.root.commit}
	e = rd.Walk("", func(i FileTreeInfo) error {
		if i.Type != 0 {
			return nil
		}
		f, e := rd.Open(i.Path)
		if e != nil {
			return e
		}
		b, e := io.ReadAll(io.NewSectionReader(f, 0, i.Size))
		if e != nil {
			return e
		}
		out.files[i.Path], out.info[i.Path] = b, i
		if strings.HasPrefix(i.Path, "state/") {
			ex, e := rd.st.view.extents(i.Ino, 0, i.Size)
			if e != nil {
				return e
			}
			for _, v := range ex {
				v.chunks(func(h [32]byte, n int64) { out.chunks[h] = n })
			}
		}
		return nil
	})
	return out, e
}
func TestBacklogNativeConsumerShardCompose2250(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	lines := bytes.Split(raw, []byte{10})
	mk := func(i, id, key, when int) []byte {
		b, e := json.Marshal(map[string]any{"key": fmt.Sprintf("line-%08d", key), "id": fmt.Sprintf("id-%08d", id), "t": when, "value": string(lines[i%len(lines)])})
		must(e)
		return append(b, 10)
	}
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("compose2250"))
	cred := Credentials{AccessKeyID: "LOCAL2250", SecretAccessKey: "ConsumerExactCompose"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	cc := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
	uri := "s3://compose2250/actual"
	sc, e := newStreamClient(cc, uri)
	must(e)
	var input bytes.Buffer
	for i := 0; i < 20000; i++ {
		input.Write(mk(i, i, i, 100000+i))
	}
	_, e = sc.append(ctx, bytes.NewReader(input.Bytes()), StreamAppendConfig{Rule: streamRule{Time: "t", TimeFormat: "unix_ms"}, At: -1})
	must(e)
	a := ConsumeConfig{Source: uri, Tree: newUUIDv7(), Rule: ConsumeRule{Key: "key", ID: "id"}, Shards: 256}
	b := a
	b.Tree = newUUIDv7()
	ar, e := Consume(ctx, cc, a)
	must(e)
	br, e := Consume(ctx, cc, b)
	must(e)
	if ar.Generation != br.Generation {
		t.Fatal("initial generation")
	}
	for stage, c := range []struct {
		name        string
		count, keys int
	}{{"narrow", 40, 4}, {"broad", 5000, 20000}} {
		prior, e := captureConsumer2250(s, b.Tree)
		must(e)
		beforeA, e := captureConsumer2250(s, a.Tree)
		must(e)
		for k, v := range prior.files {
			if k == consumeProgress {
				continue
			}
			if !bytes.Equal(v, beforeA.files[k]) {
				t.Fatal("before exact state", k)
			}
		}
		if len(prior.files) != len(beforeA.files) {
			t.Fatal("before file coverage")
		}
		var pa, pb ConsumeProgress
		must(json.Unmarshal(beforeA.files[consumeProgress], &pa))
		must(json.Unmarshal(prior.files[consumeProgress], &pb))
		if pa.Receipt != nil {
			pa.Receipt.Time = ""
		}
		if pb.Receipt != nil {
			pb.Receipt.Time = ""
		}
		if !reflect.DeepEqual(pa, pb) {
			t.Fatal("before progress semantics", pa, pb)
		}

		var suf bytes.Buffer
		for i := 0; i < c.count; i++ {
			k := i % c.keys
			if c.name == "broad" {
				k = (i * 97) % c.keys
			}
			suf.Write(mk(50000+i+stage*10000, 50000+i+stage*10000, k, 300000+i+stage*10000))
		}
		_, e = sc.append(ctx, bytes.NewReader(suf.Bytes()), StreamAppendConfig{At: -1})
		must(e)
		ar, e = Consume(ctx, cc, a)
		must(e)
		after, e := captureConsumer2250(s, a.Tree)
		must(e)
		if after.gen != prior.gen+1 {
			t.Fatal("one native generation required", after.gen, prior.gen)
		}
		stock := TransactionRoot{Tree: b.Tree, Expect: prior.gen, Commitment: fmt.Sprintf("%x", prior.commit)}
		candidate := stock
		var chosen, lit, full int64
		for _, name := range slices.Sorted(maps2keys2250(after.files)) {
			nw := after.files[name]
			old, exists := prior.files[name]
			if bytes.Equal(old, nw) && exists {
				continue
			}
			p := FileTreeOp{Op: "put", Path: name, Data: nw, Mtime: "@0.000000000"}
			if strings.HasPrefix(name, "ids/") && exists && bytes.HasPrefix(nw, old) && len(old) > 0 {
				p = FileTreeOp{Op: "append", Path: name, Data: nw[len(old):]}
			}
			op := p
			if strings.HasPrefix(name, "state/") && exists && len(old) > 0 && len(nw) > 0 {
				source := ComposeSource{Tree: b.Tree, Generation: prior.gen, Commitment: fmt.Sprintf("%x", prior.commit), Path: name}
				r, l := lineRanges2250(source, old, nw)
				q := FileTreeOp{Op: "compose", Path: name, Ranges: r, SHA256: fmt.Sprintf("%x", sha256.Sum256(nw)), Mtime: "@0.000000000"}
				x, e := json.Marshal(p)
				must(e)
				y, e := json.Marshal(q)
				must(e)
				full += int64(len(nw))
				if len(y) < len(x) {
					op = q
					chosen++
					lit += l
				} else {
					lit += int64(len(nw))
				}
			}
			stock.Do = append(stock.Do, p)
			candidate.Do = append(candidate.Do, op)
		}
		for k := range prior.files {
			if _, ok := after.files[k]; !ok {
				t.Fatal("unexpected removed state file", k)
			}
		}
		sr := TransactionRequest{Version: 2, Roots: []TransactionRoot{stock}}
		cr := TransactionRequest{Version: 2, Roots: []TransactionRoot{candidate}}
		sb, e := json.Marshal(sr)
		must(e)
		cb, e := json.Marshal(cr)
		must(e)
		out, e := postTransaction(cc, &cr, "")
		must(e)
		if len(out.Roots) != 1 || out.Roots[0].Generation != prior.gen+1 {
			t.Fatal("atomic generation")
		}
		actual, e := captureConsumer2250(s, b.Tree)
		must(e)
		if !reflect.DeepEqual(actual.files, after.files) {
			t.Fatal("exact consumer state progress bytes")
		}
		for k, x := range after.info {
			y := actual.info[k]
			if x.Mode != y.Mode || !x.Mtime.Equal(y.Mtime) {
				t.Fatal("metadata mismatch", k, x, y)
			}
		}
		ck, e := CheckConsumer(ctx, cc, b.Tree, actual.gen)
		must(e)
		if !ck.Equal {
			t.Fatal("native consumer check", ck)
		}
		footprint := func(x map[[32]byte]int64) (all, new int64) {
			for h, n := range x {
				all += n
				if _, ok := prior.chunks[h]; !ok {
					new += n
				}
			}
			return
		}
		ao, an := footprint(after.chunks)
		bo, bn := footprint(actual.chunks)
		t.Logf("actual %s stock_json=%d adaptive_json=%d compose_shards=%d full_state=%d literal_state=%d stock_cas=%d/%d adaptive_cas=%d/%d exact state/progress", c.name, len(sb), len(cb), chosen, full, lit, ao, an, bo, bn)
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
}
func maps2keys2250[V any](m map[string]V) func(func(string) bool) {
	return func(y func(string) bool) {
		for k := range m {
			if !y(k) {
				return
			}
		}
	}
}
