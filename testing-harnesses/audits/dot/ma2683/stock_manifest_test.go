package main

import (
	"crypto/sha256"
	"encoding/binary"
	"io"
	"slices"
	"strings"
)

func ma2683StockParse(uuid string, data []byte, want [32]byte) (manifestV1, error) {
	var m manifestV1
	if sha256.Sum256(data) != want {
		return m, bundleErr("manifest %s does not match its recorded sha256", uuid)
	}
	if err := unmarshalManifest(data, &m); err != nil {
		return m, bundleErr("manifest %s is malformed: %v", uuid, err)
	}
	if m.ManifestFormatVersion != manifestFormatVersion || m.CDCFormatVersion != cdcFormatVersion || m.HashAlgorithm != "sha256" {
		return m, bundleErr("manifest %s declares an unsupported format/CDC/hash version", uuid)
	}
	if m.ManifestUUID != uuid {
		return m, bundleErr("manifest record %s contains manifest %s", uuid, m.ManifestUUID)
	}
	var sum int64
	for _, c := range m.Chunks {
		if _, err := decodeHexSHA256(c.SHA256); err != nil {
			return m, bundleErr("manifest %s: chunk reference %q is malformed", uuid, c.SHA256)
		}
		if c.Length < 1 || c.Length > cdcMaxChunkSize {
			return m, bundleErr("manifest %s: chunk length %d is outside CDC bounds", uuid, c.Length)
		}
		sum += c.Length
	}
	if sum != m.TotalLength {
		return m, bundleErr("manifest %s: chunk lengths sum to %d, want total_length %d", uuid, sum, m.TotalLength)
	}
	return m, nil
}
func ma2683StockRead(hr io.Reader, refs []bundleManifestRef, emit func(uuid string, data []byte) error) ([]bundleChunkDesc, error) {
	var plan []bundleChunkDesc
	rec := make([]byte, bundleManifestHdr)
	for i, ref := range refs {
		if err := bundleReadFull(hr, rec, "manifest record"); err != nil {
			return nil, err
		}
		uuid := string(rec[:36])
		if !validSnapshotUUID(uuid) {
			return nil, bundleErr("manifest record %d has a malformed UUID", i)
		}
		if uuid != ref.uuid {
			if i > 0 && uuid == refs[i-1].uuid {
				return nil, bundleErr("duplicate manifest record %s", uuid)
			}
			if _, ok := slices.BinarySearchFunc(refs, uuid, func(r bundleManifestRef, id string) int { return strings.Compare(r.uuid, id) }); !ok {
				return nil, bundleErr("manifest %s is not referenced by the snapshot", uuid)
			}
			return nil, bundleErr("manifest %s is out of order or %s is missing", uuid, ref.uuid)
		}
		if [32]byte(rec[36:68]) != ref.sha {
			return nil, bundleErr("manifest %s declares a hash that conflicts with the snapshot", uuid)
		}
		n := binary.BigEndian.Uint32(rec[68:])
		if n == 0 || n > maxBundleManifest {
			return nil, bundleErr("manifest %s length %d is out of bounds", uuid, n)
		}
		data, err := bundleReadN(hr, int(n), "manifest "+uuid)
		if err != nil {
			return nil, err
		}
		m, err := ma2683StockParse(uuid, data, ref.sha)
		if err != nil {
			return nil, err
		}
		if plan, err = appendManifestChunks(plan, m); err != nil {
			return nil, err
		}
		if emit != nil {
			if err := emit(uuid, data); err != nil {
				return nil, err
			}
		}
	}
	return plan, nil
}
