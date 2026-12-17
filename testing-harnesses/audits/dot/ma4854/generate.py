from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
def once(s,q,r):
    assert s.count(q)==1,q
    return s.replace(q,r)
q="func writeSyncJSON(w http.ResponseWriter, status int, v any) {"
s=once(s,q,q+"""
	writeSyncJSONKnownMA4854(w,status,v,false)
}

func writeSyncJSONKnownMA4854(w http.ResponseWriter,status int,v any, known bool) {""")
i=s.index("func writeSyncJSONKnownMA4854")
j=s.index("\ntype syncErrorBody",i)
m=once(s[i:j],"""	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)""","""	w.Header().Set("Content-Type", "application/json")
	if known && status==http.StatusOK && len(data)>=8192 && len(data)<=maxPeerResponseBytes {
		w.Header().Set("Content-Length",strconv.Itoa(len(data)))
	}
	w.WriteHeader(status)""")
s=s[:i]+m+s[j:]
s=once(s,"writeSyncJSON(w, http.StatusOK, syncNegotiateResponse{Missing: missing})",
       "writeSyncJSONKnownMA4854(w, http.StatusOK, syncNegotiateResponse{Missing: missing}, knownBufferedMA4854.Load())")
i=s.index("func (srv *Server) handleSyncDescribeObject(")
j=s.index("\n// rootRef",i)
m=s[i:j]
m=once(m,"writeSyncJSON(w, http.StatusOK, syncObjectDescriptor{","writeSyncJSONKnownMA4854(w, http.StatusOK, syncObjectDescriptor{")
m=once(m,"Metadata: metadata, Chunks: chunks,\n\t})","Metadata: metadata, Chunks: chunks,\n\t}, knownBufferedMA4854.Load())")
s=s[:i]+m+s[j:]
assert '"sync/atomic"' in s
s+="\nvar knownBufferedMA4854 atomic.Bool\n"
b.write_text(s)
