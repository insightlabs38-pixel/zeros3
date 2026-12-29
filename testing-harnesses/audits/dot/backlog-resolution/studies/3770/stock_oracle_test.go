package main
import("os";"errors";"io";"time";"path/filepath";"crypto/sha256";"encoding/hex";"encoding/json")
func discardJournalTailStock3770(f *os.File, journalPath string, d *journalDamage, v tailVerdict) (*tailRecovery, error) {
	if d.Offset < 0 || d.Size < d.Offset {
		return nil, errors.New("journal quarantine extent")
	}
	jdir := filepath.Dir(journalPath)
	rec := &tailRecovery{Created: time.Now().UTC(), Offset: d.Offset, Bytes: d.Size - d.Offset, Damage: d, Watermark: v.Watermark, Proof: v.Proof}
	q := filepath.Join(jdir, "quarantine", "tail-"+rec.Created.Format("20060102T150405.000000000Z"))
	if err := os.MkdirAll(q, 0o755); err != nil {
		return nil, err
	}
	rec.Quarantine = q
	out, err := os.OpenFile(filepath.Join(q, "tail.bin"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return nil, err
	}
	// Hash and copy the exact observed extent without a tail-sized allocation.
	// A short underlying source is not a successful quarantine; never cut it.
	h := sha256.New()
	n, err := io.CopyN(io.MultiWriter(out, h), io.NewSectionReader(f, d.Offset, rec.Bytes), rec.Bytes)
	if err == nil && n != rec.Bytes {
		err = io.ErrUnexpectedEOF
	}
	if err == nil {
		rec.SHA256 = hex.EncodeToString(h.Sum(nil))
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

// replayJournal reads every complete, valid frame from f starting at
// offset 0. It returns the byte offset just past the last valid frame
// (validEnd), the last sequence number seen, and the decoded records in
// order.
//
// Only a frame that is demonstrably incomplete by byte count -- the file
// ends partway through its header, payload, or CRC -- is treated as a
// torn tail and silently discarded; this can only happen to the last
// frame in the file, since a complete frame's declared length lets replay
// skip straight past it. Any frame with a full byte count present but
// bad magic, an unknown version/type, a sequence gap/duplicate, or a CRC
// mismatch is store corruption and replay fails loudly.