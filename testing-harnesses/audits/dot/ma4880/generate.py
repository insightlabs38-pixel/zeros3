from pathlib import Path
import sys

a, b = map(Path, sys.argv[1:])
s = a.read_text()

def once(s, old, new):
    assert s.count(old) == 1, old
    return s.replace(old, new)

s = once(s, 'srv.handleSyncDescribeObject(&captured, &http.Request{URL: &url.URL{RawQuery: query.Encode()}})',
         'srv.handleSyncDescribeObject(&captured, &http.Request{URL: &url.URL{RawQuery: query.Encode()}}, false)')
s = once(s, 'srv.handleSyncDescribeObject(w, r)', 'srv.handleSyncDescribeObject(w, r, true)')
i = s.index("func (srv *Server) handleSyncDescribeObject(")
j = s.index("\n// rootRef", i)
m = s[i:j]
m = once(m, "w http.ResponseWriter, r *http.Request)", "w http.ResponseWriter, r *http.Request, allowCompact bool)")
m = once(m, "entry, man, err := srv.store.headReplicaVersion(bucket, key, version)", """wantComponents := r.URL.Query().Get("closure") == "1"
	var entry *objectEntry
	var man manifestV1
	var compact *servedManifest
	var err error
	if allowCompact && version == "" && !wantComponents {
		entry, compact, err = srv.store.headServed(bucket, key)
		if err == nil {
			if compact.chunkCount() >= minCompactSyncDescribeChunks {
				man = compact.man
			} else {
				man = compact.manifest()
				compact = nil
			}
		}
	} else {
		entry, man, err = srv.store.headReplicaVersion(bucket, key, version)
	}""")
m = once(m, """	chunks := make([]syncChunkDescriptor, len(man.Chunks))
	for i, c := range man.Chunks {
		chunks[i] = syncChunkDescriptor{SHA256: c.SHA256, Length: c.Length}
	}
""", "")
m = once(m, 'components := man.Chunks\n\twantComponents := r.URL.Query().Get("closure") == "1"', "components := man.Chunks")
m = once(m, "writeSyncJSON(w, http.StatusOK, syncObjectDescriptor{", "reply := syncObjectDescriptor{")
m = once(m, """		Metadata: metadata, Chunks: chunks,
	})
}
""", """		Metadata: metadata,
	}
	if compact != nil {
		if writeCompactSyncDescribe(w, reply, compact) {
			return
		}
		man = compact.manifest()
	}
	reply.Chunks = make([]syncChunkDescriptor, len(man.Chunks))
	for i, c := range man.Chunks {
		reply.Chunks[i] = syncChunkDescriptor{SHA256: c.SHA256, Length: c.Length}
	}
	writeSyncJSON(w, http.StatusOK, reply)
}
""")
m += '''
const minCompactSyncDescribeChunks = 1024
const compactSyncDescribeBuffer = 32 << 10

// writeCompactSyncDescribe streams canonical v1 chunk references from the
// verified, immutable serving manifest. False means no headers or body were
// written. Never retry the buffered writer after a response has started.
func writeCompactSyncDescribe(w http.ResponseWriter, h syncObjectDescriptor, sm *servedManifest) bool {
	if sm.chunkCount() < minCompactSyncDescribeChunks {
		return false
	}
	h.Chunks = nil // Internal header placeholder; the wire value is an array.
	head, err := json.Marshal(h)
	const tail = `,"chunks":null}`
	if err != nil || !bytes.HasSuffix(head, []byte(tail)) || len(head) > 30<<10 {
		return false
	}
	prefix := head[:len(head)-len("null}")]
	const first = `{"sha256":"`
	const middle = `","length":`
	var digits [24]byte
	n := len(prefix) + len("[]}") + sm.chunkCount() - 1
	for i := 0; i < sm.chunkCount(); i++ {
		n += len(first) + 64 + len(middle) + len(strconv.AppendInt(digits[:0], sm.length(i), 10)) + 1
		if n > maxPeerResponseBytes {
			return false
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length", strconv.Itoa(n))
	w.WriteHeader(http.StatusOK)
	buf := make([]byte, 0, compactSyncDescribeBuffer)
	buf = append(buf, prefix...)
	buf = append(buf, '[')
	for i := 0; i < sm.chunkCount(); i++ {
		// Even a 19-digit int64 length plus punctuation fits in 128 bytes,
		// with spare space for the final array and object terminators.
		if cap(buf)-len(buf) < 128 {
			if written, err := w.Write(buf); err != nil || written != len(buf) {
				return true
			}
			buf = buf[:0]
		}
		if i != 0 {
			buf = append(buf, ',')
		}
		buf = append(buf, first...)
		buf = hex.AppendEncode(buf, sm.sums[32*i:32*(i+1)])
		buf = append(buf, middle...)
		buf = strconv.AppendInt(buf, sm.length(i), 10)
		buf = append(buf, '}')
	}
	buf = append(buf, ']', '}')
	_, _ = w.Write(buf)
	return true
}
'''
b.write_text(s[:i] + m + s[j:])
