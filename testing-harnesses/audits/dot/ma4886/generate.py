from pathlib import Path
import sys

a,b=map(Path,sys.argv[1:]); s=a.read_text()
def once(txt,old,new):
    assert txt.count(old)==1,old
    return txt.replace(old,new)

i=s.index("case nativeBatchDescribe:",s.index("func (srv *Server) handleNativeBatch("))
j=s.index("case nativeBatchNegotiate:",i)
m=s[i:j]
m=once(m,"budget := maxNativeBatchBytes - 1024 - 64*len(items)","initialBudget := maxNativeBatchBytes - 1024 - 64*len(items)\n\t\tbudget := initialBudget")
m=once(m,"\t\twriteSyncJSON(w, http.StatusOK, reply)",'''		if initialBudget-budget >= 128<<10 && writeNativeDescribeEnvelope(w, reply.Items) {
			return
		}
		writeSyncJSON(w, http.StatusOK, reply)''')
s=s[:i]+m+s[j:]
i=s.index("\nconst (\n\tnativeStreamHeader")
s=s[:i]+'''
// writeNativeDescribeEnvelope is only called after the existing batch budget
// has admitted the complete describe response. Every captured body came
// from the internal typed v1 descriptor/error encoder. No client-provided
// raw JSON is re-emitted by this helper.
func writeNativeDescribeEnvelope(w http.ResponseWriter, items []nativeBatchItem) bool {
	const status = `{"status":`
	const bodyKey = `,"body":`
	var prefix [48]byte
	h := strconv.AppendInt(append(prefix[:0], `{"version":`...), nativeBatchVersion, 10)
	h = append(h, `,"items":[`...)
	data := func(body json.RawMessage) []byte {
		if body == nil {return []byte("null")}
		return body
	}
	var scratch [48]byte
	n := len(h) + len("]}") + max(len(items)-1, 0)
	for _, item := range items {
		n += len(status) + len(strconv.AppendInt(scratch[:0], int64(item.Status), 10)) + len(bodyKey) + len(data(item.Body)) + len("}")
	}
	if n > maxNativeBatchBytes {
		return false
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length", strconv.Itoa(n))
	w.WriteHeader(http.StatusOK)
	write := func(b []byte) bool {
		n, err := w.Write(b)
		return err == nil && n == len(b)
	}
	if !write(h) {return true}
	for i, item := range items {
		key := scratch[:0]
		if i != 0 {key = append(key, ',')}
		key = append(key, status...)
		key = strconv.AppendInt(key, int64(item.Status), 10)
		key = append(key, bodyKey...)
		if !write(key) {return true}
		body := data(item.Body)
		for len(body) > 0 {
			n := min(len(body), 32<<10)
			if !write(body[:n]) {return true}
			body = body[n:]
		}
		if !write([]byte("}")) {return true}
	}
	_ = write([]byte("]}"))
	return true
}
'''+s[i:]
b.write_text(s)
