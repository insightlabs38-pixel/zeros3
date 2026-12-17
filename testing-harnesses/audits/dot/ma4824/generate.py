from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
q="\twriteSyncJSON(w, http.StatusOK, snapshotShowResponse{snapshotSummary: summarizeSnapshot(d), Entries: d.Entries})"
r="""	summary := summarizeSnapshot(d)
	if streamSnapshotShowMA4824 && len(d.Entries) >= 4096 {
		head, err := json.Marshal(snapshotShowResponse{snapshotSummary: summary})
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = emitSnapshotRowsMA4824(w, head, d.Entries)
		return
	}
	writeSyncJSON(w, http.StatusOK, snapshotShowResponse{snapshotSummary: summary, Entries: d.Entries})"""
assert s.count(q)==1
s=s.replace(q,r)
s+="""

var streamSnapshotShowMA4824 bool

func emitSnapshotRowsMA4824(w io.Writer, header []byte, rows []snapshotEntryV1) error {
	bw := bufio.NewWriterSize(w, 32<<10)
	if _, err := bw.Write(header[:len(header)-1]); err != nil {
		return err
	}
	if _, err := bw.WriteString(",\\"entries\\":["); err != nil {
		return err
	}
	var scratch bytes.Buffer
	enc := json.NewEncoder(&scratch)
	for i := range rows {
		if i > 0 {
			if err := bw.WriteByte(','); err != nil {
				return err
			}
		}
		scratch.Reset()
		if err := enc.Encode(&rows[i]); err != nil {
			return err
		}
		b := scratch.Bytes()
		if len(b) == 0 || b[len(b)-1] != '\\n' {
			return errors.New("unexpected snapshot row encoding terminator")
		}
		if _, err := bw.Write(b[:len(b)-1]); err != nil {
			return err
		}
	}
	if _, err := bw.WriteString("]}"); err != nil {
		return err
	}
	return bw.Flush()
}
"""
b.write_text(s)
