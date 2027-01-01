package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

func TestRecordsSketchActualNativeReceipts5187(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var receipt [2][]byte
	var inv [2]*RecordsKnownInventory
	for i, n := range []string{"go1270.inventory", "go1275.inventory"} {
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZS_ROOT5187"), "studies/5180/out", n))
		must(e)
		receipt[i] = b
		inv[i], e = readRecordsKnownInventory(bytes.NewReader(b))
		must(e)
	}
	seed := sha256.Sum256([]byte("ZeroS3 reference session\x00\x00\x00\x00"))
	for j, b := range inv {
		a := inv[1-j]
		var short, long bytes.Buffer
		must(WriteRecordsInventorySketch(&short, b, seed, 512))
		must(WriteRecordsInventorySketch(&long, b, seed, 1024))
		payload := func(b []byte) []byte {
			n := bytes.IndexByte(b[len(recordsSketchMagic):], '\n') + len(recordsSketchMagic) + 1
			if n <= len(recordsSketchMagic) {
				t.Fatal("header")
			}
			return b[n : len(b)-32]
		}
		if !bytes.HasPrefix(payload(long.Bytes()), payload(short.Bytes())) {
			t.Fatal("not an actual rateless prefix")
		}
		got, e := ReconcileRecordsInventorySketch(a, bytes.NewReader(long.Bytes()), 1024, 10000)
		must(e)
		var exact bytes.Buffer
		must(writeRecordsKnownInventory(&exact, got))
		if !bytes.Equal(exact.Bytes(), receipt[j]) {
			t.Fatal("actual native receipt reconstruction")
		}
		if long.Len() >= len(receipt[j]) {
			t.Fatal("no reduction")
		}
		if _, e = ReconcileRecordsInventorySketch(a, bytes.NewReader(short.Bytes()), 512, 10000); e == nil {
			t.Fatal("incomplete sketch accepted")
		}
		if _, e = ReconcileRecordsInventorySketch(a, bytes.NewReader(long.Bytes()), 1023, 10000); e == nil {
			t.Fatal("cell budget")
		}
		if _, e = ReconcileRecordsInventorySketch(a, bytes.NewReader(long.Bytes()), 1024, b.Count-1); e == nil {
			t.Fatal("receiver budget")
		}
		bad := bytes.Clone(long.Bytes())
		bad[len(bad)-1] ^= 1
		if _, e = ReconcileRecordsInventorySketch(a, bytes.NewReader(bad), 1024, 10000); e == nil {
			t.Fatal("stream seal")
		}
		if _, e = ReconcileRecordsInventorySketch(a, bytes.NewReader(append(bytes.Clone(long.Bytes()), 0)), 1024, 10000); e == nil {
			t.Fatal("trailing bytes")
		}
		t.Logf("actual native receipt=%d complete sketch=%d exact=true cells=1024 diff=634", len(receipt[j]), long.Len())
	}
}
func TestRecordsSketchCLIHelper5187(t *testing.T) {
	if os.Getenv("ZS_SKETCH_CLI5187") != "1" {
		return
	}
	i := slices.Index(os.Args, "--")
	if i < 0 || i+1 >= len(os.Args) {
		os.Exit(3)
	}
	runRecords(os.Args[i+1:])
	os.Exit(0)
}
func TestRecordsSketchCLI5187(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var inv []struct {
		Name   string
		Bytes  int
		SHA256 string
	}
	b, e := os.ReadFile(filepath.Join(os.Getenv("ZS_ROOT5187"), "studies/5061/out/source.json"))
	must(e)
	must(json.Unmarshal(b, &inv))
	if len(inv) < 64 {
		t.Fatal("fixture")
	}
	dir := t.TempDir()
	srcPath, dstPath := filepath.Join(dir, "source"), filepath.Join(dir, "receiver")
	source, e := OpenStore(srcPath)
	must(e)
	dst, e := OpenStore(dstPath)
	must(e)
	sr, e := source.RecordsCreate("real sketch source")
	must(e)
	dr, e := dst.RecordsCreate("real sketch receiver")
	must(e)
	var ops, have []RecordOp
	expected := map[string][]byte{}
	for i, v := range inv[:64] {
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZS_GO_ROOT"), "src", v.Name))
		must(e)
		sum := sha256.Sum256(b)
		if len(b) != v.Bytes || hex.EncodeToString(sum[:]) != v.SHA256 {
			t.Fatal("source fixture")
		}
		expected[v.Name] = b
		ops = append(ops, RecordOp{Op: "put", Key: v.Name, Value: b})
		if i < 60 {
			have = append(have, RecordOp{Op: "put", Key: "other/" + v.Name, Value: b})
		}
	}
	a, e := source.RecordsCommit(sr.ID, &RecordBatch{Expect: sr.Gen, Ops: ops})
	must(e)
	sr = a.Root
	d, e := dst.RecordsCommit(dr.ID, &RecordBatch{Expect: dr.Gen, Ops: have})
	must(e)
	dr = d.Root
	must(source.Close())
	must(dst.Close())
	cli := func(ok bool, args ...string) {
		c := exec.Command(os.Args[0], append([]string{"-test.run", "^TestRecordsSketchCLIHelper5187$", "--"}, args...)...)
		c.Env = append(os.Environ(), "ZS_SKETCH_CLI5187=1")
		b, e := c.CombinedOutput()
		if (e == nil) != ok {
			t.Fatal(args, e, string(b))
		}
	}
	sketch := filepath.Join(dir, "receiver.sketch")
	full := filepath.Join(dir, "receiver.full")
	got := filepath.Join(dir, "receiver.reconstructed")
	seed := fmt.Sprintf("%064d", 1)
	cli(true, "inventory", dr.ID, "-store", dstPath, "-out", full)
	cli(true, "inventory-sketch", dr.ID, "-store", dstPath, "-out", sketch, "-cells", "128", "-seed", seed)
	cli(true, "inventory-reconcile", sr.ID, "-store", srcPath, "-sketch", sketch, "-out", got)
	aBytes, e := os.ReadFile(full)
	must(e)
	b, e = os.ReadFile(got)
	must(e)
	if !bytes.Equal(aBytes, b) {
		t.Fatal("CLI reconstructed receipt bytes")
	}
	insufficient := filepath.Join(dir, "insufficient")
	none := filepath.Join(dir, "no-output")
	cli(true, "inventory-sketch", dr.ID, "-store", dstPath, "-out", insufficient, "-cells", "1", "-seed", seed)
	cli(false, "inventory-reconcile", sr.ID, "-store", srcPath, "-sketch", insufficient, "-out", none)
	if _, e = os.Stat(none); !os.IsNotExist(e) {
		t.Fatal("failed sketch published output")
	}
	cli(false, "inventory-sketch", dr.ID, "-endpoint", "http://127.0.0.1:1", "-out", none, "-cells", "1")
	wire := filepath.Join(dir, "records.export")
	cli(true, "export", sr.ID, "-store", srcPath, "-out", wire, "-known-inventory", got)
	cli(true, "import", wire, "-store", dstPath)
	dst, e = OpenStore(dstPath)
	must(e)
	defer dst.Close()
	rr, e := dst.RecordsOpen(sr.ID, sr.Gen)
	must(e)
	defer rr.Close()
	if rr.root.commit != sr.commit {
		t.Fatal("native imported root")
	}
	for k, v := range expected {
		b, ok, e := rr.Get(k)
		must(e)
		if !ok || !bytes.Equal(b, v) {
			t.Fatal("native import values", k)
		}
	}
	t.Log("actual offline sketch CLI -> exact receipt -> native verified export/import, insufficient and online refusal")
}

func TestRecordsSketchScopedSession5192(t *testing.T) {
	root := os.Getenv("ZS_ROOT5187")
	var raw [2][]byte
	var inv [2]*RecordsKnownInventory
	for i, n := range []string{"go1270.inventory", "go1275.inventory"} {
		b, e := os.ReadFile(filepath.Join(root, "studies/5180/out", n))
		if e != nil {
			t.Fatal(e)
		}
		raw[i] = b
		inv[i], e = readRecordsKnownInventory(bytes.NewReader(b))
		if e != nil {
			t.Fatal(e)
		}
	}
	f, e := os.Open(filepath.Join(root, "studies/5192/out/stock-envelope-sha.txt"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	c := bufio.NewScanner(f)
	seen := map[[2]int]bool{}
	for c.Scan() {
		var j, i, n int
		var want string
		if _, e := fmt.Sscanf(c.Text(), "%d %d %s %d", &j, &i, &want, &n); e != nil || j < 0 || j >= 2 || i < 0 || i >= 5 || seen[[2]int{j, i}] {
			t.Fatal("reference receipt", c.Text(), e)
		}
		seen[[2]int{j, i}] = true
		t.Run(fmt.Sprintf("direction%d-seed%d", j, i), func(t *testing.T) {
			t.Parallel()
			key := sha256.Sum256(binary.BigEndian.AppendUint32([]byte("ZeroS3 reference session"), uint32(i)))
			var w bytes.Buffer
			if e := WriteRecordsInventorySketch(&w, inv[j], key, 1024); e != nil {
				t.Fatal(e)
			}
			if w.Len() != n || fmt.Sprintf("%x", sha256.Sum256(w.Bytes())) != want {
				t.Fatal("exact original finite envelope")
			}
			v, e := ReconcileRecordsInventorySketch(inv[1-j], bytes.NewReader(w.Bytes()), 1024, 10000)
			if e != nil {
				t.Fatal(e)
			}
			var b bytes.Buffer
			if e := writeRecordsKnownInventory(&b, v); e != nil || !bytes.Equal(b.Bytes(), raw[j]) {
				t.Fatal("concurrent exact receipt", e)
			}
		})
	}
	if e := c.Err(); e != nil || len(seen) != 10 {
		t.Fatal("complete stock envelope proof", e, len(seen))
	}
}
