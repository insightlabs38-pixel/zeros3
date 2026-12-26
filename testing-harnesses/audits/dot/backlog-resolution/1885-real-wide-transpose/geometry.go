package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	root := "/tmp/zs-resume/studies/1883/data"
	raw, _ := os.ReadFile(root + "/manifest.json")
	var rows []struct {
		Model, Prefix string
		Size          int64
	}
	json.Unmarshal(raw, &rows)
	for _, r := range rows {
		b, _ := os.ReadFile(filepath.Join(root, r.Prefix))
		f, e := repGGParse(bytes.NewReader(b), r.Size, repGGLimits{})
		if e != nil {
			panic(e)
		}
		fmt.Println(r.Model)
		seen := map[int64]bool{}
		for _, i := range f.Order {
			t := f.Tensors[i]
			g := repGGGeom[t.Type]
			if t.End-t.Begin >= 65536 && !seen[g.Bytes] {
				seen[g.Bytes] = true
				fmt.Println(g.Name, g.Bytes, t.Name, t.Begin, t.End, min(t.End, int64(len(b)))-t.Begin)
			}
		}
	}
}
