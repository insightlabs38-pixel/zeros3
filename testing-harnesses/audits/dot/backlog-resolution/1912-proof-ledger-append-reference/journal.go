package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

func journalHeader1912(base []byte) []byte {
	sha := sha256.Sum256(base)
	return append([]byte("TEST-REPLICA-LOG-v1\x00"), sha[:]...)
}
func journalFrame1912(seq uint64, p ReplicaProof) ([]byte, error) {
	row, e := json.Marshal(p)
	if e != nil {
		return nil, e
	}
	b := binary.BigEndian.AppendUint32(nil, uint32(len(row)))
	b = binary.BigEndian.AppendUint64(b, seq)
	b = append(b, row...)
	h := sha256.Sum256(b)
	return append(b, h[:]...), nil
}
func replay1912(base, data []byte) (*replicaRecord, uint64, error) {
	header := journalHeader1912(base)
	if !bytes.HasPrefix(data, header) {
		return nil, 0, errors.New("base binding")
	}
	var r replicaRecord
	if e := json.Unmarshal(base, &r); e != nil {
		return nil, 0, e
	}
	rd := bytes.NewReader(data[len(header):])
	var n uint64
	for rd.Len() > 0 {
		var h [12]byte
		_, e := io.ReadFull(rd, h[:])
		if e == io.ErrUnexpectedEOF || e == io.EOF {
			break
		}
		if e != nil {
			return nil, n, e
		}
		sz := binary.BigEndian.Uint32(h[:4])
		if sz > 1<<16 {
			return nil, n, errors.New("reference geometry")
		}
		if rd.Len() < int(sz)+32 {
			break
		}
		row := make([]byte, int(sz))
		_, e = io.ReadFull(rd, row)
		if e != nil {
			return nil, n, e
		}
		var want [32]byte
		_, e = io.ReadFull(rd, want[:])
		if e != nil {
			return nil, n, e
		}
		actual := sha256.Sum256(append(h[:], row...))
		if want != actual || binary.BigEndian.Uint64(h[4:]) != n+1 {
			return nil, n, fmt.Errorf("complete frame check %d", n)
		}
		var p ReplicaProof
		if e = json.Unmarshal(row, &p); e != nil {
			return nil, n, e
		}
		r.add(&p)
		n++
	}
	return &r, n, nil
}
