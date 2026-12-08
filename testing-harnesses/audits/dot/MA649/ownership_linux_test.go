package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestMA649BuildLiveSeed(t *testing.T) {
	out := os.Getenv("MA649_LIVE_SEED")
	if os.Getenv("MA649_BUILD_LIVE_SEED") != "1" || out == "" {
		t.Skip("explicit live seed build")
	}
	useProductionLayout(t)
	root, bodies := df22Store(t, 24, 1_200_000)
	s, err := OpenStore(root)
	mustOK(t, err)
	tierPublishSnapshot(t, s, "b")
	id, err := s.CreateMultipartUpload("b", "audit-open-multipart", "application/octet-stream", nil)
	mustOK(t, err)
	_, err = s.UploadPart("b", "audit-open-multipart", id, 1, genRandomBytes(649, 2<<20))
	mustOK(t, err)
	mustOK(t, s.Close())
	mustOK(t, os.MkdirAll(out, 0700))
	mustOK(t, os.CopyFS(filepath.Join(out, "store"), os.DirFS(root)))
	receipts := map[string]string{}
	for k, b := range bodies {
		h := sha256.Sum256(b)
		receipts[k] = hex.EncodeToString(h[:])
	}
	raw, err := json.Marshal(receipts)
	mustOK(t, err)
	mustOK(t, os.WriteFile(filepath.Join(out, "receipts.json"), raw, 0600))
}

func TestMA649LiveOffloadOwnership(t *testing.T) {
	seed := os.Getenv("MA649_LIVE_SEED")
	if seed == "" {
		t.Skip("live seed needed")
	}
	useProductionLayout(t)
	remote := newDF22Remote(t)
	root := filepath.Join(t.TempDir(), "store")
	mustOK(t, os.CopyFS(root, os.DirFS(filepath.Join(seed, "store"))))
	df22Init(t, root, remote, "ma649-live")
	s, err := OpenStore(root)
	mustOK(t, err)
	defer s.Close()
	rr, err := s.computeReachabilityObserved(false, nil)
	mustOK(t, err)
	if rr.CurrentRootCount == 0 || rr.HistoricalRootCount == 0 || rr.MultipartRootCount == 0 || rr.SnapshotRootCount == 0 {
		t.Fatal("incomplete root-scope fixture")
	}
	trace := sha256.New()
	recordCohorts646 = func(gs [][]offloadMember) {
		for _, g := range gs {
			fmt.Fprintf(trace, "group:%d\n", len(g))
			for _, m := range g {
				fmt.Fprintf(trace, "%s %s\n", m.info.id, m.cohort)
			}
		}
	}
	defer func() { recordCohorts646 = nil }()
	opt := DefaultRemoteOffloadOptions()
	opt.Apply = true
	rep, err := s.remoteOffload(opt)
	mustOK(t, err)
	if rep.DryRun || rep.Packs == 0 || rep.Objects == 0 || rep.VerifyBytes != rep.ObjectBytes {
		t.Fatalf("inexact offload report %+v", rep)
	}
	raw, err := os.ReadFile(filepath.Join(seed, "receipts.json"))
	mustOK(t, err)
	var receipts map[string]string
	mustOK(t, json.Unmarshal(raw, &receipts))
	for k, want := range receipts {
		entry, sm, err := s.headServed("b", k)
		mustOK(t, err)
		rd := s.openServedReader(sm, byteRange{0, entry.size - 1})
		h := sha256.New()
		for {
			data, err := rd.next()
			if err == io.EOF {
				break
			}
			if err != nil {
				rd.close()
				t.Fatal(err)
			}
			h.Write(data)
		}
		rd.close()
		if hex.EncodeToString(h.Sum(nil)) != want {
			t.Fatalf("signed-backend replay differs %s", k)
		}
	}
	v, err := s.Verify(true)
	mustOK(t, err)
	if !v.OK() {
		t.Fatalf("native verify %+v", v)
	}
	t.Logf("MA649 live groups=%d packs=%d verified=%d cohort=%x current=%d history=%d snapshot=%d multipart=%d payloads=%d exact=true", rep.Objects, rep.Packs, rep.VerifyBytes, trace.Sum(nil), rr.CurrentRootCount, rr.HistoricalRootCount, rr.SnapshotRootCount, rr.MultipartRootCount, len(receipts))
}
