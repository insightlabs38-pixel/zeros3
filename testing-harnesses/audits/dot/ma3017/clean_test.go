package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestMA3017SignedArchives(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	body := make([][]byte, 3)
	for i := range body {
		body[i], e = os.ReadFile(filepath.Join(os.Getenv("MA2777_ARCHIVES"), fmt.Sprintf("libarchive-3.8.%d.tar.gz", 7+i)))
		mustOK(t, e)
	}
	for i := range 6 {
		mustPutObject(t, s, "b", fmt.Sprintf("p/%d", i), body[i%3], "application/gzip", map[string]string{"id": fmt.Sprint(i)})
	}
	f := df93Server(t, s)
	for i := range 18 {
		ca, cb := f("b", fmt.Sprintf("p/%d", i%6)), f("b", fmt.Sprintf("p/%d", (i*5+3)%6))
		a, e := fetchSourceDescriptor(ca)
		mustOK(t, e)
		b, e := fetchSourceDescriptor(cb)
		mustOK(t, e)
		want := ma3017ReferenceDiff(a, b)
		got, e := diffObjects(ca, cb)
		mustOK(t, e)
		if !reflect.DeepEqual(want, got) {
			t.Fatal("signed diff changed", i)
		}
	}
	t.Log("MA3017 signed diff pairs exact=18")
}
