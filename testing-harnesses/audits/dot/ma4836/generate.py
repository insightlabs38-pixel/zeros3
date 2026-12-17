from pathlib import Path
import subprocess, sys, tempfile
a, b = map(Path, sys.argv[1:])
root = Path(__file__).resolve().parent.parent
with tempfile.TemporaryDirectory(prefix="ma4836-canonical-show-") as d:
    base = Path(d)/"base.go"
    subprocess.run([sys.executable, str(root/"ma4828/generate.py"), str(a), str(base)], check=True)
    s = base.read_text()
def once(src, q, by):
    assert src.count(q) == 1, q
    return src.replace(q, by)
i=s.index("func (srv *Server) handleSnapshotShow(")
j=s.index("\n// handleSnapshotDelete",i)
m=s[i:j]
m=once(m,"d, err := srv.store.readSnapshot(id)", """var checkedRows []byte
	var optionalRows *[]byte
	if serveCanonicalRowsMA4836 {
		optionalRows = &checkedRows
	}
	d, _, _, err := srv.store.readSnapshotFrameStatMA4836(id, optionalRows)""")
m=once(m,'''		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = emitSnapshotShowRows(w, head, d.Entries)''','''		w.Header().Set("Content-Type", "application/json")
		if checkedRows != nil {
			prefix := append(head[:len(head)-1], `,"entries":`...)
			w.Header().Set("Content-Length", strconv.Itoa(len(prefix)+len(checkedRows)+1))
			w.WriteHeader(http.StatusOK)
			if _, err := w.Write(prefix); err != nil { return }
			for len(checkedRows) > 0 {
				n := min(len(checkedRows),32<<10)
				if wrote, err := w.Write(checkedRows[:n]); err != nil || wrote != n { return }
				checkedRows = checkedRows[n:]
			}
			_, _ = io.WriteString(w, "}")
			return
		}
		w.WriteHeader(http.StatusOK)
		_ = emitSnapshotShowRows(w, head, d.Entries)''')
s=s[:i]+m+s[j:]
q="func (s *Store) readSnapshotFrameStat(id string) (snapshotDescriptorV1, []byte, os.FileInfo, error) {"
s=once(s,q,q+"""
	return s.readSnapshotFrameStatMA4836(id, nil)
}

func (s *Store) readSnapshotFrameStatMA4836(id string, showRows *[]byte) (snapshotDescriptorV1, []byte, os.FileInfo, error) {""")
s=once(s,"""	fireTestHook(hookSnapshotDecoded)
	return d, legacy, fi, nil""","""	fireTestHook(hookSnapshotDecoded)
	if showRows != nil && paged && len(d.Entries) >= snapshotShowBoundedRows {
		// Only the paged branch regenerated canonical legacy bytes above
		// and checked their exact portable SHA. Never assume that raw
		// legacy frames had the same serialization as these typed rows.
		*showRows = canonicalShowRowsMA4836(d, legacy)
	}
	return d, legacy, fi, nil""")
s+="""

var serveCanonicalRowsMA4836 bool

func canonicalShowRowsMA4836(d snapshotDescriptorV1, frame []byte) []byte {
	d.Entries = []snapshotEntryV1{}
	head, err := appendSnapshotJSON(nil,d)
	if err != nil || !bytes.HasSuffix(head, []byte("[]}")) ||
		len(frame) < snapshotHeaderSize+len(head)+4 || !bytes.HasPrefix(frame, []byte(snapshotMagic)) {
		return nil
	}
	head = head[:len(head)-3]
	p := frame[snapshotHeaderSize:len(frame)-4]
	if !bytes.HasPrefix(p,head) || !bytes.HasSuffix(p,[]byte("]}")) || p[len(head)]!='[' {
		return nil
	}
	return p[len(head):len(p)-1]
}
"""
b.write_text(s)
