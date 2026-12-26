package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type pointer1917 struct {
	Generation         uint64 `json:"generation"`
	BaseSHA, HeaderSHA string
}

func baseName1917(dir string, n uint64) string {
	return filepath.Join(dir, fmt.Sprintf("base.%d.json", n))
}
func logName1917(dir string, n uint64) string { return filepath.Join(dir, fmt.Sprintf("log.%d", n)) }
func hash1917(b []byte) string                { x := sha256.Sum256(b); return hex.EncodeToString(x[:]) }
func publishGeneration1917(dir string, n uint64, r *replicaRecord, cut int) (pointer1917, error) {
	stop := func(at int) {
		if at == cut {
			os.Exit(70 + at)
		}
	}
	stop(1)
	b, e := json.MarshalIndent(r, "", "  ")
	if e != nil {
		return pointer1917{}, e
	}
	b = append(b, '\n')
	header := journalHeader1912(b)
	p := pointer1917{n, hash1917(b), hash1917(header)}
	if e = writeFileDurable(dir, baseName1917(dir, n), b); e != nil {
		return p, e
	}
	stop(2)
	if e = syncDir(dir); e != nil {
		return p, e
	}
	stop(3)
	if e = writeFileDurable(dir, logName1917(dir, n), header); e != nil {
		return p, e
	}
	stop(4)
	if e = syncDir(dir); e != nil {
		return p, e
	}
	stop(5)
	wire, e := json.Marshal(p)
	if e != nil {
		return p, e
	}
	if e = writeFileDurable(dir, filepath.Join(dir, "CURRENT"), append(wire, '\n')); e != nil {
		return p, e
	}
	stop(6)
	if e = syncDir(dir); e != nil {
		return p, e
	}
	stop(7)
	return p, nil
}
func openGeneration1917(dir string) (pointer1917, *replicaRecord, uint64, error) {
	var p pointer1917
	wire, e := os.ReadFile(filepath.Join(dir, "CURRENT"))
	if e != nil {
		return p, nil, 0, e
	}
	if e = json.Unmarshal(wire, &p); e != nil {
		return p, nil, 0, e
	}
	b, e := os.ReadFile(baseName1917(dir, p.Generation))
	if e != nil {
		return p, nil, 0, e
	}
	log, e := os.ReadFile(logName1917(dir, p.Generation))
	if e != nil {
		return p, nil, 0, e
	}
	h := journalHeader1912(b)
	if p.Generation == 0 || p.BaseSHA != hash1917(b) || p.HeaderSHA != hash1917(h) || !bytes.HasPrefix(log, h) {
		return p, nil, 0, errors.New("generation binding")
	}
	r, n, e := replay1912(b, log)
	return p, r, n, e
}
func appendEvent1917(dir string, p pointer1917, n uint64, v ReplicaProof) error {
	b, e := journalFrame1912(n, v)
	if e != nil {
		return e
	}
	f, e := os.OpenFile(logName1917(dir, p.Generation), os.O_WRONLY|os.O_APPEND, 0600)
	if e != nil {
		return e
	}
	defer f.Close()
	if _, e = f.Write(b); e != nil {
		return e
	}
	return f.Sync()
}
