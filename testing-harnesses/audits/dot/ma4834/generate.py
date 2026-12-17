from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parent.parent
with tempfile.TemporaryDirectory(prefix="ma4834-show-") as d:
    base=Path(d)/"base.go"
    subprocess.run([sys.executable,str(root/"ma4828/generate.py"),str(a),str(base)],check=True)
    s=base.read_text()
q="""		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = emitSnapshotShowRows(w, head, d.Entries)"""
r="""		w.Header().Set("Content-Type", "application/json")
		if declareShowLengthMA4834 {
			w.Header().Set("Content-Length", strconv.Itoa(snapshotShowBodyBytesMA4834(head, d.Entries)))
		}
		w.WriteHeader(http.StatusOK)
		_ = emitSnapshotShowRows(w, head, d.Entries)"""
assert s.count(q)==1
s=s.replace(q,r)
t=(root/"ma4830/length_test.go").read_text()
u=t.index("func canonicalQuotedSize(")
v=t.index("\nfunc quoteCertified(",u)
s+="\n"+t[u:v].replace("canonicalQuotedSize","showQuotedSizeMA4834")
s+="""

var declareShowLengthMA4834 bool

func snapshotShowBodyBytesMA4834(head []byte, rows []snapshotEntryV1) int {
	n := len(head)-1+len(`,"entries":[`)+2
	var digits [24]byte
	for i := range rows {
		e := &rows[i]
		if i > 0 { n++ }
		n += len(`{"key":,"manifest_uuid":,"manifest_sha256":,"size":,"etag":,"content_type":}`)
		n += showQuotedSizeMA4834(e.Key)+showQuotedSizeMA4834(e.ManifestUUID)+showQuotedSizeMA4834(e.ManifestSHA256)
		n += showQuotedSizeMA4834(e.ETag)+showQuotedSizeMA4834(e.ContentType)
		n += len(strconv.AppendInt(digits[:0], e.Size, 10))
	}
	return n
}
"""
b.write_text(s)
