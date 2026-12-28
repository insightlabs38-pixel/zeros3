package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	p, e := os.ReadFile(os.Args[2])
	if e != nil {
		panic(e)
	}
	var rows []struct {
		File           string
		Width, NonNull int
		WireSHA        string `json:"wire_sha"`
		DecodedSHA     string `json:"decoded_sha"`
		Vectors        []string
	}
	if e = json.Unmarshal(p, &rows); e != nil {
		panic(e)
	}
	vectors, values := 0, 0
	for _, x := range rows {
		b, e := os.ReadFile(filepath.Join(os.Args[1], x.File))
		if e != nil {
			panic(e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(b)) != x.WireSHA {
			panic("source")
		}
		p, e := openALP(b, x.Width, x.NonNull, 1<<20)
		if e != nil {
			panic(e)
		}
		all, e := p.all(x.NonNull * x.Width)
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(all)) != x.DecodedSHA {
			panic(fmt.Sprintf("actual full ALP %s %v", x.File, e))
		}
		if len(p.offs) != len(x.Vectors) {
			panic("vector count")
		}
		for i, w := range x.Vectors {
			v, e := p.vector(i, p.vs*p.width)
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(v)) != w {
				panic(fmt.Sprintf("actual random vector %s %d %v", x.File, i, e))
			}
			vectors++
		}
		if _, e = p.all(x.NonNull*x.Width - 1); e == nil {
			panic("decode budget")
		}
		if _, e = p.vector(-1, 1<<20); e == nil {
			panic("negative index")
		}
		if _, e = openALP(b, x.Width, x.NonNull, 0); e == nil {
			panic("value budget")
		}
		q, e := openALP(b[:len(b)-1], x.Width, x.NonNull, 1<<20)
		if e == nil {
			if _, e = q.all(x.NonNull * x.Width); e == nil {
				panic("truncated vector accepted")
			}
		}
		values += x.NonNull
	}
	fmt.Printf("actual official ALP pages=%d vectors=%d nonnull=%d exact complete and every selected vector\n", len(rows), vectors, values)
}
