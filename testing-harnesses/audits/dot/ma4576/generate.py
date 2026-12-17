from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func fetchRepairManifest(')
z=s.index('\n// repairConfig',i)
f=s[i:z]
needle='	body, err := io.ReadAll(io.LimitReader(resp.Body, maxManifestBin+1))'
new='''	var body []byte
	// Only a bounded successful length gets the single-slice read. A
	// short, chunked or large response keeps the original reader.
	if resp.StatusCode == http.StatusOK && resp.ContentLength >= 32<<10 && resp.ContentLength <= 1<<20 {
		body, err = readPeerBody(resp, maxManifestBin)
	} else {
		body, err = io.ReadAll(io.LimitReader(resp.Body, maxManifestBin+1))
	}
	if errors.Is(err, errPeerResponseTooLarge) {
		return nil, fmt.Errorf("repair: peer response for manifest %s exceeds the maximum manifest size -- rejected before publication", uuid)
	}'''
assert f.count(needle)==1
b.write_text(s[:i]+f.replace(needle,new)+s[z:])
