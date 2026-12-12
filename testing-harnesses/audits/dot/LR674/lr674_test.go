package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type lr674Root struct {
	id, sha, tag, mime string
	size               int64
}
type lr674Op struct {
	key            string
	current, prior *lr674Root
	priorBytes     int
}

func lr674Put(p journalPutPayloadV2) (lr674Root, *lr674Root) {
	a := lr674Root{p.ManifestUUID, p.ManifestSHA256, p.ETag, p.ContentType, p.Size}
	if p.Previous == nil {
		return a, nil
	}
	old := p.Previous
	return a, &lr674Root{old.ManifestUUID, old.ManifestSHA256, old.ETag, old.ContentType, old.Size}
}
func TestLR674PreviousRootReferenceFloor(t *testing.T) {
	families := []string{"curl", "nginx", "zstd"}
	if scope := os.Getenv("LR674_FAMILIES"); scope != "" {
		families = strings.Split(scope, ",")
	}
	for _, family := range families {
		capBytes := 32 << 10
		if family == "nginx" {
			capBytes = 128 << 10
		}
		paths, e := filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"), family+"-*.tar.gz"))
		if e != nil || len(paths) != 4 {
			t.Fatal("official archives required")
		}
		var rr [4]map[string][]byte
		for i, p := range paths {
			rr[i] = lr651Tar(t, p)
		}
		var names []string
		for name, to := range rr[3] {
			if len(to) < 300 || len(to) > capBytes || len(rr[0][name]) == 0 || len(rr[1][name]) == 0 || len(rr[2][name]) == 0 || bytes.Equal(to, rr[2][name]) {
				continue
			}
			names = append(names, name)
		}
		slices.SortFunc(names, strings.Compare)
		if len(names) < 8 {
			t.Fatal("need changing small members", family, len(names))
		}
		n := min(128, len(names))
		chosen := make([]string, n)
		for i := range chosen {
			chosen[i] = names[i*(len(names)-1)/(n-1)]
		}
		l := newAuthLab(t)
		for v, files := range rr {
			for i, name := range chosen {
				key := fmt.Sprintf("key-%03d", i)
				if v == 2 && i%11 == 0 {
					if e := l.s.DeleteObject("b", key); e != nil {
						t.Fatal(e)
					}
				}
				typ := []string{"text/plain", "application/octet-stream", "application/json"}[(i+v)%3]
				data := files[name]
				if _, e := l.s.PutObject("b", key, data, typ, nil); e != nil {
					t.Fatal(e)
				}
				l.want[key] = data
			}
		}
		l.close()
		f, e := os.Open(filepath.Join(l.dir, "journal", "visibility.log"))
		if e != nil {
			t.Fatal(e)
		}
		end, _, rs, e := replayJournal(f)
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		var ops []lr674Op
		compact := 0
		for _, r := range rs {
			switch {
			case journalIsBinPut(r.payload):
				var p journalPutPayloadV2
				var prev journalArchivedVersionPayload
				var ps [32]byte
				dig, has, e := decodeJournalBinPutTo(r.payload, &p, &prev, &ps, nil, nil)
				if e != nil {
					t.Fatal(e)
				}
				p.ManifestSHA256 = fmt.Sprintf("%x", dig)
				n := 0
				if has {
					prev.ManifestSHA256 = fmt.Sprintf("%x", ps)
					p.Previous = &prev
					n = len(appendJournalBinRoot(nil, prev.ManifestUUID, prev.VersionID, prev.ETag, prev.ContentType, prev.Size, ps, r.payload[3] == journalBinPut2[3]))
					if n == 0 {
						t.Fatal("must price a valid actual prior root")
					}
				}
				a, old := lr674Put(p)
				ops = append(ops, lr674Op{nsKey(p.Bucket, p.Key), &a, old, n})
				compact++
			case bytes.HasPrefix(r.payload, []byte(journalBinDelete)):
				p, e := decodeJournalBinDelete(r.payload)
				if e != nil {
					t.Fatal(e)
				}
				old := p.Archived
				sum, e := decodeHexSHA256(old.ManifestSHA256)
				if e != nil {
					t.Fatal(e)
				}
				n := len(appendJournalBinRoot(nil, old.ManifestUUID, old.VersionID, old.ETag, old.ContentType, old.Size, sum, true))
				ops = append(ops, lr674Op{nsKey(p.Bucket, p.Key), nil, &lr674Root{old.ManifestUUID, old.ManifestSHA256, old.ETag, old.ContentType, old.Size}, n})
				compact++
			case r.recType == recordTypePutObjectRootV2:
				var p journalPutPayloadV2
				if e := json.Unmarshal(r.payload, &p); e != nil {
					t.Fatal(e)
				}
				a, old := lr674Put(p)
				ops = append(ops, lr674Op{nsKey(p.Bucket, p.Key), &a, old, 0})
			case r.recType == recordTypeDeleteObjectRootV2:
				var p journalDeleteObjectPayloadV2
				if e := json.Unmarshal(r.payload, &p); e != nil {
					t.Fatal(e)
				}
				old := p.Archived
				ops = append(ops, lr674Op{nsKey(p.Bucket, p.Key), nil, &lr674Root{old.ManifestUUID, old.ManifestSHA256, old.ETag, old.ContentType, old.Size}, 0})
			case r.recType == recordTypePutObjectRoot:
				var p journalPutPayload
				if e := json.Unmarshal(r.payload, &p); e != nil {
					t.Fatal(e)
				}
				a := lr674Root{p.ManifestUUID, p.ManifestSHA256, p.ETag, p.ContentType, p.Size}
				ops = append(ops, lr674Op{nsKey(p.Bucket, p.Key), &a, nil, 0})
			case r.recType == recordTypeDeleteObjectRoot:
				var p journalDeleteObjectPayload
				if e := json.Unmarshal(r.payload, &p); e != nil {
					t.Fatal(e)
				}
				ops = append(ops, lr674Op{nsKey(p.Bucket, p.Key), nil, nil, 0})
			}
		}
		if compact < n*3 {
			t.Fatal("expected actual compact writes", compact)
		}
		for _, reset := range []int{0, 32, 128, 512} {
			m := map[string]lr674Root{}
			seen, usable, fallback, saveID, saveDigest := 0, 0, 0, 0, 0
			for i, op := range ops {
				if reset > 0 && i%reset == 0 {
					clear(m)
				}
				if op.prior != nil {
					seen++
					old, present := m[op.key]
					if present && old != *op.prior {
						t.Fatal("would reconstruct different immutable metadata", family, op.key)
					}
					if !present {
						fallback++
					} else if op.priorBytes > 0 {
						usable++
						// Charge new archive UUID, SHA-256 and a discriminator. The stricter
						// ledger also keeps the prior manifest UUID alongside its digest.
						saveID += max(0, op.priorBytes-(16+32+16+1))
						saveDigest += max(0, op.priorBytes-(16+32+1))
					}
				}
				if op.current == nil {
					delete(m, op.key)
				} else {
					m[op.key] = *op.current
				}
			}
			if reset == 0 && (fallback != 0 || usable == 0) {
				t.Fatal("full replay root provenance", fallback, usable)
			}
			t.Logf("LR674 row family=%s reset=%d ops=%d compact=%d native_journal=%d prior=%d usable=%d full_fallback=%d id_guard_bound=%d digest_guard_bound=%d", family, reset, len(ops), compact, end, seen, usable, fallback, saveID, saveDigest)
		}
		l.open()
		l.exact("native reopened journal unchanged")
	}
}
