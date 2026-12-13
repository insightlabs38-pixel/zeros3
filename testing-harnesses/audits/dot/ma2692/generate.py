from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
x='if _, err := parseBundleManifestPlan(uuid, data, ref.sha, &plan); err != nil {'
assert s.count(x)==1
s=s.replace(x,'if err := appendBundleManifestRows(uuid, data, ref.sha, &plan); err != nil {')
anchor=s.index('func appendManifestChunks(')
s=s[:anchor]+'''// appendBundleManifestRows consumes validated raw digest rows from binary
// manifests instead of allocating their intermediate hex-string references.
func appendBundleManifestRows(uuid string, data []byte, want [32]byte, plan *[]bundleChunkDesc) error {
	if !isBinaryManifest(data) {
		_, err := parseBundleManifestPlan(uuid, data, want, plan)
		return err
	}
	if sha256.Sum256(data) != want {
		return bundleErr("manifest %s does not match its recorded sha256", uuid)
	}
	m, rows, err := decodeBinaryManifestRows(data, false)
	if err != nil {
		return bundleErr("manifest %s is malformed: %v", uuid, err)
	}
	if m.ManifestUUID != uuid {
		return bundleErr("manifest record %s contains manifest %s", uuid, m.ManifestUUID)
	}
	// Both binary encodings have fixed version/algorithm values and the
	// shared decoder checked every row's length and the aggregate size.
	if len(rows)/manifestBinChunk > maxBundleChunkOccurrences-len(*plan) {
		return bundleErr("snapshot references more than %d chunk occurrences", maxBundleChunkOccurrences)
	}
	p := *plan
	for at:=0; at<len(rows); at+=manifestBinChunk {
		row := rows[at:at+manifestBinChunk]
		p = append(p, bundleChunkDesc{sha: [32]byte(row[:sha256.Size]), length: binary.LittleEndian.Uint32(row[sha256.Size:])})
	}
	*plan = p
	return nil
}

'''+s[anchor:]
Path(sys.argv[2]).write_text(s)
