package main

import (
	"crypto/sha256"
	"fmt"
	"github.com/cockroachdb/pebble"
	"os"
	"path/filepath"
)

func must(e error) {
	if e != nil {
		panic(e)
	}
}
func main() {
	body, e := os.ReadFile(os.Args[1])
	must(e)
	for _, v := range []struct {
		name  string
		block int
		codec pebble.Compression
	}{
		{"tiny-snappy", 512, pebble.SnappyCompression}, {"wide-none", 1024, pebble.NoCompression},
	} {
		dir, e := os.MkdirTemp(os.Args[2], v.name+"-")
		must(e)
		opts := &pebble.Options{FormatMajorVersion: pebble.FormatNewest, DisableAutomaticCompactions: true, MemTableSize: 48 << 20, Levels: make([]pebble.LevelOptions, 7)}
		for i := range opts.Levels {
			opts.Levels[i].BlockSize = v.block
			opts.Levels[i].IndexBlockSize = 8192
			opts.Levels[i].TargetFileSize = 64 << 20
			opts.Levels[i].Compression = v.codec
		}
		db, e := pebble.Open(dir, opts)
		must(e)
		bt := db.NewBatch()
		for i := 0; i < 70001; i++ {
			k := []byte(fmt.Sprintf("rides/%04d/member/%07d", i/511, i))
			at := (7919 * i) % (len(body) - 120)
			payload := append([]byte("native/nyc/record/"), body[at:at+64+i%31]...)
			must(bt.Set(k, payload, nil))
			if i%8192 == 0 {
				must(bt.Commit(pebble.NoSync))
				must(bt.Close())
				bt = db.NewBatch()
			}
		}
		must(bt.Commit(pebble.NoSync))
		must(bt.Close())
		must(db.Flush())
		must(db.Close())
		fs, e := filepath.Glob(filepath.Join(dir, "*.sst"))
		must(e)
		if len(fs) != 1 {
			panic(fs)
		}
		p, e := os.ReadFile(fs[0])
		must(e)
		target := filepath.Join(os.Args[3], v.name+".sst")
		must(os.WriteFile(target, p, 0644))
		fmt.Printf("%s\t%d\t%d\t%x\n", filepath.Base(target), v.block, len(p), sha256.Sum256(p))
	}
}
