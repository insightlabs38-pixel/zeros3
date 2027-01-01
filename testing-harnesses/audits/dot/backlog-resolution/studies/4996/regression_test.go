package main

import (
	"bytes"
	"crypto"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestExperimentDetachedAttestation4996(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	parent := os.Getenv("ZS_BACKLOG_ROOT4996")
	out := os.Getenv("ZS_DSSE4996_OUT")
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	create := func(name string, data []byte) *FileTreeRoot {
		r, e := s.FileTreeCreate()
		must(e)
		x, e := s.FileTreeApply(r.Tree, FileTreeApplyOptions{}, func(fn func(int, *FileTreeOp) error) error {
			return fn(1, &FileTreeOp{Op: "put", Path: name, Data: data})
		})
		must(e)
		return x.Root
	}
	source, e := os.ReadFile(filepath.Join(parent, "studies/4972/main.go"))
	must(e)
	binary, e := os.ReadFile("/tmp/zeros3-bgzf-reference4972")
	must(e)
	corpus, e := os.ReadFile(filepath.Join(parent, "studies/4979/out/events.jsonl.gz"))
	must(e)
	report, e := os.ReadFile(filepath.Join(parent, "studies/4982/out/reference.jsonl"))
	must(e)
	src := create("main.go", source)
	program := create("bgzf-reference", binary)
	input := create("events.jsonl.gz", corpus)
	result := create("session-reference.jsonl", report)
	req := CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Name: "attestation-research-fixture", Operation: newUUIDv7(), Experiment: &ExperimentRequest{Roles: []ExperimentRole{
		{Member: "source", Role: "data"}, {Member: "artifact", Role: "data", From: []string{"source"}, Builder: "local go build reference"},
		{Member: "input", Role: "data"}, {Member: "result", Role: "data", From: []string{"input"}, Builder: "local independent session model"}}}}
	for _, x := range []struct {
		name string
		r    *FileTreeRoot
	}{{"source", src}, {"artifact", program}, {"input", input}, {"result", result}} {
		req.Members = append(req.Members, CaptureMember{Name: x.name, Kind: "tree", ID: x.r.Tree})
	}
	_, e = s.CaptureTake(req, nil)
	must(e)
	// Public deterministic test vectors only, never actual operator credentials.
	key := func(i byte) ed25519.PrivateKey {
		seed := sha256.Sum256([]byte{'Z', 'S', '-', 'T', 'E', 'S', 'T', '-', i})
		return ed25519.NewKeyFromSeed(seed[:])
	}
	a, b, c := key(1), key(2), key(3)
	policy := ExperimentAttestationPolicy{Trusted: []ed25519.PublicKey{a.Public().(ed25519.PublicKey), b.Public().(ed25519.PublicKey)}, Threshold: 2, MaxSignatures: 4, MaxBytes: 1 << 20}
	raw, receipt, e := s.ExperimentAttest(req.Series, 1, []crypto.Signer{a, b}, policy.MaxBytes)
	must(e)
	verified, e := s.ExperimentVerifyAttestation(req.Series, 1, raw, policy)
	must(e)
	if receipt != verified || receipt.Statements != 2 || receipt.MinTrustedSignatures != 2 {
		t.Fatal("receipt mismatch", receipt, verified)
	}
	bad := func(raw []byte, p ExperimentAttestationPolicy) {
		t.Helper()
		if _, e := s.ExperimentVerifyAttestation(req.Series, 1, raw, p); e == nil {
			t.Fatal("unexpected attestation acceptance")
		}
	}
	one, _, e := s.ExperimentAttest(req.Series, 1, []crypto.Signer{a}, policy.MaxBytes)
	must(e)
	bad(one, policy)
	wrong := policy
	wrong.Trusted = []ed25519.PublicKey{a.Public().(ed25519.PublicKey), c.Public().(ed25519.PublicKey)}
	bad(raw, wrong)
	dup := policy
	dup.Trusted = []ed25519.PublicKey{a.Public().(ed25519.PublicKey), a.Public().(ed25519.PublicKey)}
	bad(raw, dup)
	low := policy
	low.MaxBytes = int64(len(raw)) - 1
	bad(raw, low)
	lines := bytes.Split(bytes.TrimSuffix(raw, []byte{'\n'}), []byte{'\n'})
	bad(append(bytes.Join(lines[:2], []byte{'\n'}), '\n'), policy)
	swapped := [][]byte{lines[1], lines[0], lines[2]}
	bad(append(bytes.Join(swapped, []byte{'\n'}), '\n'), policy)
	var env expDSSEEnvelope
	must(json.Unmarshal(lines[0], &env))
	env.Signatures = []expDSSESig{env.Signatures[0], env.Signatures[0]}
	altered, e := json.Marshal(env)
	must(e)
	bad(bytes.Join([][]byte{altered, lines[1], lines[2], {}}, []byte{'\n'}), policy)
	// Test strict envelope ambiguity boundary using public test fixtures.
	duplicated := append([]byte(`{"payloadType":"application/vnd.in-toto+json",`), lines[0][1:]...)
	bad(bytes.Join([][]byte{duplicated, lines[1], lines[2], {}}, []byte{'\n'}), policy)
	// The key ID is only advisory; actual trusted signatures remain valid.
	must(json.Unmarshal(lines[0], &env))
	env.Signatures[0].KeyID = "test-label-not-trust"
	altered, e = json.Marshal(env)
	must(e)
	_, e = s.ExperimentVerifyAttestation(req.Series, 1, bytes.Join([][]byte{altered, lines[1], lines[2], {}}, []byte{'\n'}), policy)
	must(e)
	// Native verified export and independent consumer payloads, saved from
	// this actual qualification run (race may generate a different native ID).
	export := filepath.Join(t.TempDir(), "capsule")
	recovered, e := s.ExperimentExportLayout(req.Series, 1, export)
	must(e)
	if !recovered.Recovered {
		t.Fatal("export")
	}
	for _, name := range []string{experimentFile, expStatements} {
		data, e := os.ReadFile(filepath.Join(export, name))
		must(e)
		must(os.WriteFile(filepath.Join(out, name), data, 0600))
	}
	must(os.WriteFile(filepath.Join(out, "envelopes.jsonl"), raw, 0600))
	public, e := json.Marshal(policy.Trusted)
	must(e)
	must(os.WriteFile(filepath.Join(out, "public-test-keys.json"), public, 0600))
	bjson, e := json.Marshal(receipt)
	must(e)
	must(os.WriteFile(filepath.Join(out, "receipt.json"), bjson, 0600))
	t.Logf("native detached actual statements=%d trusted=%d bytes=%d source-series=%s", receipt.Statements, receipt.MinTrustedSignatures, len(raw), receipt.Series)
	// New generation differs in source; prior signatures remain verifiable
	// against precisely the old native immutable generation only.
	_, e = s.FileTreeApply(src.Tree, FileTreeApplyOptions{Expect: src.Gen}, func(fn func(int, *FileTreeOp) error) error {
		return fn(1, &FileTreeOp{Op: "put", Path: "main.go", Data: append(bytes.Clone(source), '\n')})
	})
	must(e)
	_, e = s.CaptureTake(CaptureRequest{Version: 1, Series: req.Series, Operation: newUUIDv7(), Experiment: &ExperimentRequest{}}, nil)
	must(e)
	if _, e = s.ExperimentVerifyAttestation(req.Series, 2, raw, policy); e == nil {
		t.Fatal("old generation replay accepted")
	}
	_, e = s.ExperimentVerifyAttestation(req.Series, 1, raw, policy)
	must(e)
}
