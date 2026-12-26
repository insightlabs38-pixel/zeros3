package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

func receiptRequest1760(ids []string) TransactionRequest {
	name := "ordinary tree data"
	return TransactionRequest{Version: 2, Do: []TransactionChange{{Put: "s3://fixture/object", Base64: []byte("ordinary object")}}, Roots: []TransactionRoot{
		{Volume: ids[0], Create: true, Size: 1 << 20, Write: []TransactionWrite{{Offset: 0, Ranges: []RootRange{{Data: []byte("volume data")}}}}},
		{Tree: ids[1], Create: true, Do: []FileTreeOp{{Op: "put", Path: "payload", Text: &name}}, Receipt: &TransactionRootReceipt{Path: "primary.json", Participants: []int{0}}},
		{Tree: ids[2], Create: true, Receipt: &TransactionRootReceipt{Path: "chain.json", Participants: []int{1, 0}}},
	}}
}
func receiptCheck1760(t *testing.T, s *Store, ids []string, expected []TransactionRooted) {
	t.Helper()
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	vr, e := s.VolumeOpenReader(ids[0], 0)
	ok(e)
	defer vr.Close()
	b := make([]byte, len("volume data"))
	_, e = vr.ReadAt(b, 0)
	ok(e)
	if string(b) != "volume data" {
		t.Fatal(b)
	}
	tr1, e := s.FileTreeOpenReader(ids[1], 0)
	ok(e)
	defer tr1.Close()
	tr2, e := s.FileTreeOpenReader(ids[2], 0)
	ok(e)
	defer tr2.Close()
	actual := []TransactionRooted{{Volume: ids[0], Generation: vr.root.Gen, Commitment: hex.EncodeToString(vr.root.commit[:])}, {Tree: ids[1], Generation: tr1.root.Gen, Commitment: hex.EncodeToString(tr1.root.commit[:])}, {Tree: ids[2], Generation: tr2.root.Gen, Commitment: hex.EncodeToString(tr2.root.commit[:])}}
	if expected != nil && !slices.Equal(expected, actual) {
		t.Fatal("root response", expected, actual)
	}
	read := func(r *FileTreeReader, path string) []byte {
		f, e := r.Open(path)
		ok(e)
		p := make([]byte, f.Info.Size)
		_, e = f.ReadAt(p, 0)
		ok(e)
		return p
	}
	if string(read(tr1, "payload")) != "ordinary tree data" {
		t.Fatal("tree payload")
	}
	for _, p := range []struct {
		r    *FileTreeReader
		path string
		idx  []int
	}{{tr1, "primary.json", []int{0}}, {tr2, "chain.json", []int{1, 0}}} {
		raw := read(p.r, p.path)
		var file transactionRootReceiptFile
		ok(json.Unmarshal(raw, &file))
		want := transactionRootReceiptFile{Version: 1}
		for _, i := range p.idx {
			want.Roots = append(want.Roots, transactionReceiptRow{RequestIndex: i, TransactionRooted: actual[i]})
		}
		wire, e := json.Marshal(want)
		ok(e)
		if !bytes.Equal(wire, raw) {
			t.Fatal("receipt not exact", string(raw), string(wire))
		}
	}
	_, body, e := s.GetObject("fixture", "object")
	ok(e)
	if string(body) != "ordinary object" {
		t.Fatal(body)
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
func TestBacklogNativeTransactionRootReceipt1760(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if cut := os.Getenv("ZS_ROOT_RECEIPT_CUT_1760"); cut != "" {
		testHook = func(p string) {
			if p == cut {
				os.Exit(73)
			}
		}
		s, e := OpenStore(os.Getenv("ZS_ROOT_RECEIPT_STORE_1760"))
		ok(e)
		_, e = s.Transact(t.Context(), receiptRequest1760(strings.Split(os.Getenv("ZS_ROOT_RECEIPT_IDS_1760"), ",")))
		ok(e)
		t.Fatal("missing cut")
	}
	t.Run("native-chain-and-validation", func(t *testing.T) {
		root := t.TempDir()
		s, e := OpenStore(root)
		ok(e)
		defer func() { s.Close() }()
		ok(s.CreateBucket("fixture"))
		ids := []string{newUUIDv7(), newUUIDv7(), newUUIDv7()}
		q := receiptRequest1760(ids)
		raw, e := json.Marshal(q)
		ok(e)
		var decoded TransactionRequest
		ok(volJSON(raw, &decoded))
		dry := decoded
		dry.DryRun = true
		dr, e := s.Transact(t.Context(), dry)
		ok(e)
		if len(dr.Roots) != 3 {
			t.Fatal(dr)
		}
		if _, e = s.VolumeRootAt(ids[0], 0); !errors.Is(e, errNoSuchVolume) {
			t.Fatal("dry published", e)
		}
		after, e := json.Marshal(decoded)
		ok(e)
		if !bytes.Equal(raw, after) {
			t.Fatal("request mutated by dry run")
		}
		res, e := s.Transact(t.Context(), decoded)
		ok(e)
		receiptCheck1760(t, s, ids, res.Roots)
		after, e = json.Marshal(decoded)
		ok(e)
		if !bytes.Equal(raw, after) {
			t.Fatal("request mutated by commit")
		}
		ok(s.Close())
		s, e = OpenStore(root)
		ok(e)
		receiptCheck1760(t, s, ids, res.Roots)
		for _, mode := range []string{"self", "forward", "duplicate", "badpath", "volume", "empty"} {
			fresh := []string{newUUIDv7(), newUUIDv7(), newUUIDv7()}
			b := receiptRequest1760(fresh)
			switch mode {
			case "self":
				b.Roots[1].Receipt.Participants = []int{1}
			case "forward":
				b.Roots[1].Receipt.Participants = []int{2}
			case "duplicate":
				b.Roots[2].Receipt.Participants = []int{0, 0}
			case "badpath":
				b.Roots[1].Receipt.Path = "../outside"
			case "volume":
				b.Roots[0].Receipt = &TransactionRootReceipt{Path: "x", Participants: []int{0}}
			case "empty":
				b.Roots[1].Receipt.Participants = nil
			}
			if _, e = s.Transact(t.Context(), b); e == nil {
				t.Fatal("invalid accepted", mode)
			}
			if _, e = s.VolumeRootAt(fresh[0], 0); !errors.Is(e, errNoSuchVolume) {
				t.Fatal("invalid published", mode, e)
			}
		}
		fresh := []string{newUUIDv7(), newUUIDv7(), newUUIDv7()}
		bq := receiptRequest1760(fresh)
		bq.Roots[2].Do = []FileTreeOp{{Op: "invalid-op", Path: "x"}}
		if _, e = s.Transact(t.Context(), bq); e == nil {
			t.Fatal("invalid action accepted")
		}
		if _, e = s.VolumeRootAt(fresh[0], 0); !errors.Is(e, errNoSuchVolume) {
			t.Fatal("failed action published", e)
		}
		if _, e = s.FileTreeRootAt(fresh[1], 0); !errors.Is(e, errNoSuchFileTree) {
			t.Fatal(e)
		}
		// Existing private finalizer remains used by native mixed capture revert.
		series := newUUIDv7()
		a, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, New: true, Name: "receipt", Operation: newUUIDv7(), Members: []CaptureMember{{Name: "volume", Kind: "volume", ID: ids[0]}, {Name: "tree", Kind: "tree", ID: ids[1]}}}, func() {})
		ok(e)
		w, e := s.VolumeOpenWriter(ids[0], 0)
		ok(e)
		_, e = w.WriteAt([]byte("other"), 0)
		ok(e)
		_, e = w.Commit()
		ok(e)
		ok(w.Close())
		c, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7()}, func() {})
		ok(e)
		rev, e := s.CaptureRevert(t.Context(), CaptureRequest{Version: captureVersion, Series: series, Operation: newUUIDv7(), Revert: &CaptureRevert{Generation: a.Generation, Commitment: a.Commitment, Expect: c.Generation}}, 10)
		ok(e)
		got, e := s.CaptureAt(series, rev.Capture.Generation, true)
		ok(e)
		if len(got.Missing) != 0 {
			t.Fatal(got)
		}
	})
	for _, cut := range []string{hookRootTxnStaged, hookRootTxnDecided} {
		t.Run(cut, func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			ok(e)
			ok(s.CreateBucket("fixture"))
			ok(s.Close())
			ids := []string{newUUIDv7(), newUUIDv7(), newUUIDv7()}
			cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeTransactionRootReceipt1760$")
			cmd.Env = append(os.Environ(), "ZS_ROOT_RECEIPT_CUT_1760="+cut, "ZS_ROOT_RECEIPT_STORE_1760="+root, "ZS_ROOT_RECEIPT_IDS_1760="+strings.Join(ids, ","))
			out, e := cmd.CombinedOutput()
			var ex *exec.ExitError
			if !errors.As(e, &ex) || ex.ExitCode() != 73 {
				t.Fatal(string(out), e)
			}
			s, e = OpenStore(root)
			ok(e)
			defer s.Close()
			if cut == hookRootTxnStaged {
				if _, e = s.VolumeRootAt(ids[0], 0); !errors.Is(e, errNoSuchVolume) {
					t.Fatal("staged root visible", e)
				}
				if _, _, e = s.GetObject("fixture", "object"); !errors.Is(e, errNoSuchKey) {
					t.Fatal("staged object visible", e)
				}
				res, e := s.Transact(t.Context(), receiptRequest1760(ids))
				ok(e)
				receiptCheck1760(t, s, ids, res.Roots)
			} else {
				receiptCheck1760(t, s, ids, nil)
			}
			t.Log("root receipt exact after process cut", cut)
		})
	}
}
