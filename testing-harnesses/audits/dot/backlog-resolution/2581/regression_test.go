package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/bits"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func javaN5Encode2581(plain []byte, blockSize int) ([]byte, int, int, error) {
	if blockSize < 64 || blockSize > 1<<25 {
		return nil, 0, 0, fmt.Errorf("Java LZ4 block geometry")
	}
	level := byte(max(0, bits.Len(uint(blockSize-1))-10))
	var out []byte
	compressed, raw := 0, 0
	emit := func(tag byte, p []byte, n int, checksum uint32) {
		out = append(out, "LZ4Block"...)
		out = append(out, tag|level)
		out = binary.LittleEndian.AppendUint32(out, uint32(len(p)))
		out = binary.LittleEndian.AppendUint32(out, uint32(n))
		out = binary.LittleEndian.AppendUint32(out, checksum)
		out = append(out, p...)
	}
	for len(plain) > 0 {
		n := min(len(plain), blockSize)
		p := plain[:n]
		payload, ok := hcLz4z3PredictBlock(hcLz4z3PredDefault, p, 1)
		tag := byte(0x20)
		if !ok || len(payload) >= len(p) {
			tag = 0x10
			payload = p
			raw++
		} else {
			compressed++
		}
		emit(tag, payload, len(p), hcLz4z3XXH32(p, 0x9747b28c)&0x0fffffff)
		plain = plain[n:]
	}
	emit(0x10, nil, 0, 0)
	return out, compressed, raw, nil
}
func TestBacklogJavaN5Encode2581(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var rows []struct {
		Name, Path, SHA, PlainSHA string
		Offset, Plain             int
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2562/fixtures.json")
	must(e)
	must(json.Unmarshal(b, &rows))
	b, e = os.ReadFile("/tmp/zs-resume/studies/2562/jobs.tsv")
	must(e)
	size := map[string]int{}
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		f := strings.Split(line, "\t")
		if len(f) != 4 {
			t.Fatal("job fields")
		}
		n, e := strconv.Atoi(f[3])
		must(e)
		size[f[1]] = n
	}
	dir := "/workspace/scratch/59970b1bf780/zs-java-n5-native2581"
	must(os.MkdirAll(dir, 0700))
	lane, e := os.MkdirTemp(dir, "lane-")
	must(e)
	type receipt struct {
		Path, PlainSHA string
		Offset, Plain  int
	}
	var external []receipt
	var originalBytes, nativeBytes, decoded int64
	compressed, raw := 0, 0
	for i, r := range rows {
		original, e := os.ReadFile(r.Path)
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(original)) != r.SHA {
			t.Fatal("actual Java pin", r.Name)
		}
		plain, e := n5JavaLZ4(original[r.Offset:], int64(r.Plain))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(plain)) != r.PlainSHA {
			t.Fatal("independent original plain hash")
		}
		block, ok := size[r.Path]
		if !ok {
			t.Fatal("producer declared block size", r.Path)
		}
		encoded, c, rr, e := javaN5Encode2581(plain, block)
		must(e)
		got, e := n5JavaLZ4(encoded, int64(len(plain)))
		must(e)
		if !bytes.Equal(got, plain) {
			t.Fatal("native local roundtrip")
		}
		file := filepath.Join(lane, fmt.Sprintf("%04d.lz4", i))
		must(os.WriteFile(file, append(bytes.Clone(original[:r.Offset]), encoded...), 0600))
		external = append(external, receipt{file, r.PlainSHA, r.Offset, r.Plain})
		originalBytes += int64(len(original) - r.Offset)
		nativeBytes += int64(len(encoded))
		decoded += int64(len(plain))
		compressed += c
		raw += rr
	}
	b, e = json.MarshalIndent(external, "", "  ")
	must(e)
	must(os.WriteFile(filepath.Join(lane, "external.json"), b, 0600))
	var jobs strings.Builder
	for _, r := range external {
		fmt.Fprintf(&jobs, "%s\t%d\t%d\t%s\n", r.Path, r.Offset, r.Plain, r.PlainSHA)
	}
	must(os.WriteFile(filepath.Join(lane, "external.tsv"), []byte(jobs.String()), 0600))
	t.Logf("actual Java producer native encoder streams=%d decoded=%d original compressed=%d native compressed=%d native compressed blocks=%d raw=%d output=%s", len(rows), decoded, originalBytes, nativeBytes, compressed, raw, lane)
}
