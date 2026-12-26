package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

func groupedProofRecord(w io.Writer, r *replicaRecord, group int) error {
	if len(r.Proofs) == 0 {
		return streamProofRecord(w, r)
	}
	header := *r
	header.Proofs = nil
	b, e := json.MarshalIndent(&header, "", "  ")
	if e != nil {
		return e
	}
	tail := []byte("null\n}")
	if !bytes.HasSuffix(b, tail) {
		return fmt.Errorf("unexpected proof record header")
	}
	if _, e = w.Write(b[:len(b)-len(tail)]); e != nil {
		return e
	}
	if _, e = io.WriteString(w, "["); e != nil {
		return e
	}
	var scratch bytes.Buffer
	enc := json.NewEncoder(&scratch)
	enc.SetIndent("  ", "  ")
	end := []byte("\n  ]\n")
	for i := 0; i < len(r.Proofs); i += group {
		scratch.Reset()
		if e = enc.Encode(r.Proofs[i:min(i+group, len(r.Proofs))]); e != nil {
			return e
		}
		row := scratch.Bytes()
		if len(row) < 1+len(end) || row[0] != '[' || !bytes.HasSuffix(row, end) {
			return fmt.Errorf("unexpected proof array block")
		}
		if i > 0 {
			if _, e = io.WriteString(w, ","); e != nil {
				return e
			}
		}
		if _, e = w.Write(row[1 : len(row)-len(end)]); e != nil {
			return e
		}
	}
	_, e = io.WriteString(w, "\n  ]\n}\n")
	return e
}
func groupedProofWrite(r *replicaRecord, p string, group int) error {
	_, e := writeBundleAtomic(p, "zs3-*.tmp", func(w io.Writer) (BundleStats, error) { return BundleStats{}, groupedProofRecord(w, r, group) })
	return e
}
