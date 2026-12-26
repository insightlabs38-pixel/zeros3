package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

func streamProofRecord(w io.Writer, r *replicaRecord) error {
	if len(r.Proofs) == 0 {
		b, e := json.MarshalIndent(r, "", "  ")
		if e != nil {
			return e
		}
		_, e = w.Write(append(b, '\n'))
		return e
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
	enc.SetIndent("    ", "  ")
	for i := range r.Proofs {
		scratch.Reset()
		if e = enc.Encode(&r.Proofs[i]); e != nil {
			return e
		}
		row := scratch.Bytes()
		if i > 0 {
			if _, e = io.WriteString(w, ","); e != nil {
				return e
			}
		}
		if _, e = io.WriteString(w, "\n    "); e != nil {
			return e
		}
		if _, e = w.Write(row[:len(row)-1]); e != nil {
			return e
		}
	}
	_, e = io.WriteString(w, "\n  ]\n}\n")
	return e
}
func streamProofWrite(r *replicaRecord, p string) error {
	_, e := writeBundleAtomic(p, "zs3-*.tmp", func(w io.Writer) (BundleStats, error) { return BundleStats{}, streamProofRecord(w, r) })
	return e
}
