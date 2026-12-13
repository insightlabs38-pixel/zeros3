from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text()
def repl(a,b):
 global s
 assert s.count(a)==1,(a[:80],s.count(a))
 s=s.replace(a,b,1)
repl('''	IdentityOnly    bool   `json:"identity_only,omitempty"`
}''','''	IdentityOnly    bool   `json:"identity_only,omitempty"`
	CompareIdentity bool   `json:"compare_identity,omitempty"`
}''')
x=s.index('type nativeBatchIdentity struct')
y=s.index('\n}',x)
s=s[:y]+'''
	CompareIdentity bool              `json:"compare_identity,omitempty"`
	ObjectSHA256    string            `json:"object_sha256,omitempty"`
	Size            int64             `json:"size,omitempty"`
	ContentType     string            `json:"content_type,omitempty"`
	Metadata        map[string]string `json:"metadata,omitempty"`'''+s[y:]
repl('''			if !item.IdentityOnly || !srv.handleNativeBatchIdentity(&captured, item) {''','''			if item.IdentityOnly == item.CompareIdentity || !srv.handleNativeBatchIdentity(&captured, item) {''')
repl('''	writeSyncJSON(w, http.StatusOK, nativeBatchIdentity{
		IdentityOnly: true, Protocol: zeros3SyncProtocolVersion, CDC: zeros3SyncCDCFormat,
		Hash: zeros3SyncHashAlgorithm, Bucket: item.Bucket, Key: item.Key,
		VersionID: entry.manifestUUID, ETag: entry.etag,
	})''','''	reply := nativeBatchIdentity{
		IdentityOnly: true, Protocol: zeros3SyncProtocolVersion, CDC: zeros3SyncCDCFormat,
		Hash: zeros3SyncHashAlgorithm, Bucket: item.Bucket, Key: item.Key,
		VersionID: entry.manifestUUID, ETag: entry.etag,
	}
	if item.CompareIdentity {
		reply.CompareIdentity = true
		reply.ObjectSHA256, reply.Size, reply.ContentType = manifest.man.ObjectSHA256, entry.size, entry.contentType
		reply.Metadata = make(map[string]string, len(manifest.man.Metadata))
		for _, kv := range manifest.man.Metadata {
			reply.Metadata[kv.Key] = kv.Value
		}
	}
	writeSyncJSON(w, http.StatusOK, reply)''')
i=s.index('func nativeDestinationETag(')
j=s.index('func nativeObjectDescription(',i)
s=s[:i]+'''func nativeDestinationETag(item nativeBatchItem, requested nativeBatchObject) (string, error) {
	d, err := nativeDestinationDescription(item, requested)
	return d.ETag, err
}

// Directory sync needs only an ETag; namespace replication with IfUnchanged
// needs every field of the old equivalence rule, but never destination chunk
// references. Sources still use the complete original descriptor path.
func nativeDestinationDescription(item nativeBatchItem, requested nativeBatchObject) (syncObjectDescriptor, error) {
	var d nativeBatchIdentity
	if err := json.Unmarshal(item.Body, &d); err != nil {
		return syncObjectDescriptor{}, err
	}
	if !d.IdentityOnly {
		return nativeObjectDescription(item, requested)
	}
	if item.Status != http.StatusOK || requested.IdentityOnly == requested.CompareIdentity ||
		d.CompareIdentity != requested.CompareIdentity || requested.RetainedVersion != "" ||
		d.Bucket != requested.Bucket || d.Key != requested.Key || d.ETag == "" {
		return syncObjectDescriptor{}, errors.New("native identity does not describe the requested destination")
	}
	if err := validateSyncProtocolFields(d.Protocol, d.CDC, d.Hash); err != nil {
		return syncObjectDescriptor{}, err
	}
	return syncObjectDescriptor{Protocol: d.Protocol, CDC: d.CDC, Hash: d.Hash, Bucket: d.Bucket, Key: d.Key,
		VersionID: d.VersionID, ETag: d.ETag, ObjectSHA256: d.ObjectSHA256, Size: d.Size,
		ContentType: d.ContentType, Metadata: d.Metadata}, nil
}

'''+s[j:]
repl('''source[i], dest[i] = nativeBatchObject{Bucket: cfg.Source.Bucket, Key: item.Key}, nativeBatchObject{Bucket: cfg.Dest.Bucket, Key: key}''','''source[i] = nativeBatchObject{Bucket: cfg.Source.Bucket, Key: item.Key}
		dest[i] = nativeBatchObject{Bucket: cfg.Dest.Bucket, Key: key,
			IdentityOnly: !cfg.IfUnchanged, CompareIdentity: cfg.IfUnchanged}''')
repl('''previous, err := nativeObjectDescription(to[i], dest[i])''','''previous, err := nativeDestinationDescription(to[i], dest[i])''')
q.write_text(s)
