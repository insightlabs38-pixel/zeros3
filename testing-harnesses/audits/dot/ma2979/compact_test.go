package main

import (
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestMA2979ExactCanonicalLoosePaths(t *testing.T) {
	root, e := os.MkdirTemp(filepath.Join("..", "tmp"), "df92-canonical-path.")
	mustOK(t, e)
	defer os.RemoveAll(root)
	var fs syscall.Statfs_t
	mustOK(t, syscall.Statfs(root, &fs))
	if fs.Type != 0xef53 {
		t.Fatal("requires native ext4")
	}
	s := &Store{root: root}
	var a, b, c, d [32]byte
	a[0], a[1], a[2] = 0xab, 0x12, 0xcd
	b[0], b[1], b[2] = 0xab, 0x34, 0xcd
	c[0], c[1] = 0xee, 0x78
	d[0], d[1] = 0x7a, 0xbc
	p := s.chunkPath(a)
	misplaced := filepath.Join(filepath.Dir(p), hex.EncodeToString(b[:]))
	nested := filepath.Join(root, "chunks", "ab", "12", "nested", hex.EncodeToString(c[:]))
	extra := filepath.Join(root, "chunks", hex.EncodeToString(d[:]))
	uppercase := filepath.Join(filepath.Dir(p), strings.ToUpper(filepath.Base(p)))
	for _, name := range []string{p, misplaced, nested, extra, uppercase} {
		mustOK(t, os.MkdirAll(filepath.Dir(name), 0755))
		mustOK(t, os.WriteFile(name, []byte("fixture"), 0644))
	}
	get := func(want func(byte) bool) ([256]map[[32]byte]struct{}, [257]map[string][32]byte) {
		canon, odd, _, _, _, e := s.looseList(want)
		mustOK(t, e)
		return canon, odd
	}
	files, odd := get(nil)
	_, ok := files[0xab][a]
	if !ok || len(files[0xab]) != 1 || len(odd[0xab]) != 2 ||
		odd[0xab][misplaced] != b || odd[0xab][nested] != c ||
		len(odd[256]) != 1 || odd[256][extra] != d {
		t.Fatal("native path classification differs")
	}
	for _, names := range odd {
		if _, ok := names[uppercase]; ok {
			t.Fatal("uppercase name accepted")
		}
	}
	files, odd = get(func(b byte) bool { return b != 0xab })
	if len(files[0xab])+len(odd[0xab]) != 0 || odd[256][extra] != d {
		t.Fatal("shard rotation classification differs")
	}
	s.chunksDir = filepath.Join(root, "different", "chunks")
	files, odd = get(nil)
	if len(files[0xab]) != 0 || len(odd[0xab]) != 3 || odd[0xab][p] != a ||
		odd[0xab][misplaced] != b || odd[0xab][nested] != c || odd[256][extra] != d {
		t.Fatal("nondefault root fallback differs")
	}
	t.Log("MA2979 exact path classes=5")
}
