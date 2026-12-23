package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

type receipt81 struct {
	Token   string
	Seq     uint64
	Request [32]byte
	Reply   nsBatchReply
}

func receipt81Identity(r nsBatchRequest) [32]byte {
	// Attempts and epoch are transport correlations. Session is a decoded
	// snapshot-cache handle; the semantic snapshot ID remains mandatory.
	r.Attempt = 0
	r.Epoch = ""
	r.Session = ""
	b, _ := json.Marshal(r)
	return sha256.Sum256(b)
}
func r81str(b []byte, s []byte) []byte {
	b = binary.AppendUvarint(b, uint64(len(s)))
	return append(b, s...)
}

var r81stages = []string{"done", "skip", "source", "snapshot", "dest", "conflict", "commit"}

func receipt81Encode(r receipt81) ([]byte, error) { return receipt81EncodeMode(r, false) }
func receipt81EncodeMode(r receipt81, prefix bool) ([]byte, error) {
	magic := "ZBR1"
	if prefix {
		magic = "ZBR2"
	}
	b := append([]byte(magic), r.Request[:]...)
	var prev [16]byte
	havePrev := false
	b = r81str(b, []byte(r.Token))
	b = binary.AppendUvarint(b, r.Seq)
	b = binary.AppendUvarint(b, uint64(r.Reply.Version))
	b = r81str(b, []byte(r.Reply.Epoch))
	// Dictionary of exact repeated result bodies, not inferred error codes.
	bodies := [][]byte{nil}
	indices := map[string]int{"": 0}
	for _, e := range r.Reply.Items {
		if _, ok := indices[string(e.Body)]; !ok {
			indices[string(e.Body)] = len(bodies)
			bodies = append(bodies, e.Body)
		}
	}
	b = binary.AppendUvarint(b, uint64(len(bodies)-1))
	for _, p := range bodies[1:] {
		b = r81str(b, p)
	}
	b = binary.AppendUvarint(b, uint64(len(r.Reply.Items)))
	for _, e := range r.Reply.Items {
		st := slices.Index(r81stages, e.Stage)
		if st < 0 || e.Status < 0 || e.Size < 0 || e.Chunks < 0 {
			return nil, fmt.Errorf("unsupported receipt fields")
		}
		flags := byte(st)
		if e.Unchanged {
			flags |= 0x80
		}
		if e.VersionID != "" {
			flags |= 0x40
		}
		b = append(b, flags)
		if e.VersionID != "" {
			if !validSnapshotID(e.VersionID) {
				return nil, fmt.Errorf("noncanonical version id")
			}
			p, err := hex.DecodeString(strings.ReplaceAll(e.VersionID, "-", ""))
			if err != nil {
				return nil, err
			}
			if prefix {
				same := 0
				if havePrev {
					for same < len(prev) && prev[same] == p[same] {
						same++
					}
				}
				b = append(b, byte(same))
				b = append(b, p[same:]...)
				copy(prev[:], p)
				havePrev = true
			} else {
				b = append(b, p...)
			}
		}
		b = binary.AppendUvarint(b, uint64(e.Status))
		b = binary.AppendUvarint(b, uint64(e.Size))
		b = binary.AppendUvarint(b, uint64(e.Chunks))
		b = binary.AppendUvarint(b, uint64(indices[string(e.Body)]))
	}
	b = binary.LittleEndian.AppendUint32(b, crc32.Checksum(b, castagnoliTable))
	return b, nil
}
func receipt81Decode(b []byte) (receipt81, error) {
	var r receipt81
	if len(b) < 40 || (string(b[:4]) != "ZBR1" && string(b[:4]) != "ZBR2") || crc32.Checksum(b[:len(b)-4], castagnoliTable) != binary.LittleEndian.Uint32(b[len(b)-4:]) {
		return r, fmt.Errorf("receipt frame")
	}
	prefix := string(b[:4]) == "ZBR2"
	var prev [16]byte
	havePrev := false
	copy(r.Request[:], b[4:36])
	left := b[36 : len(b)-4]
	u := func() (uint64, error) {
		v, n := binary.Uvarint(left)
		if n <= 0 {
			return 0, io.ErrUnexpectedEOF
		}
		left = left[n:]
		return v, nil
	}
	str := func() ([]byte, error) {
		n, e := u()
		if e != nil || n > uint64(len(left)) {
			return nil, io.ErrUnexpectedEOF
		}
		p := bytes.Clone(left[:n])
		left = left[n:]
		return p, nil
	}
	p, e := str()
	if e != nil {
		return r, e
	}
	r.Token = string(p)
	if r.Seq, e = u(); e != nil {
		return r, e
	}
	v, e := u()
	if e != nil {
		return r, e
	}
	r.Reply.Version = int(v)
	p, e = str()
	if e != nil {
		return r, e
	}
	r.Reply.Epoch = string(p)
	count, e := u()
	if e != nil || count > maxNamespaceBatchItems {
		return r, fmt.Errorf("body count")
	}
	bodies := [][]byte{nil}
	for range count {
		p, e = str()
		if e != nil {
			return r, e
		}
		bodies = append(bodies, p)
	}
	count, e = u()
	if e != nil || count > maxNamespaceBatchItems {
		return r, fmt.Errorf("item count")
	}
	for range count {
		if len(left) == 0 {
			return r, io.ErrUnexpectedEOF
		}
		flags := left[0]
		left = left[1:]
		if int(flags&0x3f) >= len(r81stages) {
			return r, fmt.Errorf("unknown stage")
		}
		o := nsBatchOutcome{Stage: r81stages[flags&0x3f], Unchanged: flags&0x80 != 0}
		if flags&0x40 != 0 {
			var uuid [16]byte
			same := 0
			if prefix {
				if len(left) == 0 {
					return r, io.ErrUnexpectedEOF
				}
				same = int(left[0])
				left = left[1:]
				if same > 16 || (!havePrev && same != 0) {
					return r, fmt.Errorf("UUID prefix")
				}
				copy(uuid[:same], prev[:same])
			}
			if len(left) < 16-same {
				return r, io.ErrUnexpectedEOF
			}
			copy(uuid[same:], left[:16-same])
			left = left[16-same:]
			copy(prev[:], uuid[:])
			havePrev = true
			id := hex.EncodeToString(uuid[:])
			o.VersionID = id[:8] + "-" + id[8:12] + "-" + id[12:16] + "-" + id[16:20] + "-" + id[20:]
		}
		v, e = u()
		if e != nil {
			return r, e
		}
		o.Status = int(v)
		v, e = u()
		if e != nil {
			return r, e
		}
		o.Size = int64(v)
		v, e = u()
		if e != nil {
			return r, e
		}
		o.Chunks = int(v)
		v, e = u()
		if e != nil || v >= uint64(len(bodies)) {
			return r, fmt.Errorf("body ordinal")
		}
		o.Body = bytes.Clone(bodies[v])
		r.Reply.Items = append(r.Reply.Items, o)
	}
	if len(left) != 0 {
		return r, fmt.Errorf("trailing receipt bytes")
	}
	again, e := receipt81EncodeMode(r, prefix)
	if e != nil || !bytes.Equal(again, b) {
		return r, fmt.Errorf("noncanonical receipt")
	}
	return r, nil
}
func receipt81Put(t *testing.T, s *Store, bucket, key string, body []byte) {
	t.Helper()
	defer s.beginOp()()
	ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.commitIngested(bucket, key, ing, "application/octet-stream", nil, putCondition{}); e != nil {
		t.Fatal(e)
	}
}
func TestBacklogBatch81(t *testing.T) {
	root := os.Getenv("ZEROS3_BATCH81_ROOT")
	var paths []string
	e := filepath.WalkDir(filepath.Join(root, "ref64-structured/cldr-dates"), func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.IsDir() {
			paths = append(paths, path)
		}
		return nil
	})
	if e != nil || len(paths) < 96 {
		t.Fatal("real CLDR corpus", e)
	}
	slices.Sort(paths)
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, b := range []string{"from", "to", "restore"} {
		if e = s.CreateBucket(b); e != nil {
			t.Fatal(e)
		}
	}
	var src [][]byte
	for i, p := range paths[:96] {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		src = append(src, b)
		receipt81Put(t, s, "from", fmt.Sprintf("key-%03d", i), b)
	}
	creds := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
	ts := httptest.NewServer(NewServer(s, creds, defaultRegion))
	defer ts.Close()
	cfg := syncClientConfig{Endpoint: ts.URL, Region: defaultRegion, Creds: creds}
	snap, e := createSnapshotRemote(cfg, "from", "")
	if e != nil {
		t.Fatal(e)
	}
	for _, op := range []string{"fork", "restore"} {
		for _, n := range []int{16, 64, 256, 512} {
			dest := "to"
			if op == "restore" {
				dest = "restore"
			}
			req := nsBatchRequest{Version: nativeBatchVersion, Op: op, Token: newUUIDv7(), Seq: 1, SourceBucket: "from", DestBucket: dest, IfUnchanged: true}
			if op == "restore" {
				req.Snapshot = snap.SnapshotID
			}
			for i := 0; i < n; i++ {
				key := fmt.Sprintf("key-%03d", i%len(src))
				d := fmt.Sprintf("%s-%d-%d", op, n, i)
				if i%11 == 0 {
					key = "missing"
				} else if i%7 == 0 {
					receipt81Put(t, s, dest, d, src[i%len(src)])
				} else if i%13 == 0 {
					receipt81Put(t, s, dest, d, []byte("a distinct preexisting object"))
				}
				req.Items = append(req.Items, nsBatchEntry{Source: key, Dest: d})
			}
			payload, _ := json.Marshal(req)
			resp, raw, e := cfg.signAndDoLimit(t.Context(), http.MethodPost, nativeBatchNamespace, payload, map[string]string{"Content-Type": "application/json"}, maxNativeBatchBytes)
			if e != nil || resp.StatusCode != http.StatusOK {
				t.Fatalf("native batch %v %s", e, raw)
			}
			var reply nsBatchReply
			if e = json.Unmarshal(raw, &reply); e != nil || len(reply.Items) != n {
				t.Fatal(e)
			}
			r := receipt81{req.Token, req.Seq, receipt81Identity(req), reply}
			b, e := receipt81Encode(r)
			if e != nil {
				t.Fatal(e)
			}
			back, e := receipt81Decode(b)
			if e != nil || !reflect.DeepEqual(r, back) {
				t.Fatal("receipt exactness", e)
			}
			// One compact complete reply per batch is not atomic with the native per-entry
			// commit groups. This fixture prices a representation only.
			existing, _ := json.Marshal(r)
			var z bytes.Buffer
			w, _ := flate.NewWriter(&z, flate.BestSpeed)
			w.Write(existing)
			w.Close()
			pb, e := receipt81EncodeMode(r, true)
			if e != nil {
				t.Fatal(e)
			}
			pr, e := receipt81Decode(pb)
			if e != nil || !reflect.DeepEqual(pr, r) {
				t.Fatal("prefix exactness", e)
			}
			zip := func(v []byte) int {
				var c bytes.Buffer
				fw, _ := flate.NewWriter(&c, flate.BestSpeed)
				fw.Write(v)
				fw.Close()
				rd := flate.NewReader(bytes.NewReader(c.Bytes()))
				got, e := io.ReadAll(rd)
				rd.Close()
				if e != nil || !bytes.Equal(got, v) {
					t.Fatal("compressed receipt exactness", e)
				}
				return c.Len()
			}
			t.Logf("encoding ablation op=%s n=%d compact=%d compact_deflate=%d prefix=%d prefix_deflate=%d", op, n, len(b), zip(b), len(pb), zip(pb))
			stages := map[string]int{}
			for _, o := range reply.Items {
				stages[o.Stage]++
				if o.Unchanged {
					stages["unchanged"]++
				}
			}
			alt := req
			alt.Attempt = 2
			alt.Epoch = "another-observation"
			if receipt81Identity(alt) != r.Request {
				t.Fatal("transport retry changed identity")
			}
			alt.Items = append([]nsBatchEntry(nil), req.Items...)
			alt.Items[0].Dest += "other"
			if receipt81Identity(alt) == r.Request {
				t.Fatal("different scope not bound")
			}
			t.Logf("op=%s n=%d stages=%v actual_reply=%d with_request_identity_json=%d deflate=%d compact=%d bytes_per_item=%.2f", op, n, stages, len(raw), len(existing), z.Len(), len(b), float64(len(b))/float64(n))
		}
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatalf("deep verify %v %v", e, v.Issues)
	}
}
