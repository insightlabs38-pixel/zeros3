package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
)

type input struct {
	name string
	w    int
	b    []byte
}

func planeTile(b []byte, w, e, tile int) []byte {
	if tile == 0 {
		return repMDPlaneChunks(b, w, e)
	}
	out := make([]byte, len(b))
	step := w * e
	for off := 0; off < len(b); off += step {
		n := min(step, len(b)-off)
		ne := n / w
		src, dst := b[off:off+n], out[off:off+n]
		if tile == -1 {
			for i := 0; i < ne; i++ {
				for p := 0; p < w; p++ {
					dst[p*ne+i] = src[i*w+p]
				}
			}
			continue
		}
		for k := 0; k < ne; k += tile {
			last := min(k+tile, ne)
			for p := 0; p < w; p++ {
				col := dst[p*ne+k : p*ne+last]
				at := k*w + p
				for i := range col {
					col[i] = src[at]
					at += w
				}
			}
		}
	}
	return out
}
func unplaneTile(dst, src []byte, w, tile int) {
	if tile == 0 {
		repMDunplane(dst, src, w)
		return
	}
	ne := len(src) / w
	if tile == -1 {
		for i := 0; i < ne; i++ {
			for p := 0; p < w; p++ {
				dst[i*w+p] = src[p*ne+i]
			}
		}
		return
	}
	for k := 0; k < ne; k += tile {
		last := min(k+tile, ne)
		for p := 0; p < w; p++ {
			col := src[p*ne+k : p*ne+last]
			at := k*w + p
			for _, v := range col {
				dst[at] = v
				at += w
			}
		}
	}
}
func decode(out, src []byte, w, e, tile int) {
	step := w * e
	for off := 0; off < len(src); off += step {
		n := min(step, len(src)-off)
		unplaneTile(out[off:off+n], src[off:off+n], w, tile)
	}
}
func cpu() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func main() {
	root := "/tmp/zs-resume/studies/1883/data"
	raw, _ := os.ReadFile(root + "/manifest.json")
	var rows []struct {
		Model, Prefix string
		Size          int64
	}
	json.Unmarshal(raw, &rows)
	var inputs []input
	for _, r := range rows {
		b, _ := os.ReadFile(filepath.Join(root, r.Prefix))
		f, e := repGGParse(bytes.NewReader(b), r.Size, repGGLimits{})
		if e != nil {
			panic(e)
		}
		for _, i := range f.Order {
			t := f.Tensors[i]
			g := repGGGeom[t.Type]
			if t.Begin >= int64(len(b)) {
				break
			}
			n := min(min(t.End, int64(len(b)))-t.Begin, 2<<20) / g.Bytes * g.Bytes
			if n >= 1<<20 {
				inputs = append(inputs, input{r.Model + ":" + t.Name, int(g.Bytes), append([]byte(nil), b[t.Begin:t.Begin+n]...)})
				break
			}
		}
	}
	// Selected tensor ranges from full, previously source-verified model files.
	for _, p := range []string{"/tmp/zs-resume/studies/1860/data/stories15M.gguf", "/tmp/zs-resume/studies/1860/data/stories15M-q4_0.gguf", "/tmp/zs-resume/studies/1860/data/stories15M-q8_0.gguf"} {
		f, e := os.Open(p)
		if e != nil {
			panic(e)
		}
		st, _ := f.Stat()
		g, e := repGGParse(f, st.Size(), repGGLimits{})
		if e != nil {
			panic(e)
		}
		seen := map[int64]bool{}
		for _, i := range g.Order {
			t := g.Tensors[i]
			w := repGGGeom[t.Type].Bytes
			n := min(t.Size(), 2<<20) / w * w
			if seen[w] || n < 1<<20 {
				continue
			}
			seen[w] = true
			b := make([]byte, n)
			if _, e = io.ReadFull(io.NewSectionReader(f, t.Begin, n), b); e != nil {
				panic(e)
			}
			inputs = append(inputs, input{filepath.Base(p) + ":" + t.Name, int(w), b})
		}
		f.Close()
	}
	d := "/tmp/zs-resume/studies/1885/data"
	raw, e := os.ReadFile(d + "/manifest.json")
	if e != nil {
		panic(e)
	}
	var res []struct {
		Name, Model, File, SHA256 string
		Width                     int
	}
	json.Unmarshal(raw, &res)
	for _, r := range res {
		b, e := os.ReadFile(d + "/" + r.File)
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != r.SHA256 {
			panic("range identity")
		}
		inputs = append(inputs, input{r.Model + ":" + r.Name, r.Width, b})
	}
	if len(inputs) >= 4 && inputs[2].w == 210 && inputs[3].w == 210 {
		b := append([]byte(nil), inputs[2].b...)
		for i := range b {
			b[i] ^= inputs[3].b[i]
		}
		inputs = append(inputs, input{"LFM2/LFM2.5 token_embd Q6_K XOR", 210, b})
	}
	modes := []int{0, 32, 64, 128, 256, 512, -1}
	for _, r := range inputs {
		for _, win := range []int{4 << 10, 64 << 10, 256 << 10} {
			e := win / r.w
			if e < 1 {
				continue
			}
			ref := repMDPlaneChunks(r.b, r.w, e)
			out := make([]byte, len(r.b))
			want := sha256.Sum256(r.b)
			wire := sha256.Sum256(ref)
			fmt.Printf("case=%q width=%d bytes=%d window=%d plain=%x wire=%x\n", r.name, r.w, len(r.b), win, want, wire)
			for rep := 0; rep < 3; rep++ {
				for j := 0; j < len(modes); j++ {
					k := modes[(rep+j)%len(modes)]
					runtime.GC()
					a := cpu()
					start := time.Now()
					var enc []byte
					for q := 0; q < 3; q++ {
						enc = planeTile(r.b, r.w, e, k)
					}
					pcpu, pwall := cpu()-a, time.Since(start)
					if !bytes.Equal(enc, ref) {
						panic("plane mismatch")
					}
					a = cpu()
					start = time.Now()
					for q := 0; q < 3; q++ {
						decode(out, ref, r.w, e, k)
					}
					dcpu, dwall := cpu()-a, time.Since(start)
					if !bytes.Equal(out, r.b) {
						panic("decode mismatch")
					}
					fmt.Printf("mode=%d rep=%d encode_cpu=%d encode_wall=%d decode_cpu=%d decode_wall=%d\n", k, rep, pcpu, pwall.Nanoseconds(), dcpu, dwall.Nanoseconds())
				}
			}
		}
	}
}
