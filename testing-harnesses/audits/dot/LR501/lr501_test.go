package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"
	"time"
)

// Token splicing is an experimental transport layer, not a new native
// manifest format. Its decoder is used only for internally generated tapes.
func lr501Splice(data []byte, table [][]byte) ([]byte, int) {
	var tape, body []byte
	matches := 0
	for start := 0; start < len(data); {
		which, at := -1, len(data)
		for j, w := range table {
			k := bytes.Index(data[start:], w)
			if k >= 0 && start+k < at {
				which, at = j, start+k
			}
		}
		if which < 0 {
			body = append(body, data[start:]...)
			break
		}
		tape = binary.AppendUvarint(tape, uint64(at-start))
		tape = binary.AppendUvarint(tape, uint64(which))
		body = append(body, data[start:at]...)
		matches++
		start = at + len(table[which])
	}
	out := binary.AppendUvarint(nil, uint64(matches))
	out = append(out, tape...)
	out = append(out, body...)
	return out, matches
}

func lr501Restore(data []byte, table [][]byte) []byte {
	n, k := binary.Uvarint(data)
	data = data[k:]
	type op struct{ skip, id int }
	tape := make([]op, n)
	for i := range tape {
		s, k := binary.Uvarint(data)
		data = data[k:]
		id, k := binary.Uvarint(data)
		data = data[k:]
		tape[i] = op{int(s), int(id)}
	}
	var complete []byte
	for _, x := range tape {
		complete = append(complete, data[:x.skip]...)
		complete = append(complete, table[x.id]...)
		data = data[x.skip:]
	}
	return append(complete, data...)
}

func lr501Manifest(i int, name string) manifestV1 {
	m := manifestV1{ManifestFormatVersion: manifestFormatVersion, CDCFormatVersion: cdcFormatVersion, HashAlgorithm: "sha256"}
	m.ManifestUUID = fmt.Sprintf("0190a3b2-0000-7000-8000-%012x", i)
	m.VersionID = m.ManifestUUID
	sum := sha256.Sum256([]byte(fmt.Sprintf("public-shadow-%s-%d", name, i)))
	m.ETag = fmt.Sprintf("%x", sum[:16])
	m.Chunks = []chunkRef{{SHA256: fmt.Sprintf("%x", sum), Length: 1000}}
	m.TotalLength = 1000
	m.ObjectSHA256 = m.Chunks[0].SHA256
	m.CreatedAt = time.Unix(1740000000+int64(i)*17, int64(i)).UTC()
	m.Metadata = nil
	ct := []string{"application/octet-stream", "text/plain", "application/x-zero-research-payload", "text/markdown"}
	m.ContentType = ct[i%len(ct)]
	switch name {
	case "repeated", "mixed":
		meta := map[string]string{
			"application-repository": []string{"example-compiler", "example-archive", "example-server", "example-toolkit"}[i%4],
			"distribution-channel":   []string{"production", "staging"}[i%2],
			"release-family":         fmt.Sprintf("release-%d", i%8),
			"source-provenance":      "checked-release-artifact",
			"tenant-retention-class": []string{"standard", "long-retention"}[i%2],
		}
		if name == "mixed" && i%3 != 0 {
			meta["distribution-channel"] = fmt.Sprintf("identifier-%x", sum[:6])
			meta["variable-record-note"] = strings.Repeat(fmt.Sprintf("unique-%x ", sum[8:16]), 1+i%2)
			meta["source-provenance"] = fmt.Sprintf("source-meta-%02d", i%64)
		}
		m.Metadata = sortedMetadataKV(meta)
	case "shifted":
		m.ContentType = "application/x-relocated-container"
		m.Metadata = sortedMetadataKV(map[string]string{"tenant-mode": "standalone-fixture", "request-window": fmt.Sprintf("unique-catalog-%x", sum[:9]), "change-generation": fmt.Sprintf("%d", i)})
	}
	return m
}

func lr501Table(train []manifestV1) [][]byte {
	freq := map[string]int{}
	for _, m := range train {
		seen := map[string]bool{}
		for _, x := range m.Metadata {
			seen[x.Key] = true
			seen[x.Value] = true
		}
		seen[m.ContentType] = true
		for x := range seen {
			if len(x) >= 5 {
				freq[x]++
			}
		}
	}
	type cand struct {
		s    string
		rank int
	}
	var cs []cand
	for w, n := range freq {
		if n >= 3 {
			cs = append(cs, cand{w, (len(w) - 2) * (n - 2)})
		}
	}
	sort.Slice(cs, func(i, j int) bool {
		if cs[i].rank == cs[j].rank {
			return cs[i].s < cs[j].s
		}
		return cs[i].rank > cs[j].rank
	})
	var table [][]byte
	for _, x := range cs[:min(24, len(cs))] {
		table = append(table, appendManifestString(nil, x.s))
	}
	return table
}

func TestLR501MetadataTokenAmortization(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	for _, name := range []string{"repeated", "mixed", "lean", "shifted"} {
		var train []manifestV1
		trainName := name
		if name == "shifted" {
			trainName = "repeated"
		}
		for i := 0; i < 256; i++ {
			train = append(train, lr501Manifest(i, trainName))
		}
		table := lr501Table(train)
		trainingCharge := int64(len(binary.AppendUvarint(nil, uint64(len(table)))))
		for _, x := range table {
			trainingCharge += int64(len(x))
		}
		for _, n := range []int{128, 512, 2048} {
			f := packRecHdr(s.packFormatV2()) + packIndexEntrySize
			shadow, independent := packFixedBytes+2*(trainingCharge+f), int64(packFixedBytes)
			cs := make([]compactCandidate, 0, n)
			src := map[[32]byte][]byte{}
			c := newPackCompressor()
			receipts, chosen := 0, 0
			start := time.Now()
			for i := range n {
				m := lr501Manifest(i+4096, name)
				raw, e := encodeCompactManifest(m)
				mustOK(t, e)
				d := sha256.Sum256(raw)
				if _, ok := src[d]; ok {
					t.Fatal("nonunique manifest")
				}
				src[d] = raw
				cs = append(cs, compactCandidate{sum: d, size: int64(len(raw))})
				v, ct := c.encode(raw)
				norm := len(v)
				_ = ct
				independent += int64(norm) + f
				encoded, matched := lr501Splice(raw, table)
				recovered := lr501Restore(encoded, table)
				if !bytes.Equal(raw, recovered) {
					t.Fatal("metadata splice changed canonical byte identity")
				}
				receipts++
				v, _ = c.encode(encoded)
				if matched != 0 && len(v)+1 < norm {
					shadow += int64(len(v)) + 1 + f
					chosen++
				} else {
					shadow += int64(norm) + f
				}
			}
			shadowTime := time.Since(start)
			read := func(k [32]byte) ([]byte, error) {
				b := src[k]
				if b == nil {
					return nil, errors.New("missing manifest")
				}
				return b, nil
			}
			start = time.Now()
			p, es, e := s.stagePack(tierHot, cs, read, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
			stockTime := time.Since(start)
			mustOK(t, e)
			proof, checked, e := verifyPackFile(p)
			mustOK(t, e)
			if len(checked) != len(es) {
				t.Fatal("unverified native pack")
			}
			mustOK(t, os.Remove(p))
			presets := 0
			for _, x := range checked {
				if x.codec == packCodecPreset {
					presets++
				}
			}
			t.Logf("LR501 name=%s n=%d roundtrips=%d tokens=%d copies=%d token_chosen=%d preset_records=%d no_preset=%d stock_pack=%d shadow=%d shadow_netstock=%d stock_ns=%d shadow_ns=%d",
				name, n, receipts, len(table), 2*(trainingCharge+f), chosen, presets, independent, proof.size, shadow, proof.size-shadow, stockTime.Nanoseconds(), shadowTime.Nanoseconds())
		}
	}
}
