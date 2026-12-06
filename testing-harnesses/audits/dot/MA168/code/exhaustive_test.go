package main

import (
	"bytes"
    "crypto/sha256"
	"encoding/hex"
    "encoding/binary"
	"encoding/json"
	"math/rand"
	"testing"
)

func encodePartExhaustive168(p journalUploadPartPayload, allowTable bool) ([]byte, byte, bool) {
	if p.Pages != "" || len(p.Chunks) == 0 || len(p.Chunks) > journalPartMaxRefs || p.Size < 0 {
		return nil, 0, false
	}
	// The legacy JSON bound is still enforced. The header uses the old
	// marshaler; canonical lower-hex rows need no escaping or extra fields.
	n := len(p.Chunks)
	header := p
	header.Chunks = nil
	head, e := json.Marshal(header)
	if e != nil || len(head) > maxJournalPayload {
		return nil, 0, false
	}
	legacy := len(head) - len("null") + 2 + n - 1
	var local [256]partRef168
	refs := local[:0]
	if n > len(local) {
		refs = make([]partRef168, 0, n)
	}
	var total int64
	denseSize := 0
	for _, c := range p.Chunks {
		if len(c.SHA256) != 64 || c.Length < 1 || c.Length > cdcMaxChunkSize {
			return nil, 0, false
		}
		r := partRef168{length: uint32(c.Length)}
		for i := range r.digest {
			hi, lo := servedHexVal[c.SHA256[2*i]], servedHexVal[c.SHA256[2*i+1]]
			if hi > 15 || lo > 15 {
				return nil, 0, false
			}
			r.digest[i] = hi<<4 | lo
		}
		refs = append(refs, r)
		total += c.Length
		denseSize += sha256.Size + partVarLen168(uint64(r.length))
		legacy += len(`{"sha256":"`) + 64 + len(`","length":`) + partDigits168(r.length) + 1
	}
	if total != p.Size || legacy > maxJournalPayload {
		return nil, 0, false
	}
	kind := byte(0)
	size := denseSize
	var unique []partRef168
	var ord []uint32
	if allowTable && n <= 8192 {
		ids := make(map[partRef168]uint32, n)
		ord = make([]uint32, n)
		tableSize := 0
		for i, r := range refs {
			v, ok := ids[r]
			if !ok {
				v = uint32(len(unique))
				ids[r] = v
				unique = append(unique, r)
				tableSize += sha256.Size + partVarLen168(uint64(r.length))
			}
			ord[i] = v
			tableSize += partVarLen168(uint64(v))
		}
		tableSize += partVarLen168(uint64(len(unique)))
		if tableSize < denseSize {
			kind, size = 1, tableSize
		}
	}
	want := len(partRefsMagic168) + 1 + partVarLen168(uint64(len(head))) + len(head) + partVarLen168(uint64(n)) + size
	if want >= legacy || want > maxJournalPayload {
		return nil, 0, false
	}
	out := make([]byte, 0, want)
	out = append(out, partRefsMagic168...)
	out = append(out, kind)
	out = binary.AppendUvarint(out, uint64(len(head)))
	out = append(out, head...)
	out = binary.AppendUvarint(out, uint64(n))
	if kind == 0 {
		for _, r := range refs {
			out = appendPartRef168(out, r)
		}
	} else {
		out = binary.AppendUvarint(out, uint64(len(unique)))
		for _, r := range unique {
			out = appendPartRef168(out, r)
		}
		for _, i := range ord {
			out = binary.AppendUvarint(out, uint64(i))
		}
	}
	return out, kind, true
}

func TestMA168ScreenIsByteExact(t *testing.T) {
	rng := rand.New(rand.NewSource(5871))
	for row := range 480 {
		n := rng.Intn(640) + 1
		p := journalUploadPartPayload{UploadID: "synthetic recipe", PartNumber: row%10 + 1}
		for j := range n {
			if j > 0 && row%4 != 0 && rng.Intn(13) == 0 {
				r := p.Chunks[rng.Intn(j)]
				p.Chunks = append(p.Chunks, r)
				p.Size += r.Length
				continue
			}
			var dig [32]byte
			_, _ = rng.Read(dig[:])
			size := int64(rng.Intn(cdcMaxChunkSize) + 1)
			p.Chunks = append(p.Chunks, chunkRef{SHA256: hex.EncodeToString(dig[:]), Length: size})
			p.Size += size
		}
		a, ka, oka := encodePartExhaustive168(p, true)
		b, kb, okb := encodePart168(p, true)
		if oka != okb || ka != kb || !bytes.Equal(a, b) {
			t.Fatalf("size screen changed encoded recipe %d", row)
		}
	}
}
