// Standalone DSSE interoperability reference. Public test keys only.
package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
)

const media = "application/vnd.in-toto+json"

type sig struct {
	KeyID string `json:"keyid,omitempty"`
	Sig   string `json:"sig"`
}
type envelope struct {
	PayloadType string `json:"payloadType"`
	Payload     string `json:"payload"`
	Signatures  []sig  `json:"signatures"`
}

func pae(t string, b []byte) []byte {
	var out []byte
	out = append(out, "DSSEv1 "...)
	out = strconv.AppendInt(out, int64(len(t)), 10)
	out = append(out, ' ')
	out = append(out, t...)
	out = append(out, ' ')
	out = strconv.AppendInt(out, int64(len(b)), 10)
	out = append(out, ' ')
	out = append(out, b...)
	return out
}
func verify(e envelope, expected []byte, pubs []ed25519.PublicKey, threshold int) error {
	if threshold < 1 || threshold > len(pubs) || e.PayloadType != media || len(e.Signatures) < 1 || len(e.Signatures) > 16 {
		return errors.New("policy or envelope")
	}
	body, err := base64.StdEncoding.Strict().DecodeString(e.Payload)
	if err != nil {
		return err
	}
	if len(body) > 1<<20 {
		return errors.New("reference payload bound")
	}
	msg := pae(e.PayloadType, body)
	seen := map[[32]byte]bool{}
	for _, s := range e.Signatures {
		v, err := base64.StdEncoding.Strict().DecodeString(s.Sig)
		if err != nil || len(v) != ed25519.SignatureSize {
			continue
		}
		for _, p := range pubs {
			k := sha256.Sum256(p)
			if !seen[k] && len(p) == ed25519.PublicKeySize && ed25519.Verify(p, msg, v) {
				seen[k] = true
				break
			}
		}
	}
	if len(seen) < threshold {
		return errors.New("insufficient distinct trusted signatures")
	}
	if !bytes.Equal(body, expected) {
		return errors.New("signed payload is not expected statement bytes")
	}
	return nil
}
func decodeLine(b []byte) (envelope, error) {
	var e envelope
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(&e); err != nil {
		return e, err
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return e, errors.New("trailing data")
	}
	return e, nil
}
func read(path string) []byte {
	b, e := os.ReadFile(path)
	if e != nil {
		panic(e)
	}
	return b
}
func lines(b []byte) [][]byte { return bytes.Split(bytes.TrimSuffix(b, []byte{'\n'}), []byte{'\n'}) }
func testKey(i int) ed25519.PrivateKey {
	s := sha256.Sum256([]byte(fmt.Sprintf("ZeroS3 public research-only fixture 4983 %d", i)))
	return ed25519.NewKeyFromSeed(s[:])
}
func sign(b []byte, ids ...int) envelope {
	e := envelope{PayloadType: media, Payload: base64.StdEncoding.EncodeToString(b)}
	for _, i := range ids {
		e.Signatures = append(e.Signatures, sig{fmt.Sprintf("test-%d", i), base64.StdEncoding.EncodeToString(ed25519.Sign(testKey(i), pae(media, b)))})
	}
	return e
}
func checkSet(raw []byte, want [][]byte, pubs []ed25519.PublicKey) error {
	ls := lines(raw)
	if len(ls) != len(want) {
		return errors.New("statement count mismatch")
	}
	for i, l := range ls {
		e, err := decodeLine(l)
		if err != nil {
			return err
		}
		if err = verify(e, want[i], pubs, 2); err != nil {
			return err
		}
	}
	return nil
}
func main() {
	d := os.Args[1]
	want := lines(read(filepath.Join(d, "expected.jsonl")))
	var keys []string
	if err := json.Unmarshal(read(filepath.Join(d, "trust.json")), &keys); err != nil {
		panic(err)
	}
	var pubs []ed25519.PublicKey
	for _, s := range keys {
		b, e := base64.StdEncoding.Strict().DecodeString(s)
		if e != nil || len(b) != 32 {
			panic("invalid trust key")
		}
		pubs = append(pubs, b)
	}
	if e := checkSet(read(filepath.Join(d, "python-envelopes.jsonl")), want, pubs); e != nil {
		panic(e)
	}
	var out bytes.Buffer
	en := json.NewEncoder(&out)
	for _, b := range want {
		en.Encode(sign(b, 0, 1))
	}
	if e := checkSet(out.Bytes(), want, pubs); e != nil {
		panic(e)
	}
	if e := os.WriteFile(filepath.Join(d, "go-envelopes.jsonl"), out.Bytes(), 0600); e != nil {
		panic(e)
	}
	// Verification policy unit controls on public test statements and keys only.
	count := 0
	bad := func(e envelope) {
		if verify(e, want[0], pubs, 2) == nil {
			panic("invalid test policy accepted")
		}
		count++
	}
	bad(sign(want[0], 0))
	bad(sign(want[0], 0, 0))
	bad(sign(want[0], 0, 2))
	bad(sign(want[1], 0, 1))
	x := sign(want[0], 0, 1)
	x.PayloadType = "application/json"
	bad(x)
	x = sign(want[0], 0, 1)
	x.Payload = base64.StdEncoding.EncodeToString(append(bytes.Clone(want[0]), ' '))
	bad(x)
	// Key IDs are hints, not the trust decision.
	x = sign(want[0], 0, 1)
	x.Signatures[0].KeyID = "untrusted-label"
	if verify(x, want[0], pubs, 2) != nil {
		panic("trusted actual key not counted")
	}
	all := lines(out.Bytes())
	if checkSet(bytes.Join(all[:len(all)-1], []byte{'\n'}), want, pubs) == nil {
		panic("missing statement accepted")
	}
	count++
	all[0], all[1] = all[1], all[0]
	if checkSet(bytes.Join(all, []byte{'\n'}), want, pubs) == nil {
		panic("reordered expected set accepted")
	}
	count++
	fmt.Printf("python_to_go=%d go_to_go=%d negative_controls=%d keyid_advisory=true public_test_only=true\n", len(want), len(want), count)
}
