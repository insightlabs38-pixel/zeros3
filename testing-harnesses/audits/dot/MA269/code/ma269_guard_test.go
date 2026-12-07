package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestMA269CacheChargesArrayCapacity(t *testing.T) {
	z := &servedManifest{man: manifestV1{ManifestUUID: "own"}, sums: make([]byte, 32, 4096), ends: make([]int64, 1, 128)}
	z.charge()
	if z.cost != 768+4096+8*128+3 {
		t.Fatal(z.cost)
	}
	c := newManifestCache(4096 * manifestCacheShards)
	for i := 0; i < 3; i++ {
		k := [32]byte{byte(i * manifestCacheShards)}
		_, e := c.get(k, "own", func() (*servedManifest, error) { return z, nil })
		if e != nil {
			t.Fatal(e)
		}
	}
	if c.stats().Entries != 0 || c.stats().Oversize != 3 {
		t.Fatal(c.stats())
	}
}
func TestMA269PreservesNativeJSONFallback(t *testing.T) {
	rows := []chunkRef{{fmt.Sprintf("%x", sha256.Sum256([]byte("fixture"))), 7}}
	m := buildManifestV1FromRefs(rows, 7, [32]byte{}, "tag", "text/plain", map[string]string{"long": strings.Repeat("[]", 32768)})
	m.ManifestUUID = "00000000-0000-7000-8000-000000000269"
	good, e := json.Marshal(m)
	if e != nil {
		t.Fatal(e)
	}
	cases := [][]byte{good, good[:len(good)-1], bytes.Replace(good, []byte(`"length":7`), []byte(`"length": 7`), 1), bytes.Replace(good, []byte(`,"object_sha256":`), []byte(`,"chunks":[],"object_sha256":`), 1), []byte(`{"chunks":[{"sha256":"x","length":7}`)}
	for _, b := range cases {
		h := sha256.Sum256(b)
		a, e := parse269(b, m.ManifestUUID, h, 0)
		c, g := parseServedManifest(b, m.ManifestUUID, h)
		if fmt.Sprint(e) != fmt.Sprint(g) {
			t.Fatal(e, g)
		}
		if e == nil && (!reflect.DeepEqual(a.man, c.man) || !bytes.Equal(a.sums, c.sums) || !reflect.DeepEqual(a.ends, c.ends)) {
			t.Fatal("parsed projection changed")
		}
	}
}
