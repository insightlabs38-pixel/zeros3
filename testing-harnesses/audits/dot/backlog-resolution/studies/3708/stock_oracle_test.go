package main
import("time";"path/filepath";"os";"io";"crypto/sha256";"encoding/hex";"encoding/json")
func discardJournalTailStock3708(f *os.File, journalPath string, d *journalDamage, v tailVerdict) (*tailRecovery, error) {
	jdir := filepath.Dir(journalPath)
	rec := &tailRecovery{Created: time.Now().UTC(), Offset: d.Offset, Bytes: d.Size - d.Offset, Damage: d, Watermark: v.Watermark, Proof: v.Proof}
	q := filepath.Join(jdir, "quarantine", "tail-"+rec.Created.Format("20060102T150405.000000000Z"))
	if err := os.MkdirAll(q, 0o755); err != nil {
		return nil, err
	}
	rec.Quarantine = q
	tail := make([]byte, rec.Bytes)
	if _, err := f.ReadAt(tail, d.Offset); err != nil && err != io.EOF {
		return nil, err
	}
	sum := sha256.Sum256(tail)
	rec.SHA256 = hex.EncodeToString(sum[:])
	out, err := os.OpenFile(filepath.Join(q, "tail.bin"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return nil, err
	}
	if _, err := out.Write(tail); err == nil {
		err = out.Sync()
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return nil, err
	}
	b, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := writeFileDurable(q, filepath.Join(q, "record.json"), b); err != nil {
		return nil, err
	}
	for _, dir := range []string{q, filepath.Dir(q), jdir} {
		if err := syncDir(dir); err != nil {
			return nil, err
		}
	}
	if err := injectJournalFault(faultTailDiscard); err != nil {
		return nil, err
	}
	if err := f.Truncate(d.Offset); err != nil {
		return nil, err
	}
	if err := f.Sync(); err != nil {
		return nil, err
	}
	return rec, nil
}
