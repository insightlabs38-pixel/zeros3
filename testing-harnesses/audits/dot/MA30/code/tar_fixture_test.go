package main

import (
	"archive/tar"
	"bytes"
	"fmt"
	"math/rand"
)

func ma30TarPayload() ([]byte, []int64, error) {
	c := struct {
		seed  int64
		files int
	}{9157, 140}
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	rng := rand.New(rand.NewSource(c.seed))
	var offsets []int64
	p := make([]byte, 350<<10)
	for i := 0; i < c.files; i++ {
		n := (282 + i%13) << 10
		if _, e := rng.Read(p[:n]); e != nil {
			return nil, nil, e
		}
		if e := tw.WriteHeader(&tar.Header{Name: fmt.Sprintf("part-%03d.dat", i), Size: int64(n), Mode: 0600, Format: tar.FormatUSTAR}); e != nil {
			return nil, nil, e
		}
		offsets = append(offsets, int64(buf.Len()+60000+(i%17)*129))
		if _, e := tw.Write(p[:n]); e != nil {
			return nil, nil, e
		}
	}
	if e := tw.Close(); e != nil {
		return nil, nil, e
	}
	return buf.Bytes(), offsets, nil
}
