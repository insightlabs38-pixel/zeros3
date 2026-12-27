package main

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"
)

// df220Artifact is a manifest about subject (OCI 1.1): an empty configuration, one blob, an artifact type and annotations.
func df220Artifact(t *testing.T, r *df198Reg, repo string, subject []byte, artifactType string, payload []byte, note string) []byte {
	t.Helper()
	empty := []byte("{}")
	r.blob(repo, empty)
	r.blob(repo, payload)
	type desc = map[string]any
	m := desc{"schemaVersion": 2, "mediaType": ociImageType,
		"config": desc{"mediaType": "application/vnd.oci.empty.v1+json", "digest": df198Sum(empty), "size": 2},
		"layers": []desc{{"mediaType": "application/octet-stream", "digest": df198Sum(payload), "size": len(payload)}}}
	if artifactType != "" {
		m["artifactType"] = artifactType
	}
	if note != "" {
		m["annotations"] = map[string]string{"org.example.note": note}
	}
	if subject != nil {
		m["subject"] = desc{"mediaType": ociImageType, "digest": df198Sum(subject), "size": len(subject)}
	}
	body, _ := json.Marshal(m)
	h, _ := r.want(201, "PUT", "/v2/"+repo+"/manifests/"+df198Sum(body), body, "Content-Type", ociImageType)
	if subject != nil && h.Get("OCI-Subject") != df198Sum(subject) {
		t.Fatalf("OCI-Subject: %q", h.Get("OCI-Subject"))
	}
	return body
}

func df220Referrers(t *testing.T, r *df198Reg, repo string, subject []byte, query string) (got []ociDesc, filtered string) {
	t.Helper()
	h, body := r.want(200, "GET", "/v2/"+repo+"/referrers/"+df198Sum(subject)+query, nil)
	var ix struct {
		SchemaVersion int       `json:"schemaVersion"`
		MediaType     string    `json:"mediaType"`
		Manifests     []ociDesc `json:"manifests"`
	}
	if err := json.Unmarshal(body, &ix); err != nil || ix.SchemaVersion != 2 || ix.MediaType != ociIndexType || h.Get("Content-Type") != ociIndexType || ix.Manifests == nil {
		t.Fatalf("referrers: %v %s", err, body)
	}
	return ix.Manifests, h.Get("OCI-Filters-Applied")
}

// TestDF220Referrers: manifests with a subject are found by the referrers API with their exact descriptors, filtered by artifact type,
// kept by prune as long as their subject stays, and go with it; a referrer of what never came stays where only that matters.
func TestDF220Referrers(t *testing.T) {
	r := df198New(t)
	names, files := df198Files(31, 20)
	one := df198Make(t, df198Tar(t, time.Unix(1, 0), names, files))
	two := df198Make(t, df198Tar(t, time.Unix(2, 0), names[3:], files))
	r.push("app", "v1", one)
	r.push("app", "v2", two)

	sig := df220Artifact(t, r, "app", one.manifest, "application/vnd.example.signature", []byte("signature of one"), "s")
	sbom := df220Artifact(t, r, "app", one.manifest, "application/spdx+json", []byte(`{"spdxVersion":"SPDX-2.3"}`), "")
	plain := df220Artifact(t, r, "app", one.manifest, "", []byte("no artifact type"), "")
	ofSig := df220Artifact(t, r, "app", sig, "application/vnd.example.signature", []byte("countersignature"), "")
	never := df198Sum([]byte("never pushed"))
	dangling := df220Artifact(t, r, "app", []byte("never pushed"), "application/vnd.example.signature", []byte("early"), "")
	_ = dangling

	got, f := df220Referrers(t, r, "app", one.manifest, "")
	want := []ociDesc{
		{MediaType: ociImageType, Digest: df198Sum(sig), Size: int64(len(sig)), ArtifactType: "application/vnd.example.signature", Annotations: map[string]string{"org.example.note": "s"}},
		{MediaType: ociImageType, Digest: df198Sum(sbom), Size: int64(len(sbom)), ArtifactType: "application/spdx+json"},
		{MediaType: ociImageType, Digest: df198Sum(plain), Size: int64(len(plain)), ArtifactType: "application/vnd.oci.empty.v1+json"},
	}
	slices.SortFunc(want, func(a, b ociDesc) int { return strings.Compare(a.Digest, b.Digest) })
	if js, _ := json.Marshal(got); f != "" || !bytes.Equal(js, must(json.Marshal(want))) {
		t.Fatalf("referrers of one:\n%s\nwant\n%s", js, must(json.Marshal(want)))
	}
	if got, f := df220Referrers(t, r, "app", one.manifest, "?artifactType=application/spdx%2Bjson"); f != "artifactType" || len(got) != 1 || got[0].Digest != df198Sum(sbom) {
		t.Fatalf("filtered: %q %+v", f, got)
	}
	if got, _ := df220Referrers(t, r, "app", sig, ""); len(got) != 1 || got[0].Digest != df198Sum(ofSig) {
		t.Fatalf("referrers of the signature: %+v", got)
	}
	for _, repo := range []string{"other", "plain/app"} { // no 404 for the referrers API
		if got, _ := df220Referrers(t, r, repo, one.manifest, ""); len(got) != 0 && repo == "other" || repo == "plain/app" && len(got) != 3 {
			t.Fatalf("%s: %+v", repo, got)
		}
	}
	if got, _ := df220Referrers(t, r, "app", two.manifest, ""); len(got) != 0 {
		t.Fatalf("two: %+v", got)
	}
	r.want(400, "GET", "/v2/app/referrers/sha256:abc", nil)
	r.want(400, "GET", "/v2/app/referrers/"+df198Sum(sig)+"?artifactType=nonsense", nil)
	// The referrers themselves are manifests that any client reads by digest, byte for byte.
	for _, b := range [][]byte{sig, sbom, plain, ofSig} {
		if _, m := r.want(200, "GET", "/v2/app/manifests/"+df198Sum(b), nil); !bytes.Equal(m, b) {
			t.Fatal("a referrer differs")
		}
	}
	if res, err := r.c.verify(t.Context(), 0); err != nil || len(res.Bad)+len(res.Absent) > 0 {
		t.Fatalf("verify: %+v %v", res, err)
	}

	// prune drops what no tag leads to, but not referrers of what stays: the chain through the signature stays.
	untagged := df198Make(t, df198Tar(t, time.Unix(3, 0), names[:4], files))
	r.push("app", df198Sum(untagged.manifest), untagged)
	_, err := r.c.prune(t.Context())
	mustOK(t, err)
	r.want(404, "GET", "/v2/app/manifests/"+df198Sum(untagged.manifest), nil)
	if r.do("GET", "/v2/app/manifests/"+never, nil); r.has(ociBlobDir, []byte("early")) {
		t.Fatal("prune kept a referrer whose subject no tag leads to")
	}
	if got, _ := df220Referrers(t, r, "app", one.manifest, ""); len(got) != 3 {
		t.Fatalf("after prune: %+v", got)
	}
	if got, _ := df220Referrers(t, r, "app", sig, ""); len(got) != 1 {
		t.Fatalf("after prune, of the signature: %+v", got)
	}

	// A referrer of a manifest that is not there stays when something else goes.
	early := df220Artifact(t, r, "app", []byte("still not pushed"), "application/vnd.example.signature", []byte("early again"), "")
	// The tag moves on: one stays under its digest with its referrers; its removal takes them along, blobs included.
	r.push("app", "v1", two)
	if got, _ := df220Referrers(t, r, "app", one.manifest, ""); len(got) != 3 {
		t.Fatalf("after the tag moved: %+v", got)
	}
	r.want(202, "DELETE", "/v2/app/manifests/"+df198Sum(one.manifest), nil)
	for _, b := range [][]byte{sig, sbom, plain, ofSig} {
		r.want(404, "GET", "/v2/app/manifests/"+df198Sum(b), nil)
	}
	if got, _ := df220Referrers(t, r, "app", one.manifest, ""); len(got) != 0 {
		t.Fatalf("after the removal: %+v", got)
	}
	for _, b := range [][]byte{[]byte("signature of one"), []byte("countersignature"), sig} {
		if r.has(ociBlobDir, b) {
			t.Fatal("a blob of a removed referrer stays")
		}
	}
	if _, m := r.want(200, "GET", "/v2/app/manifests/"+df198Sum(early), nil); !bytes.Equal(m, early) || !r.has(ociBlobDir, []byte("{}")) {
		t.Fatal("a referrer of nothing that went")
	}
	r.exact("app", "v2", two)
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
