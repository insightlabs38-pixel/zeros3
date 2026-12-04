package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	json2 "encoding/json/v2"
)

type lr18Manifest struct {
	id   string
	raw  []byte
	want [32]byte
}

func lr18JSONRules(m manifestV1, id string) error {
	if m.ManifestFormatVersion != manifestFormatVersion || m.CDCFormatVersion != cdcFormatVersion || m.HashAlgorithm != "sha256" {
		return bundleErr("manifest %s declares an unsupported format/CDC/hash version", id)
	}
	if m.ManifestUUID != id {
		return bundleErr("manifest record %s contains manifest %s", id, m.ManifestUUID)
	}
	return nil
}
func lr18Stock(out []bundleChunkDesc, v lr18Manifest) ([]bundleChunkDesc, error) {
	m, e := parseBundleManifest(v.id, v.raw, v.want)
	if e != nil {
		return nil, e
	}
	return appendManifestChunks(out, m)
}

// The exact canonical check is stronger than a substring heuristic: after
// substituting an empty array, typed remarshal must reproduce all other bytes.
// JSON documents outside that canonical profile use the native parser.
func lr18Canonical(out []bundleChunkDesc, v lr18Manifest) ([]bundleChunkDesc, bool, error) {
	pre, post, sums, ends, ok := scanCanonicalChunks(v.raw)
	if !ok {
		return nil, false, nil
	}
	splice := make([]byte, 0, len(pre)+2+len(post))
	splice = append(append(append(splice, pre...), '[', ']'), post...)
	var m manifestV1
	if e := json.Unmarshal(splice, &m); e != nil {
		return nil, false, nil
	}
	canonical, e := json.Marshal(m)
	if e != nil || !bytes.Equal(canonical, splice) {
		return nil, false, nil
	}
	if e = lr18JSONRules(m, v.id); e != nil {
		return nil, true, e
	}
	if len(out)+len(ends) > maxBundleChunkOccurrences {
		return nil, true, bundleErr("snapshot references more than %d chunk occurrences", maxBundleChunkOccurrences)
	}
	var last int64
	for i, end := range ends {
		length := end - last
		if length < 1 || length > cdcMaxChunkSize {
			return nil, true, bundleErr("manifest %s: chunk length %d is outside CDC bounds", v.id, length)
		}
		out = append(out, bundleChunkDesc{sha: [32]byte(sums[32*i : 32*i+32]), length: uint32(length)})
		last = end
	}
	if last != m.TotalLength {
		return nil, true, bundleErr("manifest %s: chunk lengths sum to %d, want total_length %d", v.id, last, m.TotalLength)
	}
	return out, true, nil
}
func lr18Plan(out []bundleChunkDesc, v lr18Manifest, arm string) ([]bundleChunkDesc, bool, error) {
	bin := bytes.HasPrefix(v.raw, []byte(manifestBinMagic))
	if arm == "stock" || bin && arm != "binary-view" || !bin && arm == "binary-view" {
		x, e := lr18Stock(out, v)
		return x, false, e
	}
	if sha256.Sum256(v.raw) != v.want {
		return nil, false, bundleErr("manifest %s does not match its recorded sha256", v.id)
	}
	switch arm {
	case "canonical":
		if x, hit, e := lr18Canonical(out, v); hit || e != nil {
			return x, hit, e
		}
		x, e := lr18Stock(out, v)
		return x, false, e
	case "binary-view":
		m, rows, e := lr18BinaryView(v.raw)
		if e != nil {
			return nil, true, bundleErr("manifest %s is malformed: %v", v.id, e)
		}
		if e = lr18JSONRules(m, v.id); e != nil {
			return nil, true, e
		}
		if len(out)+len(rows)/manifestBinChunk > maxBundleChunkOccurrences {
			return nil, true, bundleErr("snapshot references more than %d chunk occurrences", maxBundleChunkOccurrences)
		}
		for i := 0; i < len(rows); i += manifestBinChunk {
			r := rows[i : i+manifestBinChunk]
			out = append(out, bundleChunkDesc{sha: [32]byte(r[:32]), length: binary.LittleEndian.Uint32(r[32:])})
		}
		return out, true, nil
	}
	var m manifestV1
	var e error
	switch arm {
	case "json-v2-default":
		e = json2.Unmarshal(v.raw, &m)
	case "json-v2-compat":
		e = json2.Unmarshal(v.raw, &m, json.DefaultOptionsV1())
	default:
		e = json.Unmarshal(v.raw, &m)
	}
	if e != nil {
		return nil, true, bundleErr("manifest %s is malformed: %v", v.id, e)
	}
	if e = lr18JSONRules(m, v.id); e != nil {
		return nil, true, e
	}
	var total int64
	for _, c := range m.Chunks {
		if _, e = decodeHexSHA256(c.SHA256); e != nil {
			return nil, true, bundleErr("manifest %s: chunk reference %q is malformed", v.id, c.SHA256)
		}
		if c.Length < 1 || c.Length > cdcMaxChunkSize {
			return nil, true, bundleErr("manifest %s: chunk length %d is outside CDC bounds", v.id, c.Length)
		}
		total += c.Length
	}
	if total != m.TotalLength {
		return nil, true, bundleErr("manifest %s: chunk lengths sum to %d, want total_length %d", v.id, total, m.TotalLength)
	}
	x, e := appendManifestChunks(out, m)
	return x, true, e
}
