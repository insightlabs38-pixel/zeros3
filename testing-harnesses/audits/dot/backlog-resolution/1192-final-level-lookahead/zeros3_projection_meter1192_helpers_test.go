package main

import (
	"bytes"
	"compress/gzip"
	"crypto/hmac"
	"fmt"
	"io"
	"testing"
)

type meter1190 struct {
	req, raw, modeled, branchRaw, branchSent, mac int64
	calls                                         [6]int64
}

func (m *meter1190) plus(a meter1190) {
	m.req += a.req
	m.raw += a.raw
	m.modeled += a.modeled
	m.branchRaw += a.branchRaw
	m.branchSent += a.branchSent
	m.mac += a.mac
	for i, x := range a.calls {
		m.calls[i] += x
	}
}
func peer1190(t *testing.T, tree *projectionTree, arm int, side byte) (projectionPeer, *meter1190) {
	t.Helper()
	var tok [16]byte
	tok[0] = side
	ent := &projectionCacheEntry{tree: tree, token: tok, bucketExists: true}
	sc := projectionScope{bucket: "owned-local-fixture", prefix: "scope", boundary: tree.boundary}
	secret := fmt.Sprintf("disposable-local-test-%d", side)
	m := &meter1190{}
	var buf bytes.Buffer
	z, _ := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	var bm, back []byte
	ex := func(op byte, token [16]byte, data []byte) ([]byte, error) {
		if op != projectionRootRequest && token != tok {
			return nil, errProjectionStale
		}
		body := projectionRequestBody(sc, op, token, data)
		raw, e := projectionQuery(ent, op, data)
		if e != nil {
			return nil, e
		}
		tag := projectionWireMAC(secret, body, raw)
		decoded := raw
		size := len(raw)
		if op == projectionBranchesRequest {
			m.branchRaw += int64(len(raw))
			if arm != 0 {
				// Reference framing charges a one-byte selector even on raw fallback.
				size++
				if len(data) < 2 {
					return nil, fmt.Errorf("known branch request")
				}
				width := int(data[1])
				if arm == 1 {
					bm = bitmap1188(bm, raw, width)
					if len(bm) < len(raw) {
						size = len(bm) + 1
						back = unbitmap1188(back, bm, len(raw)/width, width)
						decoded = back
					}
				} else {
					buf.Reset()
					z.Reset(&buf)
					if _, e = z.Write(raw); e != nil {
						return nil, e
					}
					if e = z.Close(); e != nil {
						return nil, e
					}
					if buf.Len() < len(raw) {
						size = buf.Len() + 1
						r, e := gzip.NewReader(bytes.NewReader(buf.Bytes()))
						if e != nil {
							return nil, e
						}
						decoded, e = io.ReadAll(r)
						r.Close()
						if e != nil {
							return nil, e
						}
					}
				}
			}
			m.branchSent += int64(size)
		}
		if !bytes.Equal(raw, decoded) {
			return nil, fmt.Errorf("exact decoded wire reference")
		}
		check := projectionWireMAC(secret, body, decoded)
		if !hmac.Equal(check[:], tag[:]) {
			return nil, fmt.Errorf("exact existing response MAC")
		}
		m.req += int64(len(body))
		m.raw += int64(len(raw))
		m.modeled += int64(size)
		m.mac += 32
		m.calls[op]++
		return bytes.Clone(decoded), nil
	}
	return projectionPeer{boundary: tree.boundary, exchange: ex}, m
}
