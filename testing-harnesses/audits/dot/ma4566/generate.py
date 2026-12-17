from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func fetchRepairManifest(')
z=s.index('\n// repairConfig',i)
f=s[i:z]
old='''	body, err := io.ReadAll(io.LimitReader(resp.Body, maxManifestBin+1))
	if err != nil {
		return nil, fmt.Errorf("repair: reading peer manifest response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("repair: peer manifest fetch failed: status %d: %s", resp.StatusCode, body[:min(len(body), 512)])
	}
	if len(body) > maxManifestBin {
		return nil, fmt.Errorf("repair: peer response for manifest %s exceeds the maximum manifest size -- rejected before publication", uuid)
	}'''
new='''	if resp.StatusCode != http.StatusOK {
		prefix, err := io.ReadAll(io.LimitReader(resp.Body, 512))
		if err != nil {
			return nil, fmt.Errorf("repair: reading peer manifest response: %w", err)
		}
		return nil, fmt.Errorf("repair: peer manifest fetch failed: status %d: %s", resp.StatusCode, prefix)
	}
	// Short, declared replies can fill one slice. A large advertisement
	// must not reserve a full manifest before the peer sends the bytes.
	framed := *resp
	if framed.ContentLength > 1<<20 && framed.ContentLength <= maxManifestBin {
		framed.ContentLength = -1
	}
	body, err := readPeerBody(&framed, maxManifestBin)
	if errors.Is(err, errPeerResponseTooLarge) {
		return nil, fmt.Errorf("repair: peer response for manifest %s exceeds the maximum manifest size -- rejected before publication", uuid)
	}
	if err != nil {
		return nil, fmt.Errorf("repair: reading peer manifest response: %w", err)
	}'''
assert f.count(old)==1
b.write_text(s[:i]+f.replace(old,new)+s[z:])
