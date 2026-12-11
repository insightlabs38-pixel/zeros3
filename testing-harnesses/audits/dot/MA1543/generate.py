from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (r *remoteStore) keyRoot()')
b=s.index('// remoteRetryable marks',a)
p=Path(__file__).resolve().parent/'src'/'remote_url.go'
p.write_text('package requestshape\nimport "strings"\n\ntype remoteConfig struct {Endpoint,Bucket,Prefix,StoreID string}\ntype remoteStore struct{ cfg remoteConfig }\n'+s[a:b])
