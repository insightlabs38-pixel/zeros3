package main

import (
	"bytes"
	"fmt"
	"testing"
)

func TestMA1753CopyClosureKeepsLegacyAndGrouped(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	old, oldT := agWanted, agTargetBytes
	defer func() { agWanted, agTargetBytes = old, oldT }()
	for _, grouped := range []bool{false, true} {
		t.Run(fmt.Sprint(grouped), func(t *testing.T) {
			agWanted, agTargetBytes = grouped, 8<<10
			l := b5Family(t)
			defer l.close()
			m := l.man("k/v0")
			ok, e := l.s.authAvailable(m)
			mustOK(t, e)
			if !ok {
				t.Fatal("native authority closure not exercised")
			}
			_, _, e = l.s.CopyObject(CopyObjectRequest{SrcBucket: "b", SrcKey: "k/v0", DstBucket: "b", DstKey: "copied"})
			mustOK(t, e)
			want := l.want["k/v0"]
			actual := l.read("copied", byteRange{0, int64(len(want)) - 1})
			if !bytes.Equal(actual, want) {
				t.Fatal("ordinary copy differs")
			}
			l.want["copied"] = want
			l.close()
			l.open()
			l.exact("reopened copy")
		})
	}
}
