package main

// DF227: consumers (section 16zj9). The state a consumer publishes equals that of a separate model of the rule over the
// lines it read, whatever runs, stops, crashes and appends came between; offset and state are one generation; a stream
// that is not the one it read, a gap left by retention and a stale run are refused; a consumer goes on after a capture is
// sent to another server.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	mrand "math/rand"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
)

// df227Event is a line of the test's streams: a key, an operation ID, an event time, and sometimes a deletion.
func df227Lines(rnd *mrand.Rand, n, keys int, first int) []byte {
	var b bytes.Buffer
	ids := []string{}
	for i := range n {
		id := fmt.Sprintf("op-%d", first+i)
		if len(ids) > 0 && rnd.Intn(12) == 0 { // a repeated operation, sent again
			id = ids[rnd.Intn(len(ids))]
		}
		ids = append(ids, id)
		t := int64(1_700_000_000_000_000 + (first+i)*1000)
		if rnd.Intn(8) == 0 { // late
			t -= int64(rnd.Intn(50_000_000))
		}
		k := fmt.Sprintf("k%03d", rnd.Intn(keys))
		switch rnd.Intn(30) {
		case 0:
			b.WriteString("not json\n")
			continue
		case 1:
			fmt.Fprintf(&b, `{"id":%q,"t":%d}`+"\n", id, t) // no key
			continue
		}
		op := "put"
		if rnd.Intn(9) == 0 {
			op = "delete"
		}
		fmt.Fprintf(&b, `{"key":%q,"id":%q,"t":%d,"op":%q,"n":%d,"pad":%q}`+"\n", k, id, t, op, first+i, strings.Repeat("x", rnd.Intn(200)))
	}
	return b.Bytes()
}

// df227Model applies the documented rule to lines from scratch, without the engine's code: the latest line of each key in
// stream order (or by time, ties by stream order), a line whose ID was applied changes nothing, op=delete removes.
type df227Want struct {
	off  int64
	t    int64
	del  bool
	line string
}

func df227Model(data []byte, origin int64, byTime bool) (map[string]df227Want, ConsumeCounts) {
	state, ids := map[string]df227Want{}, map[string]bool{}
	var c ConsumeCounts
	off := origin
	for _, line := range strings.SplitAfter(string(data[origin:]), "\n") {
		if !strings.HasSuffix(line, "\n") {
			break
		}
		at := off
		off += int64(len(line))
		line = strings.TrimSuffix(line, "\n")
		c.Lines++
		var e struct {
			Key *string `json:"key"`
			ID  *string `json:"id"`
			T   *int64  `json:"t"`
			Op  string  `json:"op"`
		}
		if json.Unmarshal([]byte(line), &e) != nil || e.Key == nil {
			c.Skipped++
			continue
		}
		if e.ID != nil {
			if ids[*e.ID] {
				c.Duplicates++
				continue
			}
			ids[*e.ID] = true
		}
		old, had := state[*e.Key]
		if had && *e.T < old.t {
			c.Late++
			if byTime {
				continue
			}
		}
		w := df227Want{off: at, t: *e.T, del: e.Op == "delete", line: line}
		if w.del {
			c.Deletes++
		} else {
			c.Applied++
		}
		state[*e.Key] = w
	}
	for _, w := range state {
		if !w.del {
			c.Keys++
		}
	}
	return state, c
}

var df227Rule = ConsumeRule{Key: "key", ID: "id", Time: "t", TimeFormat: "unix_us", Delete: "op=delete"}

func df227StreamConfig() StreamAppendConfig {
	return StreamAppendConfig{Rule: streamRule{Time: "t", Series: "key", TimeFormat: "unix_us"}, Segment: 24 << 10, Block: 2 << 10, Batch: 1500, At: -1}
}

// df227Compare reads every key of the model from the consumer's generation and compares.
func df227Compare(t *testing.T, cfg syncClientConfig, tree string, want map[string]df227Want, counts ConsumeCounts) ConsumeProgress {
	t.Helper()
	h, err := openConsumer(cfg, tree, 0)
	mustOK(t, err)
	defer h.close()
	if h.p.Counts != counts {
		t.Fatalf("counts %+v, the model %+v", h.p.Counts, counts)
	}
	st, err := newConsumeState(h.p, h.shard)
	mustOK(t, err)
	n := 0
	for i := range st.shards {
		mustOK(t, st.get(i))
		n += len(st.shards[i])
	}
	if n != len(want) {
		t.Fatalf("%d entries, the model has %d", n, len(want))
	}
	for k, w := range want {
		e := st.shards[st.shard(k)][k]
		if e == nil || e.O != w.off || e.D != w.del || (!w.del && string(e.V) != w.line) || e.T == nil || *e.T != w.t {
			t.Fatalf("key %s: %+v, the model %+v", k, e, w)
		}
	}
	return h.p
}

func TestDF227ConsumeExact(t *testing.T) {
	for _, order := range []string{"stream", "time"} {
		t.Run(order, func(t *testing.T) {
			l := newDF177Lab(t)
			ctx := context.Background()
			rnd := mrand.New(mrand.NewSource(227))
			rule := df227Rule
			rule.Order = order
			tree := newUUIDv7()
			var data []byte
			for round := range 6 {
				more := df227Lines(rnd, 300+rnd.Intn(500), 40, len(data))
				data = append(data, more...)
				l.add("s", more, df227StreamConfig())
				// runs that stop anywhere, and publish every few lines
				for run := range 2 {
					cfg := ConsumeConfig{Source: "s3://b/s", Tree: tree, Rule: rule, Shards: 16, Every: int64(1 + rnd.Intn(200))}
					if run == 0 {
						cfg.Stop = int64(rnd.Intn(len(data)))
					}
					_, err := Consume(ctx, l.cfg, cfg)
					mustOK(t, err)
				}
				want, counts := df227Model(data, 0, order == "time")
				p := df227Compare(t, l.cfg, tree, want, counts)
				if p.Offset != int64(len(data)) {
					t.Fatalf("round %d: offset %d of %d", round, p.Offset, len(data))
				}
				chk, err := CheckConsumer(ctx, l.cfg, tree, 0)
				mustOK(t, err)
				if !chk.Equal || chk.Counts != counts {
					t.Fatalf("round %d: check %+v", round, chk)
				}
			}
			// The same bytes read by one run give the same files.
			other := newUUIDv7()
			_, err := Consume(ctx, l.cfg, ConsumeConfig{Source: "s3://b/s", Tree: other, Rule: rule, Shards: 16})
			mustOK(t, err)
			a, err := openConsumer(l.cfg, tree, 0)
			mustOK(t, err)
			defer a.close()
			b, err := openConsumer(l.cfg, other, 0)
			mustOK(t, err)
			defer b.close()
			for i := range 16 {
				x, y, err := a.shard(i)
				mustOK(t, err)
				u, v, err := b.shard(i)
				mustOK(t, err)
				if !bytes.Equal(x, u) || !bytes.Equal(y, v) {
					t.Fatalf("shard %d differs between many runs and one", i)
				}
			}
		})
	}
}

// A crash between reading and publishing loses nothing and applies nothing twice; a run that another passed is refused.
func TestDF227ConsumeCrashAndFence(t *testing.T) {
	l := newDF177Lab(t)
	ctx := context.Background()
	rnd := mrand.New(mrand.NewSource(1227))
	data := df227Lines(rnd, 2000, 60, 0)
	l.add("s", data, df227StreamConfig())
	tree := newUUIDv7()
	crash := errors.New("crash")
	n := 0
	cfg := ConsumeConfig{Source: "s3://b/s", Tree: tree, Rule: df227Rule, Shards: 8, Every: 300}
	cfg.beforePublish = func() error {
		if n++; n == 3 {
			return crash
		}
		return nil
	}
	if _, err := Consume(ctx, l.cfg, cfg); !errors.Is(err, crash) {
		t.Fatalf("%v", err)
	}
	h, err := openConsumer(l.cfg, tree, 0)
	mustOK(t, err)
	if h.gen != 2 || h.p.Offset == 0 || h.p.Offset >= int64(len(data)) {
		t.Fatalf("after the crash: generation %d offset %d", h.gen, h.p.Offset)
	}
	h.close()
	cfg.beforePublish = nil
	res, err := Consume(ctx, l.cfg, cfg)
	mustOK(t, err)
	want, counts := df227Model(data, 0, false)
	df227Compare(t, l.cfg, tree, want, counts)
	if res.From == 0 {
		t.Fatal("it began again from the start")
	}

	// Two runs: the second publishes while the first holds what it read; the first is refused, the state is the second's.
	more := df227Lines(rnd, 500, 60, len(data))
	data = append(data, more...)
	l.add("s", more, df227StreamConfig())
	cfg.beforePublish = func() error {
		cfg2 := cfg
		cfg2.beforePublish = nil
		_, err := Consume(ctx, l.cfg, cfg2)
		return err
	}
	if _, err := Consume(ctx, l.cfg, cfg); err == nil || !strings.Contains(err.Error(), "publishing generation") {
		t.Fatalf("a stale run published: %v", err)
	}
	want, counts = df227Model(data, 0, false)
	df227Compare(t, l.cfg, tree, want, counts)
	chk, err := CheckConsumer(ctx, l.cfg, tree, 0)
	mustOK(t, err)
	if !chk.Equal {
		t.Fatalf("%+v", chk)
	}
}

// Retention past what it read is a gap: refused, or noted with -resync; a stream made again under the name is refused.
func TestDF227ConsumeGapAndSource(t *testing.T) {
	l := newDF177Lab(t)
	ctx := context.Background()
	rnd := mrand.New(mrand.NewSource(2227))
	data := df227Lines(rnd, 1500, 30, 0)
	l.add("s", data, df227StreamConfig())
	tree := newUUIDv7()
	cfg := ConsumeConfig{Source: "s3://b/s", Tree: tree, Rule: df227Rule, Shards: 4, Stop: 20 << 10}
	_, err := Consume(ctx, l.cfg, cfg)
	mustOK(t, err)
	more := df227Lines(rnd, 3000, 30, len(data))
	data = append(data, more...)
	l.add("s", more, df227StreamConfig())
	r, err := l.client("s").retain(ctx, nil, 30<<10, false)
	mustOK(t, err)
	if r.Start <= 20<<10 {
		t.Fatalf("retention kept everything: %+v", r)
	}
	cfg.Stop = 0
	// A consumer with a hold keeps the stream from its place: retention stops there, and after release it does not.
	held := ConsumeConfig{Source: "s3://b/s", Tree: newUUIDv7(), Rule: df227Rule, Shards: 4, Every: 50, Hold: time.Hour}
	got, err := Consume(ctx, l.cfg, held)
	mustOK(t, err)
	hp, err := openConsumer(l.cfg, held.Tree, 0)
	mustOK(t, err)
	more2 := df227Lines(rnd, 3000, 30, len(data))
	data = append(data, more2...)
	l.add("s", more2, df227StreamConfig())
	if h, err := l.client("s").retain(ctx, nil, 0, false); err != nil || !strings.HasPrefix(h.HeldBy, "consumer/"+held.Tree+"/") || h.Start > hp.p.Receipt.Proof.Base {
		t.Fatalf("retention past a held consumer (%s, at %d): %+v %v", got.Hold, hp.p.Offset, h, err)
	}
	if _, err := Consume(ctx, l.cfg, ConsumeConfig{Source: "s3://b/s", Tree: held.Tree}); err != nil {
		t.Fatalf("the held consumer: %v", err)
	}
	if _, err := l.client("s").release(ctx, held.Tree); err != nil {
		t.Fatal(err)
	}
	if _, err := Consume(ctx, l.cfg, cfg); !errors.Is(err, errConsumeGap) {
		t.Fatalf("%v", err)
	}
	cfg.Resync = true
	res, err := Consume(ctx, l.cfg, cfg)
	mustOK(t, err)
	if now, _ := l.client("s").catalog(ctx); res.Gap == nil || res.Gap.To != now.start || res.Offset != int64(len(data)) {
		t.Fatalf("%+v", res)
	}
	if _, err := CheckConsumer(ctx, l.cfg, tree, 0); err == nil || !strings.Contains(err.Error(), "gaps") {
		t.Fatalf("a consumer with a gap was checked: %v", err)
	}

	// Another consumer of a stream that is deleted and made again with other lines under the same name.
	tree2 := newUUIDv7()
	_, err = Consume(ctx, l.cfg, ConsumeConfig{Source: "s3://b/t", Tree: tree2, Rule: df227Rule, Shards: 4})
	if err == nil {
		t.Fatal("a consumer of no stream")
	}
	first := df227Lines(rnd, 400, 10, 0)
	l.add("t", first, df227StreamConfig())
	_, err = Consume(ctx, l.cfg, ConsumeConfig{Source: "s3://b/t", Tree: tree2, Rule: df227Rule, Shards: 4})
	mustOK(t, err)
	c := l.client("t")
	cat, err := c.catalog(ctx)
	mustOK(t, err)
	keys := []string{c.prefix + "catalog", c.key("log", cat.end), c.key("idx", cat.end)}
	for _, s := range cat.segs {
		keys = append(keys, c.key("log", s.Base), c.key("idx", s.Base))
	}
	for _, k := range keys {
		mustOK(t, l.srv.store.DeleteObject("b", k))
	}
	l.add("t", df227Lines(rnd, 500, 10, 0), df227StreamConfig())
	if _, err := Consume(ctx, l.cfg, ConsumeConfig{Source: "s3://b/t", Tree: tree2}); !errors.Is(err, errConsumeSource) {
		t.Fatalf("%v", err)
	}
	if _, err := Consume(ctx, l.cfg, ConsumeConfig{Source: "s3://b/s", Tree: tree2}); !errors.Is(err, errConsumeSource) {
		t.Fatalf("%v", err)
	}
}

// A capture of the stream and the consumer, sent to a second server, goes on there and checks.
func TestDF227ConsumeTransfer(t *testing.T) {
	ctx := context.Background()
	a, b := df163Open(t, t.TempDir()), df163Open(t, t.TempDir())
	ca, cb := df145Serve(t, a), df145Serve(t, b)
	mustOK(t, a.CreateBucket("b"))
	mustOK(t, b.CreateBucket("b"))
	rnd := mrand.New(mrand.NewSource(3227))
	stream := func(cfg syncClientConfig) *streamClient {
		c, err := newStreamClient(cfg, "s3://b/log")
		mustOK(t, err)
		return c
	}
	data := df227Lines(rnd, 2500, 50, 0)
	_, err := stream(ca).append(ctx, bytes.NewReader(data), df227StreamConfig())
	mustOK(t, err)
	tree := newUUIDv7()
	cfg := ConsumeConfig{Source: "s3://b/log", Tree: tree, Rule: df227Rule, Shards: 16}
	_, err = Consume(ctx, ca, cfg)
	mustOK(t, err)
	capt := df179Take(t, a, "", CaptureMember{Name: "log", Kind: "snapshot", Bucket: "b", Prefix: "log"}, CaptureMember{Name: "consumer", Kind: "tree", ID: tree})
	_, err = sendCapture(rootTransferConfig{Source: ca, Dest: cb, ID: capt.Series, Generation: capt.Generation, Workers: 3})
	mustOK(t, err)
	dest := cb
	dest.Bucket = "b"
	res, err := restoreNamespace(restoreNamespaceConfig{Snapshot: cb, SnapshotID: capt.Members[0].ID, Dest: dest, DestPrefix: "log"})
	if err != nil || len(res.Failures) > 0 {
		t.Fatalf("%+v %v", res, err)
	}
	// The source goes on at its own server; the copy is a stream of its own from the captured instant.
	more := df227Lines(rnd, 800, 50, len(data))
	_, err = stream(cb).append(ctx, bytes.NewReader(more), df227StreamConfig())
	mustOK(t, err)
	got, err := Consume(ctx, cb, cfg)
	mustOK(t, err)
	if got.From != int64(len(data)) {
		t.Fatalf("it went on from %d, the capture held %d", got.From, len(data))
	}
	all := append(slices.Clone(data), more...)
	want, counts := df227Model(all, 0, false)
	df227Compare(t, cb, tree, want, counts)
	chk, err := CheckConsumer(ctx, cb, tree, 0)
	mustOK(t, err)
	if !chk.Equal {
		t.Fatalf("%+v", chk)
	}
	// The same stream restored under another name is the same stream (its ID): a copy of the consumer goes on there.
	res2, err := restoreNamespace(restoreNamespaceConfig{Snapshot: cb, SnapshotID: capt.Members[0].ID, Dest: dest, DestPrefix: "copy"})
	if err != nil || len(res2.Failures) > 0 {
		t.Fatalf("%+v %v", res2, err)
	}
	var copied struct {
		Tree string `json:"tree"`
	}
	mustOK(t, (treeClient{cb}).do("POST", "fork", url.Values{"tree": {tree}, "generation": {"1"}}, nil, &copied))
	if got, err := Consume(ctx, cb, ConsumeConfig{Source: "s3://b/copy", Tree: copied.Tree}); err != nil || got.From != int64(len(data)) || got.Offset != int64(len(data)) {
		t.Fatalf("the copy under another name: %+v %v", got, err)
	}
	// A fork of an older generation numbers its generations anew, and goes on from that generation's offset.
	var fork struct {
		Tree string `json:"tree"`
	}
	mustOK(t, (treeClient{cb}).do("POST", "fork", url.Values{"tree": {tree}, "generation": {"1"}}, nil, &fork))
	got, err = Consume(ctx, cb, ConsumeConfig{Source: "s3://b/log", Tree: fork.Tree})
	mustOK(t, err)
	if got.From != int64(len(data)) || got.Generation != 2 {
		t.Fatalf("the fork: %+v", got)
	}
	df227Compare(t, cb, fork.Tree, want, counts)
}

// Below an owner's prefix: the owner's stream, a consumer that becomes the owner's, and another owner that sees neither.
func TestDF227ConsumeOwner(t *testing.T) {
	ctx := context.Background()
	a := df163Open(t, t.TempDir())
	ca := df145Serve(t, a)
	for _, n := range []string{"team", "rival"} {
		must2(a.ownCreate(OwnerRequest{Op: "create", Name: n}))
	}
	at := func(o string) syncClientConfig {
		x := ca
		x.Endpoint += zeros3OwnerPrefix + o
		x.found = nil
		return x
	}
	for _, o := range []string{"team", "rival"} {
		resp, b, err := at(o).signAndDo(ctx, "PUT", "/"+o+"-logs", nil, nil)
		if mustOK(t, err); resp.StatusCode != 200 {
			t.Fatalf("%d %s", resp.StatusCode, b)
		}
	}
	rnd := mrand.New(mrand.NewSource(4227))
	data := df227Lines(rnd, 1500, 40, 0)
	c, err := newStreamClient(at("team"), "s3://team-logs/s")
	mustOK(t, err)
	_, err = c.append(ctx, bytes.NewReader(data), df227StreamConfig())
	mustOK(t, err)
	tree := newUUIDv7()
	cfg := ConsumeConfig{Source: "s3://team-logs/s", Tree: tree, Rule: df227Rule, Shards: 8, Every: 500}
	_, err = Consume(ctx, at("team"), cfg)
	mustOK(t, err)
	if o := a.ownerOf("tree", tree); o == nil || o.rec.Name != "team" {
		t.Fatalf("the consumer's tree belongs to %v", o)
	}
	want, counts := df227Model(data, 0, false)
	df227Compare(t, at("team"), tree, want, counts)
	chk, err := CheckConsumer(ctx, at("team"), tree, 0)
	if mustOK(t, err); !chk.Equal {
		t.Fatalf("%+v", chk)
	}
	if _, err := openConsumer(at("rival"), tree, 0); !errors.Is(err, errConsumeNone) {
		t.Fatalf("another owner read the consumer: %v", err)
	}
	if _, err := Consume(ctx, at("rival"), cfg); err == nil {
		t.Fatal("another owner read the stream")
	}
	other, err := newStreamClient(at("rival"), "s3://rival-logs/s")
	mustOK(t, err)
	_, err = other.append(ctx, bytes.NewReader(data[:bytes.LastIndexByte(data[:4096], '\n')+1]), df227StreamConfig())
	mustOK(t, err)
	cfg.Source = "s3://rival-logs/s"
	if _, err := Consume(ctx, at("rival"), cfg); err == nil || !strings.Contains(err.Error(), "publishing") {
		t.Fatalf("another owner published into the team's consumer: %v", err)
	}
	df227Compare(t, at("team"), tree, want, counts)
}

// A consumer of the change feed (DF224) keeps the current object of every key, by version and ETag, through plain and
// versioned writes, deletes and markers, a delete by version that makes an older one current again, a transaction that
// moves a prefix, one that publishes a tree generation beside an object, and a lifecycle pass; a crash before publication;
// a fold that takes the history its cursor needs (refused, then a resync from a snapshot, noted). Against a model kept from
// the requests' own answers and against the store's snapshot.
func TestDF227ConsumeFeed(t *testing.T) {
	df144Small(t, 2<<20)
	s := df188Open(t, t.TempDir())
	lab := newDF203Lab(t, s)
	ts := httptest.NewServer(lab.h)
	defer ts.Close()
	cfg := syncClientConfig{Endpoint: ts.URL, Region: lab.signer.region, Creds: Credentials{AccessKeyID: lab.signer.accessKey, SecretAccessKey: lab.signer.secretKey}}
	ctx := context.Background()
	for _, b := range []string{"p", "v"} {
		lab.want(200, "PUT", "/"+b, "")
	}
	lab.want(200, "PUT", "/v?versioning", `<VersioningConfiguration><Status>Enabled</Status></VersioningConfiguration>`)
	rnd := mrand.New(mrand.NewSource(5227))
	type ver struct{ id, etag string }
	model := map[string]map[string][]ver{"p": {}, "v": {}} // the versions of a key, oldest first; "" etag: a marker
	tag := func(x string) string { return strings.Trim(x, `"`) }
	put := func(b, k string) {
		w := lab.want(200, "PUT", "/"+b+"/"+k, strings.Repeat(fmt.Sprint(rnd.Int63()), 1+rnd.Intn(30)))
		v := ver{w.Header().Get("x-amz-version-id"), tag(w.Header().Get("ETag"))}
		if b == "p" {
			model[b][k] = nil
		}
		model[b][k] = append(model[b][k], v)
	}
	del := func(b, k string) {
		w := lab.do("DELETE", "/"+b+"/"+k, "")
		if w.Code != 204 {
			t.Fatalf("DELETE %s/%s: %d", b, k, w.Code)
		}
		if b == "p" {
			delete(model[b], k)
		} else if vs := model[b][k]; len(vs) > 0 && vs[len(vs)-1].etag != "" {
			model[b][k] = append(vs, ver{w.Header().Get("x-amz-version-id"), ""})
		}
	}
	current := func(b string) map[string]string {
		out := map[string]string{}
		for k, vs := range model[b] {
			if len(vs) > 0 && vs[len(vs)-1].etag != "" {
				out[k] = vs[len(vs)-1].etag
			}
		}
		return out
	}
	trees := map[string]string{"p": newUUIDv7(), "v": newUUIDv7()}
	compare := func(what, b string) {
		t.Helper()
		h, err := openConsumer(cfg, trees[b], 0)
		mustOK(t, err)
		st, err := newConsumeState(h.p, h.shard)
		mustOK(t, err)
		got := map[string]string{}
		for i := range st.shards {
			mustOK(t, st.get(i))
			for k, e := range st.shards[i] {
				if !e.D {
					var o ChangeObject
					mustOK(t, json.Unmarshal(e.V, &o))
					got[k] = tag(o.ETag)
				}
			}
		}
		if want := current(b); !maps.Equal(got, want) {
			t.Fatalf("%s: bucket %s: the consumer has %d keys, the requests made %d: %v / %v", what, b, len(got), len(want), got, want)
		}
		chk, err := CheckConsumer(ctx, cfg, trees[b], 0)
		mustOK(t, err)
		if !chk.Equal {
			t.Fatalf("%s: bucket %s: against the snapshot %+v", what, b, chk)
		}
	}
	run := func(what string, c ConsumeConfig) ConsumeResult {
		t.Helper()
		var res ConsumeResult
		for _, b := range []string{"p", "v"} {
			c.Source, c.Tree, c.Shards, c.Every = "changes:s3://"+b, trees[b], 8, int64(1+rnd.Intn(40))
			r, err := Consume(ctx, cfg, c)
			mustOK(t, err)
			compare(what, b)
			res = r
		}
		return res
	}
	for _, b := range []string{"p", "v"} {
		for i := range 40 {
			put(b, fmt.Sprintf("old/k%02d", i%25))
		}
	}
	run("first", ConsumeConfig{})
	for round := range 6 {
		for range 30 {
			b, k := []string{"p", "v"}[rnd.Intn(2)], fmt.Sprintf("%s/k%02d", []string{"old", "new"}[rnd.Intn(2)], rnd.Intn(25))
			if rnd.Intn(4) == 0 {
				del(b, k)
			} else {
				put(b, k)
			}
		}
		switch round {
		case 1: // a delete by version of a marker: the version below it is current again
			for k, vs := range model["v"] {
				if n := len(vs); n > 1 && vs[n-1].etag == "" {
					lab.want(204, "DELETE", "/v/"+k+"?versionId="+vs[n-1].id, "")
					model["v"][k] = vs[:n-1]
					break
				}
			}
		case 2: // a transaction that moves a prefix
			res, err := postTransaction(cfg, &TransactionRequest{Do: []TransactionChange{{MovePrefix: "s3://p/new/", To: "s3://p/moved/", Replace: true}}}, "")
			mustOK(t, err)
			for k, vs := range model["p"] {
				if rest, ok := strings.CutPrefix(k, "new/"); ok {
					model["p"]["moved/"+rest] = vs
					delete(model["p"], k)
				}
			}
			if res.Written == 0 {
				t.Fatal("nothing moved")
			}
		case 3: // a generation of a tree and the object that names it, in one transaction; a consumer of the whole store has both
			tree := newUUIDv7()
			whole := newUUIDv7()
			_, err := Consume(ctx, cfg, ConsumeConfig{Source: "changes:s3://", Tree: whole, Shards: 4})
			mustOK(t, err)
			res, err := postTransaction(cfg, &TransactionRequest{Roots: []TransactionRoot{{Tree: tree, Create: true, Do: []FileTreeOp{{Op: "put", Path: "a", Data: []byte("x")}}}},
				Do: []TransactionChange{{Put: "s3://p/pointer", Text: &tree}}}, "")
			mustOK(t, err)
			model["p"]["pointer"] = []ver{{res.Objects[0].VersionID, tag(res.Objects[0].ETag)}}
			_, err = Consume(ctx, cfg, ConsumeConfig{Source: "changes:s3://", Tree: whole})
			mustOK(t, err)
			h, err := openConsumer(cfg, whole, 0)
			mustOK(t, err)
			st, err := newConsumeState(h.p, h.shard)
			mustOK(t, err)
			mustOK(t, st.get(st.shard("/tree/"+tree)))
			mustOK(t, st.get(st.shard("p/pointer")))
			r, ptr := st.shards[st.shard("/tree/"+tree)]["/tree/"+tree], st.shards[st.shard("p/pointer")]["p/pointer"]
			if r == nil || ptr == nil || r.O != ptr.O || !strings.Contains(string(r.V), `"generation":1`) || !strings.Contains(string(r.V), res.Roots[0].Commitment) {
				t.Fatalf("the whole store's consumer: root %+v, pointer %+v", r, ptr)
			}
			chk, err := CheckConsumer(ctx, cfg, whole, 0)
			if mustOK(t, err); !chk.Equal {
				t.Fatalf("the whole store's consumer: %+v", chk)
			}
		case 4: // a lifecycle pass: what is below old/ in p expires
			lab.rules("p", df203Rule("<Prefix>old/</Prefix>", "<Expiration><Days>1</Days></Expiration>"))
			lc, err := s.lifecycleOf("p")
			mustOK(t, err)
			_, err = s.runLifecycle(ctx, "p", lc, time.Now().Add(72*time.Hour), false, nil)
			mustOK(t, err)
			for k := range model["p"] {
				if strings.HasPrefix(k, "old/") {
					delete(model["p"], k)
				}
			}
		case 5: // a crash before publication: the next run reads the same events again and applies each once
			n := 0
			c := ConsumeConfig{Source: "changes:s3://v", Tree: trees["v"]}
			c.beforePublish = func() error { n++; return errors.New("crash") }
			before, err := openConsumer(cfg, trees["v"], 0)
			mustOK(t, err)
			if _, err := Consume(ctx, cfg, c); err == nil || n != 1 {
				t.Fatalf("no crash: %v", err)
			}
			again, err := Consume(ctx, cfg, ConsumeConfig{Source: "changes:s3://v", Tree: trees["v"]})
			if mustOK(t, err); again.From != before.p.Offset || again.Generation != before.gen+1 {
				t.Fatalf("after the crash: %+v, before it %d at %d", again, before.gen, before.p.Offset)
			}
		}
		run(fmt.Sprint("round ", round), ConsumeConfig{})
	}
	// A fold takes what the cursor needs: refused; with -resync, a snapshot, and the gap is noted.
	h, err := openConsumer(cfg, trees["v"], 0)
	mustOK(t, err)
	for i := 0; ; i++ {
		put("v", fmt.Sprintf("new/k%02d", i%3))
		if _, err := s.maintainJournalSeal(1); err != nil {
			t.Fatal(err)
		}
		if st, _ := s.ChangesStatus(); st.Oldest > uint64(h.p.Offset)+1 {
			break
		}
		if i > 300 {
			t.Fatal("nothing folded")
		}
	}
	if _, err := Consume(ctx, cfg, ConsumeConfig{Source: "changes:s3://v", Tree: trees["v"]}); !errors.Is(err, errConsumeGap) {
		t.Fatalf("a consumer whose history was folded: %v", err)
	}
	res, err := Consume(ctx, cfg, ConsumeConfig{Source: "changes:s3://v", Tree: trees["v"], Resync: true})
	mustOK(t, err)
	if res.Gap == nil || res.Gap.From != h.p.Offset {
		t.Fatalf("%+v", res)
	}
	compare("after the resync", "v")
}
