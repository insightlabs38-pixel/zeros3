package main

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"testing"
	"time"
)

func versionTxnRaw1764(typ byte, b []byte) []byte {
	return append(binary.AppendUvarint([]byte{transactionRowRaw, typ}, uint64(len(b))), b...)
}
func TestBacklogNativeVersionedTxnRecovery1764(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if cut := os.Getenv("ZS_VERSION_TXN_CUT_1764"); cut != "" {
		s, e := OpenStore(os.Getenv("ZS_VERSION_TXN_STORE_1764"))
		ok(e)
		defer s.beginOp()()
		source, e := s.lookupObject("versioned", "source")
		ok(e)
		m, e := s.readVerifiedManifest(source.manifestUUID, source.manifestSHA256)
		ok(e)
		m.ManifestUUID = os.Getenv("ZS_VERSION_TXN_NEW_1764")
		m.VersionID = m.ManifestUUID
		m.CreatedAt = time.Now().UTC()
		id, sum, e := s.publishManifest(m)
		ok(e)
		oldRows, old, e := s.ListVersions("versioned", "put")
		ok(e)
		if old == nil {
			t.Fatal("old put")
		}
		previous := archivedVersionPayload(old, historyReasonOverwritten)
		keepVersionID(previous, oldRows)
		put := journalPutPayloadV2{Bucket: "versioned", Key: "put", ManifestUUID: id, VersionID: id, ManifestSHA256: hex.EncodeToString(sum[:]), Size: m.TotalLength, ETag: m.ETag, ContentType: m.ContentType, Previous: previous}
		rows, del, e := s.ListVersions("versioned", "del")
		ok(e)
		if del == nil {
			t.Fatal("old del")
		}
		prior := archivedVersionPayload(del, historyReasonDeleted)
		keepVersionID(prior, rows)
		mark := buildManifestV1FromRefs(nil, 0, sha256.Sum256(nil), hex.EncodeToString(func() []byte { x := md5.Sum(nil); return x[:] }()), versionMarkerType, nil)
		mark.ManifestUUID = os.Getenv("ZS_VERSION_TXN_MARK_1764")
		mark.VersionID = mark.ManifestUUID
		mid, msum, e := s.publishManifest(mark)
		ok(e)
		mp := archivedVersionPayload(&objectEntry{manifestUUID: mid, manifestSHA256: msum, etag: mark.ETag, contentType: mark.ContentType}, historyReasonDeleted)
		mp.VersionID = mid
		a := journalDeleteObjectPayloadV2{Bucket: "versioned", Key: "del", Archived: *prior}
		b := journalDeleteObjectPayloadV2{Bucket: "versioned", Key: "del", Archived: *mp}
		var pb, ab, bb []byte
		if os.Getenv("ZS_VERSION_TXN_CODEC_1764") == "native" {
			pb, e = s.marshalJournalPut(put, sum)
			ok(e)
			ab, e = s.marshalJournalDelete(a)
			ok(e)
			bb, e = s.marshalJournalDelete(b)
			ok(e)
		} else {
			pb, e = json.Marshal(put)
			ok(e)
			ab, e = json.Marshal(a)
			ok(e)
			bb, e = json.Marshal(b)
			ok(e)
		}
		txn, _ := nsParseUUID(newUUIDv7())
		now := time.Now().UTC()
		w := transactionWriter{head: transactionHead{txn: txn, sec: now.Unix(), nano: int64(now.Nanosecond())}, bodies: [][]byte{append(versionTxnRaw1764(recordTypePutObjectRootV2, pb), versionTxnRaw1764(recordTypeDeleteObjectRootV2, ab)...), versionTxnRaw1764(recordTypeDeleteObjectRootV2, bb)}, bases: []uint64{0, 2}}
		frames, e := w.frames()
		ok(e)
		ok(s.ensureFeature(transactionFeature))
		ok(s.ensureFeature(journalCompact2Feature))
		if cut == "incomplete" {
			frames = frames[:1]
		}
		_, e = s.journal.appendFrames(frames)
		ok(e)
		os.Exit(73)
	}
	for _, codec := range []string{"json", "native"} {
		for _, cut := range []string{"incomplete", "complete"} {
			t.Run(codec+"-"+cut, func(t *testing.T) {
				root := t.TempDir()
				s, e := OpenStore(root)
				ok(e)
				ok(s.CreateBucket("versioned"))
				ok(s.KeepVersions("versioned"))
				p, e := s.PutObject("versioned", "put", []byte("old put"), "text/plain", nil)
				ok(e)
				d, e := s.PutObject("versioned", "del", []byte("old delete"), "text/plain", nil)
				ok(e)
				_, e = s.PutObject("versioned", "source", []byte("restored body"), "text/plain", map[string]string{"origin": "source"})
				ok(e)
				id, mark := newUUIDv7(), newUUIDv7()
				ok(s.Close())
				cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeVersionedTxnRecovery1764$")
				cmd.Env = append(os.Environ(), "ZS_VERSION_TXN_CUT_1764="+cut, "ZS_VERSION_TXN_CODEC_1764="+codec, "ZS_VERSION_TXN_STORE_1764="+root, "ZS_VERSION_TXN_NEW_1764="+id, "ZS_VERSION_TXN_MARK_1764="+mark)
				out, e := cmd.CombinedOutput()
				var ex *exec.ExitError
				if !errors.As(e, &ex) || ex.ExitCode() != 73 {
					t.Fatal(string(out), e)
				}
				s, e = OpenStore(root)
				ok(e)
				defer func() { s.Close() }()
				check := func() {
					current, body, e := s.GetObject("versioned", "put")
					ok(e)
					if cut == "incomplete" {
						if current.manifestUUID != p.manifestUUID || string(body) != "old put" {
							t.Fatal(current, body)
						}
						cd, body, e := s.GetObject("versioned", "del")
						ok(e)
						if cd.manifestUUID != d.manifestUUID || string(body) != "old delete" {
							t.Fatal(cd, body)
						}
						if _, _, e = s.objectVersion("versioned", "put", id); !errors.Is(e, errNoSuchVersion) {
							t.Fatal("partial put visible", e)
						}
						if _, _, e = s.objectVersion("versioned", "del", mark); !errors.Is(e, errNoSuchVersion) {
							t.Fatal("partial marker visible", e)
						}
					} else {
						if current.manifestUUID != id || string(body) != "restored body" {
							t.Fatal(current, body)
						}
						if _, _, e = s.GetObject("versioned", "del"); !errors.Is(e, errNoSuchKey) {
							t.Fatal("marker head not absent", e)
						}
						for _, k := range []struct {
							key, id string
							marker  bool
						}{{"put", p.manifestUUID, false}, {"put", id, false}, {"del", d.manifestUUID, false}, {"del", mark, true}} {
							v, m, e := s.objectVersion("versioned", k.key, k.id)
							if e != nil || v == nil || m != k.marker {
								t.Fatal(k, v, m, e)
							}
						}
						rows, cur, e := s.ListVersions("versioned", "del")
						ok(e)
						if cur != nil || len(rows) != 2 || rows[0].versionID != d.manifestUUID || rows[1].versionID != mark || rows[0].seq >= rows[1].seq {
							t.Fatal("history sequence or identity", rows, cur)
						}
					}
					v, e := s.Verify(true)
					ok(e)
					if !v.OK() {
						t.Fatal(v.Issues)
					}
				}
				check()
				_, e = s.PutObject("versioned", "after", []byte("later ordinary write"), "", nil)
				ok(e)
				ok(s.nsConsolidate(true))
				ok(s.Close())
				s, e = OpenStore(root)
				ok(e)
				check()
				t.Logf("version raw1764 codec=%s cut=%s exact native replay and namespace consolidation", codec, cut)
			})
		}
	}
}
