package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
)

var ma4118Policy int

func ma4118Retire(t *testing.T, l *repLab, indices ...int) {
	for _, i := range indices {
		k := fmt.Sprintf("stage-%d.safetensors", i)
		mustOK(t, l.s.DeleteObject("b", k))
		delete(l.want, k)
	}
	l.offline(func() {
		for _, i := range indices {
			k := fmt.Sprintf("stage-%d.safetensors", i)
			zero := 0
			_, e := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", Key: k, KeepLast: &zero}, true)
			mustOK(t, e)
		}
		_, e := gcCollect(l.dir, true)
		mustOK(t, e)
		_, e = repackStore(l.dir, repackOptions{TargetBytes: 1 << 20, MaxLivePercent: 100, Compress: true})
		mustOK(t, e)
	})
}

func TestMA4118InterleavedBaseExpiry(t *testing.T) {
	defer func() { ma4118Policy = 0 }()
	here, old, tmp := os.Getenv("ZEROS3_MA4118_DIR"), os.Getenv("ZEROS3_MA4106_DIR"), os.Getenv("ZEROS3_AUDIT_EXT4_TMP")
	if here == "" || old == "" || tmp == "" {
		t.Fatal("missing pinned fixture or mount roots")
	}
	type sample struct {
		Family, Role, File, Dtype, Sha256 string
		Step, Count                       int
		Shape                             []int
	}
	var samples []struct {
		sample
		dir string
	}
	for _, d := range []string{old, here} {
		m, e := os.ReadFile(filepath.Join(d, "manifest.json"))
		mustOK(t, e)
		var rows []sample
		mustOK(t, json.Unmarshal(m, &rows))
		for _, r := range rows {
			samples = append(samples, struct {
				sample
				dir string
			}{r, d})
		}
	}
	if len(samples) != 36 {
		t.Fatal("incomplete source table", len(samples))
	}
	for _, family := range []string{"olmo", "pythia", "smol"} {
		t.Run(family, func(t *testing.T) {
			var steps []int
			for _, r := range samples {
				if r.Family == family && !slices.Contains(steps, r.Step) {
					steps = append(steps, r.Step)
				}
			}
			slices.Sort(steps)
			if len(steps) != 4 {
				t.Fatal("need four actual steps", steps)
			}
			var versions [][]byte
			var expectedHeader []byte
			for _, step := range steps {
				var raw []byte
				header := map[string]any{}
				for _, role := range []string{"embedding", "attention", "mlp"} {
					for _, r := range samples {
						if r.Family != family || r.Role != role || r.Step != step {
							continue
						}
						data, e := os.ReadFile(filepath.Join(r.dir, "data", r.File))
						mustOK(t, e)
						hash := sha256.Sum256(data)
						if len(data) != r.Count || hex.EncodeToString(hash[:]) != r.Sha256 || len(r.Shape) != 2 {
							t.Fatal("incorrect native fixture", r.File)
						}
						header[role] = map[string]any{"dtype": r.Dtype, "shape": r.Shape, "data_offsets": []int{len(raw), len(raw) + len(data)}}
						raw = append(raw, data...)
					}
				}
				if len(header) != 3 || len(raw) < 1<<20 {
					t.Fatal("invalid family shape")
				}
				h, e := json.Marshal(header)
				mustOK(t, e)
				if expectedHeader == nil {
					expectedHeader = h
				} else if !bytes.Equal(expectedHeader, h) {
					t.Fatal("model geometry changed across actual steps")
				}
				v := binary.LittleEndian.AppendUint64(nil, uint64(len(h)))
				v = append(v, h...)
				versions = append(versions, append(v, raw...))
			}
			for policy := range 4 {
				t.Run(fmt.Sprint(policy), func(t *testing.T) {
					ma4118Policy = policy
					if policy == 3 {
						ma4118Policy = 0
					}
					d, e := os.MkdirTemp(tmp, "store-")
					mustOK(t, e)
					t.Cleanup(func() {
						if e := os.RemoveAll(d); e != nil {
							t.Error(e)
						}
					})
					l := &repLab{t: t, dir: d, mode: repModePrefer, want: map[string][]byte{}}
					l.open()
					t.Cleanup(l.close)
					mustOK(t, l.s.CreateBucket("b"))
					var mount syscall.Statfs_t
					mustOK(t, syscall.Statfs(d, &mount))
					if mount.Type != 0xef53 {
						t.Fatalf("non-ext fixture %#x", mount.Type)
					}
					_, empty, _ := ma4118Footprint(t, d)
					three, one := empty, empty
					tc0, h0 := 0, 0
					if policy != 3 {
						for i := range 3 {
							l.put(fmt.Sprintf("stage-%d.safetensors", i), versions[i])
						}
						_, three, _ = ma4118Footprint(t, d)
						tc0, h0 = ma4118Depth(t, l, "stage-2.safetensors")
						ma4118Retire(t, l, 0, 1)
						l.exact("stage 2 with earlier base objects retired")
						_, one, _ = ma4118Footprint(t, d)
					}
					head := "stage-3.safetensors"
					l.put(head, versions[3])
					l.exact("new actual successor after retirement")
					_, two, _ := ma4118Footprint(t, d)
					tc1, h1 := ma4118Depth(t, l, head)
					if policy == 3 {
						ma4118Retire(t, l)
					} else {
						ma4118Retire(t, l, 2)
					}
					l.s.SetAuthorityCache(0)
					l.exact("actual latest checkpoint after pruning last predecessor")
					tc2, h2 := ma4118Depth(t, l, head)
					if tc2 != tc1 || h2 != h1 || policy == 2 && max(h0, h1) > 2 {
						t.Fatal("changed kept depth or exceeded hard diagnostic cap", tc0, h0, tc1, h1, tc2, h2)
					}
					_, after, _ := ma4118Footprint(t, d)
					v := versions[3]
					small := []int{0, 4093, 65531, 524287, len(v) / 2, len(v) - 4096}
					var source int64
					func() {
						repSourceObserver = func(st repReadStats, _ repCodecTrace) { source += st.StoredBytes }
						defer func() { repSourceObserver = nil }()
						for _, o := range small {
							_, _, out, e := l.s.GetObjectRange("b", head, byteRange{int64(o), int64(o + 4095)})
							mustOK(t, e)
							if !bytes.Equal(out, v[o:o+4096]) {
								t.Fatal("wrong directly fetched range", o)
							}
						}
					}()
					signed := gf2SignedReader(t, &authLab{t: t, dir: d, s: l.s})
					if !bytes.Equal(signed(head, 0, 0), v) {
						t.Fatal("wrong signed whole")
					}
					for _, o := range small {
						if !bytes.Equal(signed(head, o, 4096), v[o:o+4096]) {
							t.Fatal("wrong signed range", o)
						}
					}
					t.Logf("MA4118 family=%s policy=%d three=%d retained_before_new=%d two_after_new=%d retained_latest=%d old_tensors=%d old_depth=%d now_tensors=%d now_depth=%d source_bytes=%d", family, policy, three-empty, one-empty, two-empty, after-empty, tc0, h0, tc2, h2, source)
				})
			}
			t.Logf("MA4118 exact: %s actual newest checkpoint before and after pruning", family)
		})
	}
}
