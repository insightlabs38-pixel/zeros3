"""Mechanism-only differential on the pinned snapshot restore client."""
from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
def unique(t,old,new):
    assert t.count(old)==1,old
    return t.replace(old,new)
i=s.index("func showSnapshotRemote(")
j=s.index("\nfunc deleteSnapshotRemote(",i)
m=s[i:j]
start="func showSnapshotRemote(cfg syncClientConfig, id string, withEntries bool) (snapshotShowResponse, error) {"
m=unique(m,start,"func snapshotShowBodyMA4816(cfg syncClientConfig, id string, withEntries bool) ([]byte, error) {")
a0=m.index("\n\tvar s snapshotShowResponse")
m=m[:a0].replace("return snapshotShowResponse{},", "return nil,")
m+="\n\treturn body, nil\n}\n"
m+="""
func showSnapshotRemote(cfg syncClientConfig, id string, withEntries bool) (snapshotShowResponse, error) {
	body, err := snapshotShowBodyMA4816(cfg, id, withEntries)
	if err != nil {
		return snapshotShowResponse{}, err
	}
	var s snapshotShowResponse
	if err := json.Unmarshal(body, &s); err != nil {
		return snapshotShowResponse{}, fmt.Errorf("snapshot show response not understood: %w", err)
	}
	return s, nil
}

type restoreIgnoredStringMA4816 struct {}

func (*restoreIgnoredStringMA4816) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && (b[0] == '"' || bytes.Equal(b, []byte("null"))) {
		return nil
	}
	return errors.New("snapshot inventory row has a non-string field")
}

type restoreInventoryEntryMA4816 struct {
	Key string `json:"key"`
	ManifestUUID restoreIgnoredStringMA4816 `json:"manifest_uuid"`
	ManifestSHA256 restoreIgnoredStringMA4816 `json:"manifest_sha256"`
	Size int64 `json:"size"`
	ETag restoreIgnoredStringMA4816 `json:"etag"`
	ContentType restoreIgnoredStringMA4816 `json:"content_type"`
}
type restoreKeyReplyMA4816 struct {
	snapshotSummary
	Entries []restoreInventoryEntryMA4816 `json:"entries,omitempty"`
}
type restoreInventoryViewMA4816 struct {
	snapshotSummary
	keys []restoreInventoryEntryMA4816
	full []snapshotEntryV1
}
func (i restoreInventoryViewMA4816) count() int {
	if i.keys != nil {
		return len(i.keys)
	}
	return len(i.full)
}
func (i restoreInventoryViewMA4816) keyAt(j int) string {
	if i.keys != nil {
		return i.keys[j].Key
	}
	return i.full[j].Key
}

var restoreCompactInventoryMA4816 bool

func readRestoreInventoryMA4816(cfg syncClientConfig, id string) (restoreInventoryViewMA4816, error) {
	body, err := snapshotShowBodyMA4816(cfg, id, true)
	if err != nil {
		return restoreInventoryViewMA4816{}, err
	}
	if restoreCompactInventoryMA4816 {
		var r restoreKeyReplyMA4816
		if json.Unmarshal(body, &r) == nil {
			return restoreInventoryViewMA4816{snapshotSummary: r.snapshotSummary, keys: r.Entries}, nil
		}
	}
	var legacy snapshotShowResponse
	if err := json.Unmarshal(body, &legacy); err != nil {
		return restoreInventoryViewMA4816{}, fmt.Errorf("snapshot show response not understood: %w", err)
	}
	return restoreInventoryViewMA4816{snapshotSummary: legacy.snapshotSummary, full: legacy.Entries}, nil
}
"""
s=s[:i]+m+s[j:]
i=s.index("func restoreNamespaceBatches(")
j=s.index("\n// replicateAuthorityNamespace",i)
m=s[i:j]
m=unique(m,"show snapshotShowResponse","show restoreInventoryViewMA4816")
m=unique(m,"n := len(show.Entries)","n := show.count()")
m=unique(m,"""for i, e := range show.Entries {
		sources[i] = e.Key
		dests[i], errs[i] = namespaceDestKey(show.SourcePrefix, cfg.DestPrefix, e.Key)""","""for i := range n {
		sources[i] = show.keyAt(i)
		dests[i], errs[i] = namespaceDestKey(show.SourcePrefix, cfg.DestPrefix, sources[i])""")
s=s[:i]+m+s[j:]
i=s.index("func restoreNamespace(")
j=s.index("\n// sameRestoreEndpoint",i)
m=s[i:j]
m=unique(m,"showSnapshotRemote(cfg.Snapshot, cfg.SnapshotID, true)","readRestoreInventoryMA4816(cfg.Snapshot, cfg.SnapshotID)")
assert m.count("len(show.Entries)")==2
m=m.replace("len(show.Entries)","show.count()")
m=unique(m,"""entries := show.Entries[restoreNamespaceBatches(cfg, show, session, snapSession, &result):]
	n, width := len(entries), max(1, restoreLookahead)""","""settled := restoreNamespaceBatches(cfg, show, session, snapSession, &result)
	n, width := show.count()-settled, max(1, restoreLookahead)""")
m=unique(m,"""e := entries[j]
		st := &restoreStep{key: e.Key,""","""key := show.keyAt(settled+j)
		st := &restoreStep{key: key,""")
m=unique(m,"namespaceDestKey(show.SourcePrefix, cfg.DestPrefix, e.Key)","namespaceDestKey(show.SourcePrefix, cfg.DestPrefix, key)")
m=unique(m,"Key: e.Key, Dest: cfg.Dest", "Key: key, Dest: cfg.Dest")
s=s[:i]+m+s[j:]
b.write_text(s)
