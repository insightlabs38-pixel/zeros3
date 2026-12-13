from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def change(t,a,b,n=1):
    assert t.count(a)==n,(a,t.count(a))
    return t.replace(a,b)
a=s.index('func parseBundleManifest(')
b=s.index('\n}\n',a)+3
oldparse=s[a:b]
a2=s.index('func readBundleManifests(')
b2=s.index('// readBundle fully parses',a2)
oldreader=s[a2:b2]
Path(sys.argv[3]).write_text('package main\nimport("crypto/sha256";"encoding/binary";"io";"slices";"strings")\n'
    +oldparse.replace('func parseBundleManifest(', 'func ma2683StockParse(')
    +oldreader.replace('func readBundleManifests(', 'func ma2683StockRead(').replace('parseBundleManifest(', 'ma2683StockParse('))
p=change(oldparse,'''func parseBundleManifest(uuid string, data []byte, want [32]byte) (manifestV1, error) {
	var m manifestV1''','''func parseBundleManifest(uuid string, data []byte, want [32]byte) (manifestV1, error) {
	return parseBundleManifestPlan(uuid, data, want, nil)
}

// When a reader needs a chunk plan, retain each digest from validation
// instead of decoding the same hex string again in a second pass.
func parseBundleManifestPlan(uuid string, data []byte, want [32]byte, plan *[]bundleChunkDesc) (manifestV1, error) {
	var m manifestV1''')
p=change(p,'''	var sum int64
	for _, c := range m.Chunks {
		if _, err := decodeHexSHA256(c.SHA256); err != nil {''','''	var sum int64
	var projected []bundleChunkDesc
	fits := plan != nil && len(m.Chunks) <= maxBundleChunkOccurrences-len(*plan)
	if fits {
		projected = *plan
	}
	for _, c := range m.Chunks {
		digest, err := decodeHexSHA256(c.SHA256)
		if err != nil {''')
p=change(p,'		sum += c.Length','''		sum += c.Length
		if fits {
			projected = append(projected, bundleChunkDesc{sha: digest, length: uint32(c.Length)})
		}''')
p=change(p,'	return m, nil','''	if plan != nil {
		if !fits {
			return m, bundleErr("snapshot references more than %d chunk occurrences", maxBundleChunkOccurrences)
		}
		*plan = projected
	}
	return m, nil''')
q=change(oldreader,'emit func(uuid string, data []byte) error','emit func(uuid string, data []byte, verifiedSHA [32]byte) error')
q=change(q,'''		m, err := parseBundleManifest(uuid, data, ref.sha)
		if err != nil {
			return nil, err
		}
		if plan, err = appendManifestChunks(plan, m); err != nil {''','''		if _, err := parseBundleManifestPlan(uuid, data, ref.sha, &plan); err != nil {''')
q=change(q,'if err := emit(uuid, data); err != nil {','if err := emit(uuid, data, ref.sha); err != nil {')
s=s[:a]+p+s[b:a2]+q+s[b2:]
s=change(s,'manifest   func(uuid string, data []byte) error','manifest   func(uuid string, data []byte, verifiedSHA [32]byte) error')
s=change(s,'manifest     func(uuid string, data []byte) error','manifest     func(uuid string, data []byte, verifiedSHA [32]byte) error')
lo=s.index('func (im *bundleImporter) manifest(')
hi=s.index('func (im *bundleImporter) record(',lo)
m=s[lo:hi]
m=change(m,'manifest(uuid string, data []byte) error','manifest(uuid string, data []byte, sum [32]byte) error')
m=change(m,'\n\tsum := sha256.Sum256(data)','')
s=s[:lo]+m+s[hi:]
Path(sys.argv[2]).write_text(s)
