from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text()
def repl(a,b):
 global s
 assert s.count(a)==1,(a[:80],s.count(a))
 s=s.replace(a,b,1)
repl('''	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(data)
}

type syncErrorBody''','''	if capture, ok := w.(*nativeDescribeWriter); ok && capture.item.Status == 0 && len(data) <= maxNativeBatchBytes {
		// data is fresh, owned, and canonical from json.Marshal above.
		capture.item = nativeBatchItem{Status: status, Body: data}
		capture.canonical = true
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(data)
}

type syncErrorBody''')
i=s.index('func decodeNativeBatch[')
s=s[:i]+'''// nativeDescribeWriter accepts the ownership-transfer shortcut only for
// bytes produced by writeSyncJSON. General ResponseWriter calls keep the
// generic envelope's existing validation path.
type nativeDescribeWriter struct {
	nativeBatchWriter
	canonical bool
}

func (w *nativeDescribeWriter) Write(b []byte) (int, error) {
	w.canonical = false
	return w.nativeBatchWriter.Write(b)
}

func (srv *Server) writeNativeBatchDescribe(w http.ResponseWriter, r *http.Request, rows []nativeBatchObject, typed bool) {
	reply := nativeBatchEnvelope[nativeBatchItem]{Version: nativeBatchVersion, Items: make([]nativeBatchItem, len(rows))}
	budget := maxNativeBatchBytes - 1024 - 64*len(rows)
	var bodyBytes int
	canonical := typed
	for i, item := range rows {
		if r.Context().Err() != nil {
			return
		}
		query := url.Values{"bucket": {item.Bucket}, "key": {item.Key}, "retained-version": {item.RetainedVersion}}
		req := &http.Request{URL: &url.URL{RawQuery: query.Encode()}}
		if typed {
			var captured nativeDescribeWriter
			srv.handleSyncDescribeObject(&captured, req)
			canonical = canonical && captured.canonical
			reply.Items[i] = captured.item
		} else {
			var captured nativeBatchWriter
			srv.handleSyncDescribeObject(&captured, req)
			reply.Items[i] = captured.item
		}
		bodyBytes += len(reply.Items[i].Body)
		if bodyBytes > budget {
			writeSyncError(w, http.StatusRequestEntityTooLarge, "BatchTooLarge", "split this batch to fit the descriptor response limit")
			return
		}
	}
	if !canonical {
		writeSyncJSON(w, http.StatusOK, reply)
		return
	}
	// Only locally marshaled body values use this builder. Neither wire nor
	// unchecked RawMessage values can enter the exact fast path.
	out := make([]byte, 0, bodyBytes+32*len(rows)+64)
	out = append(out, `{"version":`...)
	out = strconv.AppendInt(out, int64(reply.Version), 10)
	out = append(out, `,"items":[`...)
	for i, item := range reply.Items {
		if i != 0 {
			out = append(out, ',')
		}
		out = append(out, `{"status":`...)
		out = strconv.AppendInt(out, int64(item.Status), 10)
		out = append(out, `,"body":`...)
		out = append(out, item.Body...)
		out = append(out, '}')
	}
	out = append(out, ']', '}')
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(out)
}

'''+s[i:]
left=s.index('\t\treply := nativeBatchEnvelope[nativeBatchItem]',s.index('case nativeBatchDescribe:'))
right=s.index('\tcase nativeBatchNegotiate:',left)
assert 'srv.handleSyncDescribeObject' in s[left:right]
s=s[:left]+'\t\tsrv.writeNativeBatchDescribe(w, r, items, true)\n'+s[right:]
q.write_text(s)
