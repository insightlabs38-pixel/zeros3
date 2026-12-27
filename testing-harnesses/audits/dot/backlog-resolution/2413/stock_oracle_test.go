package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
)

func stockReadRecoveryPlan2413(name string) (*RecoveryPlan, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, recoveryMaxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(b) > recoveryMaxBytes {
		return nil, recErr("%s is larger than a plan", name)
	}
	p := &RecoveryPlan{}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(p); err != nil {
		return nil, recErr("%s: %v", name, err)
	}
	if p.Format != recoveryFormat || p.Version != recoveryVersion {
		return nil, recErr("%s is not a recovery plan of version %d", name, recoveryVersion)
	}
	want := p.Sum
	if _, err := p.seal(); err != nil {
		return nil, err
	}
	if want != p.Sum {
		return nil, recErr("%s is damaged or was changed: its SHA-256 does not match", name)
	}
	return p, nil
}
