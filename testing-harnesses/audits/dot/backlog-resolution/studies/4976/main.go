package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

type chunk struct {
	a, z int
	s    [32]byte
}
type member struct {
	Path                                string
	N, Parts, EdgeBytes, EdgeChunkBytes int
	Body, Key                           string
	HeaderIDs, EdgeIDs, BodyIDs         []int
}

func main() {
	b, e := io.ReadAll(os.Stdin)
	if e != nil {
		panic(e)
	}
	var chunks []chunk
	for at := 0; at < len(b); {
		n := findCDCBoundary(b[at:])
		if n <= 0 {
			panic("cut")
		}
		chunks = append(chunks, chunk{at, at + n, sha256.Sum256(b[at : at+n])})
		at += n
	}
	r := bytes.NewReader(b)
	tr := tar.NewReader(r)
	enc := json.NewEncoder(os.Stdout)
	fmt.Fprintf(os.Stderr, "raw bytes=%d chunks=%d sha=%x\n", len(b), len(chunks), sha256.Sum256(b))
	sizes := make([]int, len(chunks))
	for i, c := range chunks {
		sizes[i] = c.z - c.a
	}
	if e = enc.Encode(map[string]any{"Chunks": sizes, "RawBytes": len(b)}); e != nil {
		panic(e)
	}
	ids := func(a, z int) []int {
		var out []int
		for j := sort.Search(len(chunks), func(i int) bool { return chunks[i].z > a }); j < len(chunks) && chunks[j].a < z; j++ {
			out = append(out, j)
		}
		return out
	}
	var pending []int
	for {
		before, _ := r.Seek(0, io.SeekCurrent)
		h, e := tr.Next()
		after, _ := r.Seek(0, io.SeekCurrent)
		pending = append(pending, ids(int(before), int(after))...)
		if e == io.EOF {
			if e = enc.Encode(map[string]any{"TrailingIDs": pending}); e != nil {
				panic(e)
			}
			break
		}
		if e != nil {
			panic(e)
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		for k := range h.PAXRecords {
			if strings.HasPrefix(k, "GNU.sparse.") {
				panic("sparse not in reference domain")
			}
		}
		_, name, ok := strings.Cut(h.Name, "/")
		if !ok || name == "" {
			continue
		}
		at64, _ := r.Seek(0, io.SeekCurrent)
		at, n := int(at64), int(h.Size)
		if at < 0 || at+n > len(b) {
			panic("span")
		}
		body, e := io.ReadAll(tr)
		if e != nil || !bytes.Equal(body, b[at:at+n]) {
			panic("raw tar body mismatch")
		}
		sum := sha256.Sum256(body)
		id := sha256.New()
		var edge, edgeChunk, parts int
		var edgeIDs, bodyIDs []int
		for j := sort.Search(len(chunks), func(i int) bool { return chunks[i].z > at }); j < len(chunks) && chunks[j].a < at+n; j++ {
			c := chunks[j]
			a, z := max(c.a, at), min(c.z, at+n)
			if a >= z {
				continue
			}
			parts++
			bodyIDs = append(bodyIDs, j)
			cs := c.s
			if a != c.a || z != c.z {
				cs = sha256.Sum256(b[a:z])
				edge += z - a
				edgeChunk += c.z - c.a
				edgeIDs = append(edgeIDs, j)
			}
			var size [8]byte
			binary.LittleEndian.PutUint64(size[:], uint64(z-a))
			id.Write(size[:])
			id.Write(cs[:])
		}
		if e = enc.Encode(member{name, n, parts, edge, edgeChunk, hex.EncodeToString(sum[:]), hex.EncodeToString(id.Sum(nil)), pending, edgeIDs, bodyIDs}); e != nil {
			panic(e)
		}
		pending = nil
	}
}
