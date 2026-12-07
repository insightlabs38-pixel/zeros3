package ma374

import (
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
)

func decodeHexSHA256(s string) ([32]byte, error) {
	var out [32]byte
	if len(s) == hex.EncodedLen(len(out)) {
		if _, err := hex.Decode(out[:], []byte(s)); err != nil {
			return [32]byte{}, fmt.Errorf("invalid sha256 hex %q: %w", s, err)
		}
		return out, nil
	}
	// Decode wrong-length inputs too: a malformed nibble must retain its
	// original error precedence over the digest length check.
	b, err := hex.DecodeString(s)
	if err != nil {
		return out, fmt.Errorf("invalid sha256 hex %q: %w", s, err)
	}
	if len(b) != 32 {
		return out, fmt.Errorf("invalid sha256 hex length %q", s)
	}
	copy(out[:], b)
	return out, nil
}

func bundleManifestRefs(d snapshotDescriptorV1) ([]bundleManifestRef, error) {
	seen := make(map[string]string, len(d.Entries))
	for _, e := range d.Entries {
		if prev, ok := seen[e.ManifestUUID]; ok {
			if prev != e.ManifestSHA256 {
				return nil, bundleErr("snapshot references manifest %s with two different hashes", e.ManifestUUID)
			}
			continue
		}
		seen[e.ManifestUUID] = e.ManifestSHA256
	}
	refs := make([]bundleManifestRef, 0, len(seen))
	for id, h := range seen {
		sum, err := decodeHexSHA256(h)
		if err != nil {
			return nil, bundleErr("manifest %s: %v", id, err)
		}
		refs = append(refs, bundleManifestRef{uuid: id, sha: sum})
	}
	slices.SortFunc(refs, func(a, b bundleManifestRef) int { return strings.Compare(a.uuid, b.uuid) })
	return refs, nil
}

func bundleManifestRefsVariant(d snapshotDescriptorV1, mode int) ([]bundleManifestRef, error) {
	hint := MA374Hint(d.Entries, mode)
	seen := make(map[string]string, hint)
	guard := mode == 3 && hint < len(d.Entries)
	for i, e := range d.Entries {
		if prev, ok := seen[e.ManifestUUID]; ok {
			if prev != e.ManifestSHA256 {
				return nil, bundleErr("snapshot references manifest %s with two different hashes", e.ManifestUUID)
			}
			continue
		}
		if guard && len(seen) >= hint {
			grown := make(map[string]string, len(seen)+len(d.Entries)-i)
			for id, digest := range seen {
				grown[id] = digest
			}
			seen, guard = grown, false
		}
		seen[e.ManifestUUID] = e.ManifestSHA256
	}
	refs := make([]bundleManifestRef, 0, len(seen))
	for id, h := range seen {
		sum, err := decodeHexSHA256(h)
		if err != nil {
			return nil, bundleErr("manifest %s: %v", id, err)
		}
		refs = append(refs, bundleManifestRef{uuid: id, sha: sum})
	}
	slices.SortFunc(refs, func(a, b bundleManifestRef) int { return strings.Compare(a.uuid, b.uuid) })
	return refs, nil
}
