package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func hashStore2705(dir string) (map[string][32]byte, error) {
	m := map[string][32]byte{}
	e := filepath.WalkDir(dir, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(dir, p)
		if e != nil {
			return e
		}
		m[rel] = sha256.Sum256(b)
		return nil
	})
	return m, e
}
func TestBacklogOrdinaryRecoveryProjection2705(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	old, newBody := src[:32768], src[65536:98304]
	if dir := os.Getenv("ZS_REDO_CLI_2705"); dir != "" {
		os.Args = []string{"zeros3", "journal", "redo-plan", "-store", dir}
		main()
		return
	}
	if dir := os.Getenv("ZS_ORDINARY_PROJECTION_2705"); dir != "" {
		s, e := OpenStore(dir)
		must(e)
		for i := 0; i < 8; i++ {
			_, e = s.PutObject("fixture", fmt.Sprintf("warm/%02d", i), src[(i+4)*32768:(i+5)*32768], "", nil)
			must(e)
		}
		testHook = func(point string) {
			if point == hookTxnUnitDurable {
				os.Exit(73)
			}
		}
		if os.Getenv("ZS_ORDINARY_MODE_2705") == "delete" {
			must(s.DeleteObject("fixture", "key"))
		} else {
			_, e = s.PutObject("fixture", "key", newBody, "", nil)
			must(e)
		}
		t.Fatal("actual durable unit process cut not reached")
	}
	for _, mode := range []string{"put", "delete"} {
		t.Run(mode, func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			dir := t.TempDir()
			s, e := OpenStore(dir)
			must(e)
			must(s.CreateBucket("fixture"))
			must(s.KeepVersions("fixture"))
			_, e = s.PutObject("fixture", "key", old, "", nil)
			must(e)
			if _, e := inspectOrdinaryRedo(dir); e == nil {
				t.Fatal("active writer unexpectedly admitted")
			}
			must(s.Close())
			clean, e := inspectOrdinaryRedo(dir)
			must(e)
			if clean.Units != 0 || clean.Frames != 0 {
				t.Fatal("unexpected clean pending plan", clean)
			}
			exe, e := os.Executable()
			must(e)
			cmd := exec.Command(exe, "-test.run", "^TestBacklogOrdinaryRecoveryProjection2705$")
			cmd.Env = append(os.Environ(), "ZS_ORDINARY_PROJECTION_2705="+dir, "ZS_ORDINARY_MODE_2705="+mode)
			msg, e := cmd.CombinedOutput()
			var ex *exec.ExitError
			if !errors.As(e, &ex) || ex.ExitCode() != 73 {
				t.Fatal("actual process cut", e, string(msg))
			}
			before, e := hashStore2705(dir)
			must(e)
			plan, e := inspectOrdinaryRedo(dir)
			must(e)
			if plan.Meaning != "hypothetical owner replay, acknowledgement not asserted" || plan.Units != 1 || plan.BaseOffset >= plan.EndOffset || plan.EndSeq <= plan.BaseSeq {
				t.Fatal("actual plan receipt", plan)
			}
			if mode == "put" && len(plan.Roots) != 1 || mode == "delete" && len(plan.Roots) != 2 {
				t.Fatal("actual plan roots", plan)
			}

			ro, e := OpenStoreSharedPrefix(dir)
			must(e)
			_, current, e := ro.GetObject("fixture", "key")
			must(e)
			if !bytes.Equal(current, old) {
				t.Fatal("ordinary prefix changed")
			}
			format, e := readStoreFormat(dir)
			must(e)
			units, e := txnUnitsOf(dir, format, false, &segScanMemo{})
			must(e)
			if len(units) < 2 {
				t.Fatal("actual units", len(units))
			}
			jl := ro.journal.log
			size := ro.journal.writeOffset
			sealed := jl.sealedEnd()
			// Private stopped fixture; bounded full logical read only for reference.
			if size <= 0 || size > 4<<20 {
				t.Fatal("bounded fixture", size)
			}
			base := make([]byte, size)
			_, e = jl.ReadAt(base, 0)
			must(e)
			start := -1
			for i, u := range units {
				if u.end() <= sealed {
					continue
				}
				if u.off < sealed {
					t.Fatal("unit crosses sealed")
				}
				if u.end() <= size && bytes.Equal(base[u.off:u.end()], u.frames) {
					continue
				}
				start = i
				break
			}
			if start < 0 {
				t.Fatal("actual missing durable unit not found")
			}
			u := units[start]
			if u.off != size || u.off < int64(len(u.tail)) || !bytes.Equal(base[u.off-int64(len(u.tail)):u.off], u.tail) {
				t.Fatal("exact append prefix binding")
			}
			projected := bytes.Clone(base)
			for i := start; i < len(units); i++ {
				v := units[i]
				if v.off != int64(len(projected)) || i > start && v.first != units[i-1].first+uint64(units[i-1].n) {
					t.Fatal("unit chain gap")
				}
				projected = append(projected, v.frames...)
			}
			var parts transactionParts
			var roots int
			deleted := false
			var projectedBody []byte
			end, seq, n, ae, e := replayJournalRange(bytes.NewReader(projected), size, int64(len(projected)), ro.journal.nextSeq-1, false, parts.each(func(rec journalRecord) error {
				b, k, ok, e := journalRootKey(rec)
				if e != nil {
					return e
				}
				if !ok {
					return nil
				}
				if b != "fixture" || k != "key" {
					return fmt.Errorf("unexpected projected root %s/%s", b, k)
				}
				roots++
				t.Logf("exact projected frame type=%d seq=%d", rec.recType, rec.seq)
				switch rec.recType {
				case recordTypeDeleteObjectRoot, recordTypeDeleteObjectRootV2:
					deleted = true
					return nil
				case recordTypePutObjectRoot, recordTypePutObjectRootV2:
					var id string
					var sha [32]byte
					if rec.recType == recordTypePutObjectRootV2 && journalIsBinPut(rec.payload) {
						var p journalPutPayloadV2
						var err error
						sha, err = decodeJournalBinPut(rec.payload, &p)
						if err != nil {
							return err
						}
						id = p.ManifestUUID
					} else {
						var p journalPutPayload
						if err := json.Unmarshal(rec.payload, &p); err != nil {
							return err
						}
						id = p.ManifestUUID
						var err error
						sha, err = decodeHexSHA256(p.ManifestSHA256)
						if err != nil {
							return err
						}
					}
					man, err := ro.readVerifiedManifest(id, sha)
					if err != nil {
						return err
					}
					for _, ref := range man.Chunks {
						sum, err := decodeHexSHA256(ref.SHA256)
						if err != nil {
							return err
						}
						data, err := ro.casRead(sum)
						if err != nil {
							return err
						}
						if int64(len(data)) != ref.Length {
							return fmt.Errorf("projected piece length")
						}
						projectedBody = append(projectedBody, data...)
					}
					digest := sha256.Sum256(projectedBody)
					if hex.EncodeToString(digest[:]) != man.ObjectSHA256 {
						return fmt.Errorf("projected body digest")
					}
					return nil
				default:
					return fmt.Errorf("unsupported projected root type %d", rec.recType)
				}
			}))
			must(e)
			must(ae)
			wantFrames := 0
			for _, u := range units[start:] {
				wantFrames += int(u.n)
			}
			if end != int64(len(projected)) || roots < 1 || n != wantFrames || seq != units[len(units)-1].first+uint64(units[len(units)-1].n)-1 {
				t.Fatal("exact complete projected suffix", end, seq, n, roots)
			}
			if mode == "delete" && !deleted || mode == "put" && !bytes.Equal(projectedBody, newBody) {
				t.Fatal("actual hypothetical recovery projection", mode)
			}
			suffix := sha256.Sum256(projected[size:])
			if plan.BaseOffset != size || plan.EndOffset != int64(len(projected)) || plan.EndSeq != seq || plan.Frames != wantFrames || plan.SuffixSHA256 != hex.EncodeToString(suffix[:]) {
				t.Fatal("actual receipt vs exact reference", plan)
			}
			pending := ro.txnPending
			must(ro.Close())
			cli := exec.Command(exe, "-test.run", "^TestBacklogOrdinaryRecoveryProjection2705$")
			cli.Env = append(os.Environ(), "ZS_REDO_CLI_2705="+dir)
			raw, e := cli.CombinedOutput()
			if e != nil {
				t.Fatal("actual CLI", e, string(raw))
			}
			var cliPlan OrdinaryRedoPlan
			// test executable emits PASS after main; decode first JSON value.
			dec := json.NewDecoder(bytes.NewReader(raw))
			must(dec.Decode(&cliPlan))
			if cliPlan.SuffixSHA256 != plan.SuffixSHA256 || cliPlan.Frames != plan.Frames {
				t.Fatal("actual CLI receipt")
			}
			after, e := hashStore2705(dir)
			must(e)
			if !maps.Equal(before, after) {
				t.Fatal("read-only projection changed source")
			}
			owner, e := OpenStore(dir)
			must(e)
			defer owner.Close()
			ownerBytes := make([]byte, len(projected))
			_, e = owner.journal.log.ReadAt(ownerBytes, 0)
			must(e)
			if owner.journal.writeOffset != int64(len(projected)) || !bytes.Equal(ownerBytes, projected) {
				t.Fatal("actual owner redo journal differs")
			}
			_, got, e := owner.GetObject("fixture", "key")
			if mode == "delete" {
				if !errors.Is(e, errNoSuchKey) {
					t.Fatal("actual owner delete missing", e)
				}
			} else {
				must(e)
				if !bytes.Equal(got, newBody) {
					t.Fatal("actual recovered body")
				}
			}
			v, e := owner.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			t.Logf("actual %s durable unit projection pending=%d units=%d missing=%d frames=%d exact journal %d→%d bytes source files unchanged=%d owner redo and deep exact", mode, pending, len(units), len(units)-start, n, size, len(projected), len(before))
		})
	}
}
