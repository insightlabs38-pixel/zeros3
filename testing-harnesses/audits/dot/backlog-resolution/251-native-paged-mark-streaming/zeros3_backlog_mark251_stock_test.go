package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

func (s *Store) analyzeManifest251Stock(uuid string, sha [32]byte, h *packHandles) *reachManifest {
	m := &reachManifest{}
	data, verified, rerr := s.loadManifestBytesV(uuid, sha, h)
	if rerr != nil {
		kind, detail := "invalid", rerr.Error()
		if os.IsNotExist(rerr) {
			kind, detail = "missing", "manifest file "+uuid+".json does not exist"
		} else if errors.Is(rerr, errChunkCorrupt) {
			kind, detail = "corrupt", "manifest record is corrupt: "+rerr.Error()
		}
		m.issues = append(m.issues, VerifyIssue{Kind: kind, Detail: detail})
		return m
	}
	m.loaded = true
	if verified {
		m.sha = sha // casReadH hashed these bytes
	} else {
		m.sha = sha256.Sum256(data)
	}
	bad := func(detail string) { m.issues = append(m.issues, VerifyIssue{Kind: "invalid", Detail: detail}) }

	var man manifestV1
	fast := false
	if isBinaryManifest(data) {
		// DF48: the binary rules of decodeBinaryManifest, reading the validated rows directly. DF104: no text
		// field is materialized; the object digest is the only one the scan keeps.
		var obj []byte
		var lost []graphRef
		bm, rows, err := expandManifest(data, false, false, &obj, s.listNodeStored(h), func(r *listRef, _ []byte, err error) {
			ref := graphRef{sum: r.sum, n: int64(r.n)}
			m.nodes = append(m.nodes, ref)
			if err != nil {
				lost = append(lost, ref)
				bad(fmt.Sprintf("chunk list node %x: %v", r.sum, err))
			}
		})
		if len(lost) > 0 {
			m.nodes = lost
			return m
		}
		if err != nil {
			m.nodes = nil
			bad("manifest binary does not parse: " + err.Error())
			return m
		}
		if obj != nil {
			var h [2 * sha256.Size]byte
			bm.ObjectSHA256 = string(hex.AppendEncode(h[:0], obj))
		}
		n := len(rows) / manifestBinChunk
		m.sums, m.ends = make([]byte, 32*n), make([]int64, n)
		var end int64
		for i := range n {
			row := rows[i*manifestBinChunk:]
			copy(m.sums[i*32:], row[:32])
			end += int64(binary.LittleEndian.Uint32(row[32:]))
			m.ends[i] = end
		}
		man, fast = bm, true
	} else if pre, post, sums, ends, ok := scanCanonicalChunks(data); ok {
		// Canonical chunk list (what json.Marshal writes): decode the chunk records
		// into binary and everything around them with encoding/json.
		spliced := make([]byte, 0, len(pre)+2+len(post))
		spliced = append(append(append(spliced, pre...), '[', ']'), post...)
		if json.Unmarshal(spliced, &man) == nil && len(man.Chunks) == 0 { // a second "chunks" member would refill it
			m.sums, m.ends, fast = sums, ends, true
		} else {
			man = manifestV1{}
		}
	}
	if !fast {
		if uerr := unmarshalManifest(data, &man); uerr != nil {
			format := "json"
			if isBinaryManifest(data) {
				format = "binary"
			}
			bad("manifest " + format + " does not parse: " + uerr.Error())
			return m
		}
	}
	m.total, m.objSHA = man.TotalLength, man.ObjectSHA256
	if man.ManifestFormatVersion != manifestFormatVersion || man.CDCFormatVersion != cdcFormatVersion || man.HashAlgorithm != "sha256" {
		bad("manifest declares an unsupported format/CDC/hash version")
		m.sums, m.ends = nil, nil
		return m
	}
	var sum int64
	if fast {
		if n := len(m.ends); n > 0 {
			sum = m.ends[n-1]
		}
	} else {
		valid := true
		m.sums, m.ends = make([]byte, 0, 32*len(man.Chunks)), make([]int64, 0, len(man.Chunks))
		for _, c := range man.Chunks {
			d, herr := decodeHexSHA256(c.SHA256)
			if herr != nil {
				bad("manifest chunk reference has malformed sha256: " + c.SHA256)
				valid = false
				continue
			}
			if c.Length < 0 {
				bad("manifest chunk reference has a negative length")
				valid = false
				continue
			}
			sum += c.Length
			m.sums, m.ends = append(m.sums, d[:]...), append(m.ends, sum)
		}
		if !valid {
			m.sums, m.ends = nil, nil
			return m
		}
	}
	if sum != man.TotalLength {
		bad(fmt.Sprintf("manifest chunk lengths sum to %d, want total_length %d", sum, man.TotalLength))
		m.sums, m.ends = nil, nil
		return m
	}
	m.ok = true
	return m
}
