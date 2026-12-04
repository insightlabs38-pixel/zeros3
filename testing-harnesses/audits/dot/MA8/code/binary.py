from pathlib import Path
p=Path("zeros3.go");s=p.read_text()
start=s.index("func decodeBinaryManifest(data []byte)")
tail=s.index("\n\tif flags&1 == 0 {",start)
end=s.index("\nfunc unmarshalManifest",tail)
a=s[start:tail].replace("func decodeBinaryManifest(data []byte) (manifestV1, error) {",
 "func scanBinaryManifest(data []byte) (manifestV1, []byte, bool, error) {")
a=a.replace("return m, errors.New(", "return m, nil, false, errors.New(").replace("return m, r.err","return m, nil, false, r.err")
orig=s[tail:end].replace("if flags&1 == 0 {","if chunks {")
s=s[:start]+a+'''
	return m, rows, flags&1 == 0, nil
}

func decodeBinaryManifest(data []byte) (manifestV1, error) {
	m, rows, chunks, err := scanBinaryManifest(data)
	if err != nil {
		return m, err
	}
	n := len(rows) / manifestBinChunk'''+orig+s[end:]
mark='func parseServedManifest(data []byte, id string, sha [32]byte) (*servedManifest, error) {'
assert s.count(mark)==1
s=s.replace(mark,mark+'''
	if bytes.HasPrefix(data, []byte(manifestBinMagic)) {
		man, rows, _, err := scanBinaryManifest(data)
		if err != nil {
			return nil, fmt.Errorf("manifest %s is corrupt: %w", id, err)
		}
		n := len(rows) / manifestBinChunk
		sm := &servedManifest{man: man, sha: sha, sums: make([]byte, 32*n), ends: make([]int64, n)}
		var total int64
		for i := range sm.ends {
			row := rows[i*manifestBinChunk:]
			length := int64(binary.LittleEndian.Uint32(row[32:]))
			if length == 0 || length > cdcMaxChunkSize {
				return nil, fmt.Errorf("manifest %s is corrupt: %w", id, errors.New("manifest binary: invalid chunk length"))
			}
			total += length // globally bounded by maxManifestBin and cdcMaxChunkSize
			copy(sm.sums[32*i:32*i+32], row[:32])
			sm.ends[i] = total
		}
		if total != man.TotalLength {
			return nil, fmt.Errorf("manifest %s is corrupt: %w", id, errors.New("manifest binary: chunk lengths disagree with total"))
		}
		sm.charge()
		return sm, nil
	}''')
p.write_text(s)
