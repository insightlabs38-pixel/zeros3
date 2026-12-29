package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestBacklogNativeNixSignature3562(t *testing.T) {
	type obj struct {
		Store, Signature string
		Raw              string `json:"raw_narinfo"`
		FingerprintSHA   string `json:"fingerprint_sha256"`
	}
	var r struct {
		Public string `json:"public_key"`
		Rows   []struct {
			Codec   string
			Objects []obj
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3561/out/result.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &r); e != nil {
		t.Fatal(e)
	}
	key, enc, _ := strings.Cut(r.Public, ":")
	raw, e := base64.StdEncoding.DecodeString(enc)
	if e != nil {
		t.Fatal(e)
	}
	raw[0] ^= 1
	wrong := key + ":" + base64.StdEncoding.EncodeToString(raw)
	byStore := map[string]string{}
	count := 0
	for _, q := range r.Rows {
		for _, x := range q.Objects {
			n, e := ParseNixNarInfo([]byte(x.Raw))
			if e != nil {
				t.Fatal(e)
			}
			fp, e := n.NixFingerprint()
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(fp)) != x.FingerprintSHA {
				t.Fatal("actual independent fingerprint", e)
			}
			if e = n.VerifyNixSignature(r.Public); e != nil {
				t.Fatal("actual official signature", e)
			}
			if old, ok := byStore[x.Store]; ok && old != x.Signature {
				t.Fatal("transport changed intrinsic signature")
			}
			byStore[x.Store] = x.Signature
			count++
			if e = n.VerifyNixSignature(wrong); e == nil {
				t.Fatal("wrong pinned public key verified")
			}
			bad := n
			bad.NarHash[0] ^= 1
			if e = bad.VerifyNixSignature(r.Public); e == nil {
				t.Fatal("wrong NAR hash verified")
			}
			bad = n
			bad.NarSize++
			if e = bad.VerifyNixSignature(r.Public); e == nil {
				t.Fatal("wrong NAR size verified")
			}
			bad = n
			bad.StorePath += "-test"
			if e = bad.VerifyNixSignature(r.Public); e == nil {
				t.Fatal("wrong store path verified")
			}
			if len(n.References) > 0 {
				bad = n
				bad.References = slices.Clone(n.References[:len(n.References)-1])
				if e = bad.VerifyNixSignature(r.Public); e == nil {
					t.Fatal("removed declared ref verified")
				}
			}
			ordered := n
			ordered.References = slices.Clone(n.References)
			slices.Reverse(ordered.References)
			if e = ordered.VerifyNixSignature(r.Public); e != nil {
				t.Fatal("reference order changed canonical signature", e)
			}
			bad = n
			bad.Signatures = nil
			if e = bad.VerifyNixSignature(r.Public); e == nil {
				t.Fatal("unsigned content-addressed record verified")
			}
			// Transport is explicitly not part of the intrinsic message; passing
			// detached signature alone must not imply transport verification.
			changed := n
			changed.URL = "local-unused-test"
			changed.FileHash[0] ^= 1
			changed.FileSize++
			if e = changed.VerifyNixSignature(r.Public); e != nil {
				t.Fatal("transport-only change affected intrinsic signature", e)
			}
			t.Logf("actual codec=%s object=%s trusted-key detached signature exact refs=%d", q.Codec, x.Store, len(n.References))
		}
	}
	if count != 8 || len(byStore) != 4 {
		t.Fatal(count, len(byStore))
	}
}
