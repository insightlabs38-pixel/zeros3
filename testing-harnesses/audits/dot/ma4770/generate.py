from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
for name,nextname in (("signAndDoLimit","// DF124:"),("signAndDoBody","// signAndDoOnce sends")):
 a=s.index("func (cfg syncClientConfig) "+name+"(")
 z=s.index(nextname,a)
 t=s[a:z]
 old="safe := peerReplaySafe(method, path)"
 assert t.count(old)==1
 t=t.replace(old,old+"\n var memoMA4770 string")
 old="body, headers, safe)"
 assert t.count(old)==1
 t=t.replace(old,"body, headers, safe, &memoMA4770)")
 s=s[:a]+t+s[z:]
a=s.index("func (cfg syncClientConfig) signAndDoOnce(")
z=s.index("\n// discoverZeroS3Sync",a)
t=s[a:z]
old="headers map[string]string, safe bool)"
assert t.count(old)==1
t=t.replace(old,"headers map[string]string, safe bool, memoMA4770 *string)")
old='''payloadHash := sha256.Sum256(body)
	if err := signSigV4Request(req, cfg.Creds, cfg.Region, hex.EncodeToString(payloadHash[:]), time.Now()); err != nil {'''
assert t.count(old)==1
t=t.replace(old,'''digestMA4770 := ""
    if peerHashMemoMA4770 { digestMA4770 = *memoMA4770 }
    if digestMA4770 == "" {
      hash:=sha256.Sum256(body)
      digestMA4770=hex.EncodeToString(hash[:])
      peerHashWorkMA4770.Add(int64(len(body)))
      if peerHashMemoMA4770 {*memoMA4770=digestMA4770}
    }
	if err := signSigV4Request(req, cfg.Creds, cfg.Region, digestMA4770, time.Now()); err != nil {''')
Path(sys.argv[2]).write_text(s[:a]+t+s[z:]+"\nvar peerHashMemoMA4770 bool\nvar peerHashWorkMA4770 atomic.Int64\n")
