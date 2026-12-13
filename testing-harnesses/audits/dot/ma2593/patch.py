from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def once(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
a=s.index('func (srv *Server) handleSyncDescribeObject')
b=s.index('// rootRef identifies',a)
t=s[a:b]
old="""chunks := make([]syncChunkDescriptor, len(man.Chunks))
	for i, c := range man.Chunks {
		chunks[i] = syncChunkDescriptor{SHA256: c.SHA256, Length: c.Length}
	}"""
assert old in t
t=t.replace(old,"""// Identity and authority-hint callers never consume the full chunk list.
	// Omit only when requested; existing clients still see the full descriptor.
	var chunks []syncChunkDescriptor
	if r.URL.Query().Get("identity-only") != "1" {
		chunks = make([]syncChunkDescriptor, len(man.Chunks))
		for i, c := range man.Chunks {
			chunks[i] = syncChunkDescriptor{SHA256: c.SHA256, Length: c.Length}
		}
	}""")
s=s[:a]+t+s[b:]
once('d, err := requestSyncDescriptor(cfg, false, false, "")','d, err := requestSyncIdentityDescriptor(cfg, false, false)')
once('dst, err := requestSyncDescriptor(p.cfg.Dest, true, p.cfg.AuthorityBaseKey == p.cfg.Dest.Key, "")','dst, err := requestSyncIdentityDescriptor(p.cfg.Dest, true, p.cfg.AuthorityBaseKey == p.cfg.Dest.Key)')
once('hint, err := requestSyncDescriptor(base, true, true, "")','hint, err := requestSyncIdentityDescriptor(base, true, true)')
once('''func requestSyncDescriptorContext(ctx context.Context, cfg syncClientConfig, components, bases bool, version string) (syncObjectDescriptor, error) {
	q := url.Values{"bucket": {cfg.Bucket}, "key": {cfg.Key}}''','''func requestSyncDescriptorContext(ctx context.Context, cfg syncClientConfig, components, bases bool, version string) (syncObjectDescriptor, error) {
	return requestSyncDescriptorView(ctx, cfg, components, bases, version, false)
}

func requestSyncIdentityDescriptor(cfg syncClientConfig, components, bases bool) (syncObjectDescriptor, error) {
	// Old peers may ignore the query flag and reply with the full list.
	// The ordinary decoder accepts either response.
	return requestSyncDescriptorView(context.Background(), cfg, components, bases, "", true)
}

func requestSyncDescriptorView(ctx context.Context, cfg syncClientConfig, components, bases bool, version string, identityOnly bool) (syncObjectDescriptor, error) {
	q := url.Values{"bucket": {cfg.Bucket}, "key": {cfg.Key}}
	if identityOnly {
		q.Set("identity-only", "1")
	}''')
Path(sys.argv[2]).write_text(s)
