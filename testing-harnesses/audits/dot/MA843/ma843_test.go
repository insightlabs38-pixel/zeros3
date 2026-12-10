package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"testing"
)

func TestMA843GitSingleAndSplitCompressedEntry(t *testing.T) {
	for _, alg := range []repGTAlgo{repGTSHA1, repGTSHA256} {
		content := bytes.Repeat([]byte("real text across multiple compressed component slices\n"), 112)
		pack := repGitTestPack(alg, 1, repGitTestEntry(3, content, nil))
		parsed, e := repGTParsePackAt(bytes.NewReader(pack), int64(len(pack)), alg, repGTDefaultLimits())
		mustOK(t, e)
		entry := parsed.Entries[0]
		z := pack[entry.ZOff:entry.ZEnd]
		for n := 1; n <= 3; n++ {
			meta := []byte{repGTmetaMagic, byte(alg), 2, 1}
			code, explicit := repGTzhdrCode(z[:2])
			meta = append(meta, entry.Kind|byte(repGTModeZ)<<3|code<<4)
			if explicit {
				meta = append(meta, z[:2]...)
			}
			meta = binary.AppendUvarint(meta, uint64(entry.Size))
			meta = binary.AppendUvarint(meta, uint64(n))
			parts := make([]gitEntry, n)
			data := make(map[[32]byte][]byte, n)
			for k := range n {
				p := z[k*len(z)/n : (k+1)*len(z)/n]
				id := sha256.Sum256(p)
				parts[k] = gitEntry{sha: id, size: int64(len(p))}
				data[id] = p
			}
			reads := 0
			var out bytes.Buffer
			e := repGitRebuildSeq(meta, parts, func(id [32]byte) ([]byte, error) {
				reads++
				p, ok := data[id]
				if !ok {
					return nil, repGTErrMismatch
				}
				return p, nil
			}, &out)
			mustOK(t, e)
			if reads != n || !bytes.Equal(out.Bytes(), pack) {
				t.Fatalf("valid compressed entry form %d has changed reads or output", n)
			}
		}
	}
}
