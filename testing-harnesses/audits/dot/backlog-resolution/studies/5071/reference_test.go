package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type entry5071 struct {
	kind byte
	n    int
}

func names5071(t *testing.T, s *Store, r *RecordsRoot) map[[32]byte]entry5071 {
	t.Helper()
	got := map[[32]byte]entry5071{}
	e := s.recNames(r.tree, map[[32]byte]bool{}, true, true, func(k byte, d [32]byte, b []byte) {
		if sha256.Sum256(b) != d {
			t.Fatal("source descriptor")
		}
		got[d] = entry5071{k, len(b)}
	})
	if e != nil {
		t.Fatal(e)
	}
	return got
}
func TestRecordBaseDescriptors5071(t *testing.T) {
	source, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer source.Close()
	receiver, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer receiver.Close()
	fullReceiver, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer fullReceiver.Close()
	selectedReceiver, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer selectedReceiver.Close()

	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	head, e := source.RecordsCreate("record transfer reference")
	must(e)
	var actualBodies [][]byte
	var actualNames []string
	base := filepath.Join(os.Getenv("ZS_GO_ROOT"), "src")
	var inventory []struct {
		Name   string
		Bytes  int
		SHA256 string
	}
	root := os.Getenv("ZS_TRANSFER5061")
	if root == "" {
		root = filepath.Join(filepath.Dir(filepath.Dir(os.Getenv("ZS_SQLITE5003"))), "studies", "5061", "out")
	}
	raw, e := os.ReadFile(filepath.Join(root, "source.json"))
	must(e)
	must(json.Unmarshal(raw, &inventory))
	if len(inventory) != 256 {
		t.Fatal(len(inventory))
	}
	sourceHash := sha256.New()
	for _, row := range inventory {
		b, e := os.ReadFile(filepath.Join(base, row.Name))
		must(e)
		h := sha256.Sum256(b)
		if len(b) != row.Bytes || hex.EncodeToString(h[:]) != row.SHA256 {
			t.Fatal("source pin", row.Name)
		}
		actualBodies = append(actualBodies, b)
		actualNames = append(actualNames, row.Name)
		sourceHash.Write(binary.LittleEndian.AppendUint64(nil, uint64(len(row.Name))))
		sourceHash.Write([]byte(row.Name))
		sourceHash.Write(binary.LittleEndian.AppendUint64(nil, uint64(len(b))))
		sourceHash.Write(b)
	}
	var previous uint64
	var old [32]byte
	for phase, label := range []string{"base", "settled", "epoch9"} {
		f, e := os.Open(filepath.Join(os.Getenv("ZS_SQLITE5003"), label+".jsonl.gz"))
		must(e)
		gz, e := gzip.NewReader(f)
		must(e)
		sc := bufio.NewScanner(gz)
		batch := RecordBatch{Expect: head.Gen, Note: label}
		for sc.Scan() {
			var row struct {
				Key   string
				Value *string
			}
			must(json.Unmarshal(sc.Bytes(), &row))
			op := RecordOp{Key: row.Key, Op: "delete"}
			if row.Value != nil {
				op.Op = "put"
				op.Value = []byte(*row.Value)
			}
			batch.Ops = append(batch.Ops, op)
		}
		must(sc.Err())
		must(gz.Close())
		must(f.Close())
		if phase == 0 {
			for i := 0; i < 128; i++ {
				batch.Ops = append(batch.Ops, RecordOp{Key: "source/" + actualNames[i], Op: "put", Value: actualBodies[i]})
			}
		}
		if phase == 1 {
			for i := 128; i < 256; i++ {
				batch.Ops = append(batch.Ops, RecordOp{Key: "source/" + actualNames[i], Op: "put", Value: actualBodies[i]})
			}
		}
		if phase == 2 {
			for i := 0; i < 64; i++ {
				batch.Ops = append(batch.Ops, RecordOp{Key: "source/" + actualNames[i], Op: "put", Value: actualBodies[i+128]})
			}
		}
		r, e := source.RecordsCommit(head.ID, &batch)
		must(e)
		head = r.Root
		var full bytes.Buffer
		fullStats, e := source.RecordsExport(&full, head.ID, 0, head.Gen)
		must(e)
		if int64(full.Len()) != fullStats.Bytes {
			t.Fatal("wire")
		}
		var seen map[[32]byte]entry5071
		if previous != 0 {
			h, e := receiver.RecordsRootAt(head.ID, 0)
			must(e)
			if h.Gen != previous || h.commit != old {
				t.Fatal("receiver base")
			}
			seen = names5071(t, receiver, h)
		}
		desc := names5071(t, source, head)
		var missing, known int64
		var missingNodes, missingChunks int
		for sum, x := range desc {
			if old, ok := seen[sum]; ok {
				if old != x {
					t.Fatal("descriptor mismatch")
				}
				known += int64(x.n)
			} else {
				missing += int64(x.n)
				if x.kind == recExNode {
					missingNodes++
				} else {
					missingChunks++
				}
			}
		}
		var transfer bytes.Buffer
		runtime.GC()
		var ma, mb runtime.MemStats
		runtime.ReadMemStats(&ma)
		ts := time.Now()
		incremental, e := source.RecordsExport(&transfer, head.ID, previous, head.Gen)
		must(e)
		wall := time.Since(ts)
		runtime.ReadMemStats(&mb)
		t.Logf("phase=%d mode=stock wire=%d node_bytes=%d chunk_bytes=%d alloc=%d wall_ms=%.3f", phase, incremental.Bytes, incremental.NodeBytes, incremental.ChunkBytes, mb.TotalAlloc-ma.TotalAlloc, float64(wall.Microseconds())/1000)
		for mode, rr := range []*Store{fullReceiver, selectedReceiver} {
			var bb bytes.Buffer
			var obs obs5071
			runtime.GC()
			runtime.ReadMemStats(&ma)
			ts = time.Now()
			z, e := source.recordsExportBase5071(&bb, head.ID, previous, head.Gen, mode+1, &obs)
			wall = time.Since(ts)
			runtime.ReadMemStats(&mb)
			must(e)
			if z.Bytes > incremental.Bytes || z.NodeBytes != incremental.NodeBytes {
				t.Fatal("wire/node parity", z, incremental)
			}
			if phase == 0 && !bytes.Equal(bb.Bytes(), transfer.Bytes()) {
				t.Fatal("base0 wire")
			}
			ri, e := rr.RecordsImport(bytes.NewReader(bb.Bytes()), false)
			must(e)
			if ri.Head.commit != head.commit {
				t.Fatal("candidate exact root")
			}
			vv, e := rr.Verify(true)
			must(e)
			if !vv.OK() {
				t.Fatal(vv)
			}
			t.Logf("phase=%d mode=%d wire=%d node_bytes=%d chunk_bytes=%d alloc=%d wall_ms=%.3f base_nodes=%d base_leaves=%d base_raw=%d descriptors=%d matched=%d candidates=%d exact=true", phase, mode+1, z.Bytes, z.NodeBytes, z.ChunkBytes, mb.TotalAlloc-ma.TotalAlloc, float64(wall.Microseconds())/1000, obs.nodes, obs.leaves, obs.raw, obs.descriptors, obs.matched, obs.candidates)
		}

		fresh, e := OpenStore(t.TempDir())
		must(e)
		fr, e := fresh.RecordsImport(bytes.NewReader(full.Bytes()), false)
		must(e)
		ir, e := receiver.RecordsImport(bytes.NewReader(transfer.Bytes()), false)
		must(e)
		if fr.Head.commit != head.commit || ir.Head.commit != head.commit || fr.Head.Gen != head.Gen || ir.Head.Gen != head.Gen {
			t.Fatal("exact imports")
		}
		for _, s := range []*Store{fresh, receiver} {
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v)
			}
		}
		must(fresh.Close())
		// This is a comparison against exact prior owner-authorized root content,
		// not a general CAS presence probe, owner-prefix protocol or wire claim.
		t.Logf("phase=%d label=%s generation=%d records=%d full_wire=%d inc_wire=%d full_node_bytes=%d inc_node_bytes=%d full_chunk_bytes=%d inc_chunk_bytes=%d exact_same_root_base_known=%d exact_head_missing_node_chunk_bytes=%d missing_nodes=%d missing_chunks=%d source_corpus_sha=%x exact=true", phase, label, head.Gen, head.Records, fullStats.Bytes, incremental.Bytes, fullStats.NodeBytes, incremental.NodeBytes, fullStats.ChunkBytes, incremental.ChunkBytes, known, missing, missingNodes, missingChunks, sourceHash.Sum(nil))
		previous, old = head.Gen, head.commit
	}
}
