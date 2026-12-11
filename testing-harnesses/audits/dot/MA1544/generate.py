from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go'
s=p.read_text()
a=s.index('type remoteStore struct {')
b=s.index('// remoteRetryable marks',a)
t=s[a:b]
t=t.replace('type remoteStore struct {','var ma1544URL, ma1544Range bool\n\ntype remoteStore struct {\n\tma1544Root, ma1544URLRoot string')
x='\tr.lru.next, r.lru.prev = &r.lru, &r.lru'
assert t.count(x)==1
t=t.replace(x,'''	if p := strings.Trim(cfg.Prefix, "/"); p != "" {
		r.ma1544Root = p + "/" + cfg.StoreID + "/"
	} else {
		r.ma1544Root = cfg.StoreID + "/"
	}
	r.ma1544URLRoot = strings.TrimRight(cfg.Endpoint, "/") + "/" + cfg.Bucket + "/" + r.ma1544Root
'''+x)
x='func (r *remoteStore) keyRoot() string {'
assert t.count(x)==1
t=t.replace(x,x+'''
	if ma1544URL {
		return r.ma1544Root
	}''')
x='func (r *remoteStore) objectURL(key, query string) string {'
assert t.count(x)==1
t=t.replace(x,x+'''
	if ma1544URL {
		if query == "" {
			return r.ma1544URLRoot + key
		}
		return r.ma1544URLRoot + key + "?" + query
	}''')
s=s[:a]+t+s[b:]
x='\thdr := map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", off, off+n-1)}'
assert s.count(x)==1
s=s.replace(x,'''	var rangeHeader string
	if ma1544Range {
		var buf [48]byte
		p := append(buf[:0], "bytes="...)
		p = strconv.AppendInt(p, off, 10)
		p = append(p, '-')
		p = strconv.AppendInt(p, off+n-1, 10)
		rangeHeader = string(p)
	} else {
		rangeHeader = fmt.Sprintf("bytes=%d-%d", off, off+n-1)
	}
	hdr := map[string]string{"Range": rangeHeader}''')
p.write_text(s)
