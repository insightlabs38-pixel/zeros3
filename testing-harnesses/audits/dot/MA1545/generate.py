from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go'
s=p.read_text()
a=s.index('type remoteStore struct {')
b=s.index('// remoteRetryable marks',a)
t=s[a:b].replace('type remoteStore struct {','''type remoteStore struct {
	// Derived from the immutable config of this client. RemoteInit
	// replaces the client when its endpoint or prefix changes.
	objectRoot, keyPrefix string''')
x='\tr.lru.next, r.lru.prev = &r.lru, &r.lru'
assert t.count(x)==1
t=t.replace(x,'''	if p := strings.Trim(cfg.Prefix, "/"); p != "" {
		r.keyPrefix = p + "/" + cfg.StoreID + "/"
	} else {
		r.keyPrefix = cfg.StoreID + "/"
	}
	r.objectRoot = strings.TrimRight(cfg.Endpoint, "/") + "/" + cfg.Bucket + "/" + r.keyPrefix
'''+x)
a0=t.index('func (r *remoteStore) keyRoot() string {')
t=t[:a0]+'''func (r *remoteStore) keyRoot() string { return r.keyPrefix }

func (r *remoteStore) fullKey(key string) string { return r.keyRoot() + key }

func (r *remoteStore) objectURL(key, query string) string {
	if query == "" {
		return r.objectRoot + key
	}
	return r.objectRoot + key + "?" + query
}

'''
s=s[:a]+t+s[b:]
x='\thdr := map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", off, off+n-1)}'
assert s.count(x)==1
s=s.replace(x,'''	var span [48]byte // "bytes=", two nonnegative int64 offsets, and '-'.
	p := append(span[:0], "bytes="...)
	p = strconv.AppendInt(p, off, 10)
	p = append(p, '-')
	p = strconv.AppendInt(p, off+n-1, 10)
	hdr := map[string]string{"Range": string(p)}''')
p.write_text(s)
