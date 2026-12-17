"""Preserve SigV4 per-attempt signing; memoize only the immutable body digest."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
for name,nextname in (("signAndDoLimit","// DF124:"),("signAndDoBody","// signAndDoOnce sends")):
 a=s.index("func (cfg syncClientConfig) "+name+"(")
 z=s.index(nextname,a)
 t=s[a:z]
 old="safe := peerReplaySafe(method, path)"
 assert t.count(old)==1
 t=t.replace(old,old+"\n var bodyDigest string // callers keep body immutable through transport release")
 old="body, headers, safe)"
 assert t.count(old)==1
 t=t.replace(old,"body, headers, safe, &bodyDigest)")
 s=s[:a]+t+s[z:]
a=s.index("func (cfg syncClientConfig) signAndDoOnce(")
z=s.index("\n// discoverZeroS3Sync",a)
t=s[a:z]
old="headers map[string]string, safe bool)"
assert t.count(old)==1
t=t.replace(old,"headers map[string]string, safe bool, bodyDigest *string)")
old='''payloadHash := sha256.Sum256(body)
	if err := signSigV4Request(req, cfg.Creds, cfg.Region, hex.EncodeToString(payloadHash[:]), time.Now()); err != nil {'''
assert t.count(old)==1
t=t.replace(old,'''// Repeating the same body does not require hashing it again. The
    // time, canonical request and signature are computed on every attempt.
    if *bodyDigest=="" {
        sum:=sha256.Sum256(body)
        *bodyDigest=hex.EncodeToString(sum[:])
    }
	if err := signSigV4Request(req, cfg.Creds, cfg.Region, *bodyDigest, time.Now()); err != nil {''')
Path(sys.argv[2]).write_text(s[:a]+t+s[z:])
