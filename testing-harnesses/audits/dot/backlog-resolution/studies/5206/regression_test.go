package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type shortAppend5206 struct{}

func (shortAppend5206) Write(b []byte) (int, error) {
	if len(b) == 0 {
		return 0, nil
	}
	return len(b) - 1, nil
}
func TestInventoryAppendCLIHelper5206(t *testing.T) {
	if os.Getenv("ZS_APPEND_CLI5206") != "1" {
		return
	}
	i := slices.Index(os.Args, "--")
	if i < 0 || i+1 >= len(os.Args) {
		os.Exit(3)
	}
	runRecords(os.Args[i+1:])
	os.Exit(0)
}
func TestInventoryAppendNative5206(t *testing.T) {
	root := os.Getenv("ZS_ROOT5206")
	var inv [2]*RecordsKnownInventory
	var raw [2][]byte
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for i, n := range []string{"go1270.inventory", "go1275.inventory"} {
		b, e := os.ReadFile(filepath.Join(root, "studies/5180/out", n))
		must(e)
		raw[i] = b
		inv[i], e = readRecordsKnownInventory(bytes.NewReader(b))
		must(e)
	}
	refuse := func(base, suffix []byte, cap, receiver int) {
		var out bytes.Buffer
		if e := AppendRecordsInventorySketchSuffix(&out, bytes.NewReader(base), bytes.NewReader(suffix), cap, receiver); e == nil || out.Len() != 0 {
			t.Fatal("invalid appendix materialized", e, out.Len())
		}
	}
	for j, b := range inv {
		for seed := 0; seed < 5; seed++ {
			key := sha256.Sum256(binary.BigEndian.AppendUint32([]byte("ZeroS3 reference session"), uint32(seed)))
			var full [3]bytes.Buffer
			for i, n := range []int{256, 512, 1024} {
				must(WriteRecordsInventorySketch(&full[i], b, key, n))
			}
			var x, y bytes.Buffer
			must(WriteRecordsInventorySketchSuffix(&x, bytes.NewReader(full[0].Bytes()), bytes.NewReader(full[1].Bytes()), 1024, 10000))
			must(WriteRecordsInventorySketchSuffix(&y, bytes.NewReader(full[1].Bytes()), bytes.NewReader(full[2].Bytes()), 1024, 10000))
			var first, last bytes.Buffer
			must(AppendRecordsInventorySketchSuffix(&first, bytes.NewReader(full[0].Bytes()), bytes.NewReader(x.Bytes()), 1024, 10000))
			if !bytes.Equal(first.Bytes(), full[1].Bytes()) {
				t.Fatal("exact first prefix")
			}
			must(AppendRecordsInventorySketchSuffix(&last, bytes.NewReader(first.Bytes()), bytes.NewReader(y.Bytes()), 1024, 10000))
			if !bytes.Equal(last.Bytes(), full[2].Bytes()) {
				t.Fatal("exact full appendix")
			}
			v, e := ReconcileRecordsInventorySketch(inv[1-j], bytes.NewReader(last.Bytes()), 1024, 10000)
			must(e)
			var rr bytes.Buffer
			must(writeRecordsKnownInventory(&rr, v))
			if !bytes.Equal(rr.Bytes(), raw[j]) {
				t.Fatal("complete native receipt")
			}
			if _, e = ReconcileRecordsInventorySketch(inv[1-j], bytes.NewReader(first.Bytes()), 512, 10000); e == nil {
				t.Fatal("short unexpectedly sufficient")
			}
			refuse(full[0].Bytes(), y.Bytes(), 1024, 10000)
			refuse(first.Bytes(), y.Bytes(), 1023, 10000)
			refuse(first.Bytes(), y.Bytes(), 1024, b.Count-1)
			bad := bytes.Clone(y.Bytes())
			bad[len(bad)-1] ^= 1
			refuse(first.Bytes(), bad, 1024, 10000)
			bad = bytes.Clone(first.Bytes())
			bad[len(bad)-1] ^= 1
			refuse(bad, y.Bytes(), 1024, 10000)
			end := len(recordsSketchAppendMagic) + bytes.IndexByte(y.Bytes()[len(recordsSketchAppendMagic):], '\n')
			var h recordsSketchAppendHeader
			must(json.Unmarshal(y.Bytes()[len(recordsSketchAppendMagic):end], &h))
			h.Target = strings.Repeat("0", 64)
			var wrong bytes.Buffer
			must(sketchHeader(&wrong, recordsSketchAppendMagic, h))
			wrong.Write(y.Bytes()[end+1 : y.Len()-32])
			sum := sha256.Sum256(wrong.Bytes())
			wrong.Write(sum[:])
			refuse(first.Bytes(), wrong.Bytes(), 1024, 10000)
			var out bytes.Buffer
			key[0] ^= 1
			var other bytes.Buffer
			must(WriteRecordsInventorySketch(&other, b, key, 1024))
			if e = WriteRecordsInventorySketchSuffix(&out, bytes.NewReader(first.Bytes()), bytes.NewReader(other.Bytes()), 1024, 10000); e == nil || out.Len() != 0 {
				t.Fatal("different identity", e)
			}
			if e = WriteRecordsInventorySketchSuffix(shortAppend5206{}, bytes.NewReader(first.Bytes()), bytes.NewReader(full[2].Bytes()), 1024, 10000); e != io.ErrShortWrite && !strings.Contains(fmt.Sprint(e), "short write") {
				t.Fatal("short suffix writer", e)
			}
			if e = AppendRecordsInventorySketchSuffix(shortAppend5206{}, bytes.NewReader(first.Bytes()), bytes.NewReader(y.Bytes()), 1024, 10000); e != io.ErrShortWrite && !strings.Contains(fmt.Sprint(e), "short write") {
				t.Fatal("short target writer", e)
			}
			t.Logf("actual direction=%d seed=%d retransmit=%d suffix_total=%d exact_bytes=true", j, seed, full[0].Len()+full[1].Len()+full[2].Len(), full[0].Len()+x.Len()+y.Len())
			if j == 0 && seed == 0 {
				dir := t.TempDir()
				base, target, suffix, restored := filepath.Join(dir, "base"), filepath.Join(dir, "target"), filepath.Join(dir, "suffix"), filepath.Join(dir, "restored")
				must(os.WriteFile(base, first.Bytes(), 0600))
				must(os.WriteFile(target, full[2].Bytes(), 0600))
				cli := func(ok bool, args ...string) {
					cmd := exec.Command(os.Args[0], append([]string{"-test.run", "^TestInventoryAppendCLIHelper5206$", "--"}, args...)...)
					cmd.Env = append(os.Environ(), "ZS_APPEND_CLI5206=1")
					b, e := cmd.CombinedOutput()
					if (e == nil) != ok {
						t.Fatal(args, e, string(b))
					}
				}
				cli(true, "inventory-suffix", "-base", base, "-target", target, "-out", suffix, "-max-cells", "1024")
				cli(true, "inventory-append", "-base", base, "-suffix", suffix, "-out", restored, "-max-cells", "1024")
				g, e := os.ReadFile(restored)
				must(e)
				if !bytes.Equal(g, full[2].Bytes()) {
					t.Fatal("actual CLI target")
				}
				cli(false, "inventory-append", "-base", base, "-suffix", suffix, "-out", restored)
				g, e = os.ReadFile(restored)
				must(e)
				if !bytes.Equal(g, full[2].Bytes()) {
					t.Fatal("existing file changed")
				}
				badFile := filepath.Join(dir, "bad-suffix")
				must(os.WriteFile(badFile, wrong.Bytes(), 0600))
				miss := filepath.Join(dir, "must-not-exist")
				cli(false, "inventory-append", "-base", base, "-suffix", badFile, "-out", miss)
				if _, e = os.Stat(miss); !os.IsNotExist(e) {
					t.Fatal("failed CLI output", e)
				}
			}
		}
	}
}
