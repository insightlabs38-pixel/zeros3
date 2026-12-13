from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def one(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
def part(left,right,a,b):
 global s
 i=s.index(left)
 j=s.index(right,i)
 m=s[i:j]
 assert m.count(a)==1,(a,m.count(a))
 s=s[:i]+m.replace(a,b)+s[j:]
one('type syncDiscoveryResponse struct {','type syncDiscoveryResponse struct {\n\tNativeIdentityBatch bool `json:"native_identity_batch,omitempty"`')
one('type nativeBatchObject struct {','type nativeBatchObject struct {\n\tIdentityOnly bool `json:"identity_only,omitempty"`')
one('type syncObjectDescriptor struct {','type syncObjectDescriptor struct {\n\tNativeIdentityOnly bool `json:"native_identity_only,omitempty"`')
one('	d.NativeStream = true','	d.NativeStream = true\n\td.NativeIdentityBatch = true')
part('case nativeBatchDescribe:','case nativeBatchNegotiate:','			var captured nativeBatchWriter','''			if item.IdentityOnly {
				query.Set("native-identity-only", "1")
			}
			var captured nativeBatchWriter''')
part('func (srv *Server) handleSyncDescribeObject','// rootRef identifies','''	var chunks []syncChunkDescriptor
	if r.URL.Query().Get("identity-only") != "1" {''','''	projectBatch := r.URL.Query().Get("native-identity-only") == "1"
	var chunks []syncChunkDescriptor
	if r.URL.Query().Get("identity-only") != "1" && !projectBatch {''')
part('func (srv *Server) handleSyncDescribeObject','// rootRef identifies','		Metadata: metadata, Chunks: chunks,','		Metadata: metadata, Chunks: chunks, NativeIdentityOnly: projectBatch,')
part('func nativeObjectDescription(', '// replicateNativeNamespace','	var bytes int64','''	if desc.NativeIdentityOnly {
		if !requested.IdentityOnly || desc.Chunks != nil || desc.Size < 0 {
			return desc, errors.New("native identity descriptor does not match the requested projection")
		}
		return desc, nil
	}
	var bytes int64''')
part('func planNativeReplWindow(', '// runNativeReplWindow','	w.source, w.dest = source, dest','''	w.source, w.dest = source, dest
	// Keep the true destination keys full-capability. Any later
	// lost-reply settlement must ask for the ordered chunk list.
	destView := dest
	if dst.NativeIdentityBatch {
		destView = slices.Clone(dest)
		for i := range destView { destView[i].IdentityOnly = true }
	}''')
part('func planNativeReplWindow(', '// runNativeReplWindow',
 'to, toErr = nativeBatchItems(cfg.Dest, nativeBatchDescribe, dest)',
 'to, toErr = nativeBatchItems(cfg.Dest, nativeBatchDescribe, destView)')
part('func planNativeReplWindow(', '// runNativeReplWindow','nativeObjectDescription(to[i], dest[i])','nativeObjectDescription(to[i], destView[i])')
Path(sys.argv[2]).write_text(s)
