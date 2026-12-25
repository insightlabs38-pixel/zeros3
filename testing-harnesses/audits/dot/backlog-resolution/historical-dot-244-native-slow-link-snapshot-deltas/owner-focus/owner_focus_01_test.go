package main

import (
"fmt"
"testing"
)

func b4OpenMaint(t *testing.T, dir string) *Store {
	t.Helper()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	return s
}

func (s *Store) readManifestRangeWith(st *packState, man manifestV1) ([]byte, error) {
	var out []byte
	for _, c := range man.Chunks {
		sum, err := decodeHexSHA256(c.SHA256)
		if err != nil {
			return nil, err
		}
		loc, ok := st.lookup(sum)
		if !ok {
			return nil, fmt.Errorf("chunk %x not in the snapshot", sum[:6])
		}
		data, err := st.readPacked(sum, loc)
		if err != nil {
			return nil, err
		}
		out = append(out, data...)
	}
	return out, nil
}

