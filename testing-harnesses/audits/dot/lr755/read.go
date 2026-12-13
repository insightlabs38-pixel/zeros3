package main

import (
	"archive/tar"
	"cmp"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strings"
)

type file755 struct {
	name    string
	bytes   int64
	digests [][32]byte
}

func files755(name, lane string) []file755 {
	f, e := os.Open(name)
	if e != nil {
		log.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		log.Fatal(e)
	}
	defer z.Close()
	tr := tar.NewReader(z)
	var out []file755
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			log.Fatal(e)
		}
		if h.Typeflag != tar.TypeReg || h.Size < 0 {
			continue
		}
		if h.Size > 128<<20 {
			log.Fatal("fixture is too large to bound")
		}
		body, e := io.ReadAll(tr)
		if e != nil || len(body) != int(h.Size) {
			log.Fatal("short archive member", e)
		}
		row := file755{name: lane + "/" + h.Name, bytes: h.Size}
		seen := map[[32]byte]bool{}
		for len(body) > 0 {
			cut := findCDCBoundary(body)
			if cut <= 0 || cut > len(body) {
				log.Fatal("invalid boundary")
			}
			d := sha256.Sum256(body[:cut])
			body = body[cut:]
			if !seen[d] {
				seen[d] = true
				row.digests = append(row.digests, d)
			}
		}
		out = append(out, row)
	}
	return out
}

type totals755 struct{ windows, files, refs, unique, maxFiles, sharings, csr, bitmap, legacy, selected, checks, bits int64 }

func measure755(fs []file755, width, drop int) totals755 {
	var out totals755
	for len(fs) > 0 {
		n, body := 0, int64(0)
		for n < len(fs) && n < width && body < 64<<20 {
			body += fs[n].bytes
			n++
		}
		win := fs[:n]
		fs = fs[n:]
		out.windows++
		out.files += int64(n)
		out.maxFiles = max(out.maxFiles, int64(n))
		positions := map[[32]byte]int{}
		var digests [][32]byte
		var sizes []int
		for _, f := range win {
			for _, d := range f.digests {
				p, exists := positions[d]
				if !exists {
					p = len(digests)
					positions[d] = p
					digests = append(digests, d)
					sizes = append(sizes, 0)
				}
				sizes[p]++
				out.refs++
			}
		}
		starts := make([]int, len(digests)+1)
		for i, v := range sizes {
			starts[i+1] = starts[i] + v
			out.sharings += int64(v - 1)
		}
		next := slices.Clone(starts[:len(digests)])
		exact := make([]uint16, starts[len(digests)])
		for i, f := range win {
			for _, d := range f.digests {
				position := positions[d]
				exact[next[position]] = uint16(i)
				next[position]++
			}
		}
		out.unique += int64(len(digests))
		out.csr += int64(4*len(starts) + 2*len(exact))
		out.bitmap += int64(8 * ((n + 63) / 64) * len(digests))
		for i, d := range digests {
			a, b := -1, -1
			for _, o := range exact[starts[i]:starts[i+1]] {
				out.selected++
				if drop != 0 && int(o)%drop == 0 {
					continue
				}
				b = int(o)
				break
			}
			if b < 0 {
				out.legacy += int64(n)
			} else {
				out.legacy += int64(b + 1)
			}
			// Every heavily shared digest and a stable sample of unique
			// ones take the actual stock linear lookup as a control.
			if sizes[i] >= 2 || d[0]&15 == 0 {
				for j, f := range win {
					if drop != 0 && j%drop == 0 {
						continue
					}
					if slices.Contains(f.digests, d) {
						a = j
						break
					}
				}
				if a != b {
					log.Fatal("holder order mismatch")
				}
				out.checks++
			}
		}
	}
	return out
}
func main() {
	if len(os.Args) != 4 {
		log.Fatal("two verified archives and lane required")
	}
	a, b := files755(os.Args[1], "a"), files755(os.Args[2], "b")
	for _, order := range []string{"adjacent-releases", "paired-paths"} {
		fs := append(slices.Clone(a), b...)
		relative := func(n string) string {
			_, tail, _ := strings.Cut(n, "/")
			_, path, _ := strings.Cut(tail, "/")
			return path
		}
		slices.SortFunc(fs, func(a, b file755) int {
			if order == "paired-paths" {
				return cmp.Or(cmp.Compare(relative(a.name), relative(b.name)), cmp.Compare(a.name, b.name))
			}
			return cmp.Compare(a.name, b.name)
		})
		for _, width := range []int{32, 128, 1000} {
			for _, drop := range []int{0, 17, 2} {
				v := measure755(fs, width, drop)
				fmt.Printf("LR755 lane=%s layout=%s width=%d drop-mod=%d windows=%d files=%d refs=%d unique=%d duplicate-associations=%d full-order-checks=%d stock-probes=%d indexed-probes=%d csr-bytes=%d bitmask-bytes=%d\n",
					os.Args[3], order, width, drop, v.windows, v.files, v.refs, v.unique, v.sharings, v.checks, v.legacy, v.selected, v.csr, v.bitmap)
			}
		}
	}
}
