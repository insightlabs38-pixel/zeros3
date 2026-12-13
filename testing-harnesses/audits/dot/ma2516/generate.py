from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text()
def replace(old,new):
 global s
 assert s.count(old)==1,(old[:90],s.count(old))
 s=s.replace(old,new,1)
replace('''type nativeBatchObject struct {
	Bucket          string `json:"bucket"`
	Key             string `json:"key"`
	RetainedVersion string `json:"retained_version,omitempty"`
}''','''type nativeBatchObject struct {
	Bucket          string `json:"bucket"`
	Key             string `json:"key"`
	RetainedVersion string `json:"retained_version,omitempty"`
	IdentityOnly    bool   `json:"identity_only,omitempty"`
}

type nativeBatchIdentity struct {
	IdentityOnly bool   `json:"identity_only"`
	Protocol     int    `json:"protocol"`
	CDC          string `json:"cdc"`
	Hash         string `json:"hash"`
	Bucket       string `json:"bucket"`
	Key          string `json:"key"`
	VersionID    string `json:"version_id"`
	ETag         string `json:"etag"`
}''')
replace('''			var captured nativeBatchWriter
			srv.handleSyncDescribeObject(&captured, &http.Request{URL: &url.URL{RawQuery: query.Encode()}})''','''			var captured nativeBatchWriter
			if !item.IdentityOnly || !srv.handleNativeBatchIdentity(&captured, item) {
				srv.handleSyncDescribeObject(&captured, &http.Request{URL: &url.URL{RawQuery: query.Encode()}})
			}''')
head=s.index('func (srv *Server) handleSyncDescribeObject(')
i=s.index('\tif err != nil {\n\t\tswitch {',head)
j=s.index('\tchunks := make(',i)
original=s[i:j]
assert original.endswith('\t\treturn\n\t}\n')
switch=original.removeprefix('\tif err != nil {\n').removesuffix('\t\treturn\n\t}\n')
s=s[:i]+'''	if err != nil {
		writeSyncDescribeError(w, err)
		return
	}
'''+s[j:]
x=s.index('// rootRef identifies one authoritative GC root',head)
s=s[:x]+'''func writeSyncDescribeError(w http.ResponseWriter, err error) {
'''+''.join(line[1:]+'\n' for line in switch.splitlines())+'''}

// A destination only needs its ETag. A cached served manifest has already
// decoded the identities; check the same total and length constraints before
// omitting them. Unusual inputs still take the ordinary descriptor path.
func (srv *Server) handleNativeBatchIdentity(w http.ResponseWriter, item nativeBatchObject) bool {
	if item.Bucket == "" || item.Key == "" || item.RetainedVersion != "" {
		return false
	}
	entry, manifest, err := srv.store.headServed(item.Bucket, item.Key)
	if err != nil {
		writeSyncDescribeError(w, err)
		return true
	}
	if entry.size != manifest.man.TotalLength || entry.etag == "" {
		return false
	}
	for i := 0; i < manifest.chunkCount(); i++ {
		if n := manifest.length(i); n <= 0 || n > maxSyncChunkBytes {
			return false
		}
	}
	writeSyncJSON(w, http.StatusOK, nativeBatchIdentity{
		IdentityOnly: true, Protocol: zeros3SyncProtocolVersion, CDC: zeros3SyncCDCFormat,
		Hash: zeros3SyncHashAlgorithm, Bucket: item.Bucket, Key: item.Key,
		VersionID: entry.manifestUUID, ETag: entry.etag,
	})
	return true
}

'''+s[x:]
replace('''objects[i] = nativeBatchObject{Bucket: job.cfg.Bucket, Key: job.cfg.Key}''','''objects[i] = nativeBatchObject{Bucket: job.cfg.Bucket, Key: job.cfg.Key, IdentityOnly: true}''')
replace('''					desc, err := nativeObjectDescription(item, objects[i])
					if err != nil {
						job.err, job.done = fmt.Errorf("sync: describe destination failed: %w", err), true
						continue
					}
					job.pre = syncPrecondition{expectedETag: desc.ETag}''','''					etag, err := nativeDestinationETag(item, objects[i])
					if err != nil {
						job.err, job.done = fmt.Errorf("sync: describe destination failed: %w", err), true
						continue
					}
					job.pre = syncPrecondition{expectedETag: etag}''')
marker='func nativeObjectDescription(item nativeBatchItem, requested nativeBatchObject)'
i=s.index(marker)
s=s[:i]+'''// A legacy v3 peer ignores the additive request flag and returns a full
// descriptor; retain its original validation. Only the directory
// destination path requests or consumes a projected response.
func nativeDestinationETag(item nativeBatchItem, requested nativeBatchObject) (string, error) {
	var d nativeBatchIdentity
	if err := json.Unmarshal(item.Body, &d); err != nil {
		return "", err
	}
	if !d.IdentityOnly {
		desc, err := nativeObjectDescription(item, requested)
		return desc.ETag, err
	}
	if item.Status != http.StatusOK || !requested.IdentityOnly || requested.RetainedVersion != "" ||
		d.Bucket != requested.Bucket || d.Key != requested.Key || d.ETag == "" {
		return "", errors.New("native identity does not describe the requested destination")
	}
	if err := validateSyncProtocolFields(d.Protocol, d.CDC, d.Hash); err != nil {
		return "", err
	}
	return d.ETag, nil
}

'''+s[i:]
q.write_text(s)
