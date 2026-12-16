package main

import (
	"bytes"
	"crypto/sha256"
	"sync/atomic"
	"testing"
)

var ma4208Mode, ma4208Offers, ma4208Applied atomic.Int32

func TestMA4208Bounds(t *testing.T) {
	raw := bytes.Repeat([]byte{0xab, 0x42, 0xcd}, (2*xdPieceSize+20)/3)
	q := &ma4208Quote{}
	for i := 0; i < len(raw); {
		n := min(1237, len(raw)-i)
		got, err := q.Write(raw[i:i+n])
		if got != n || err != nil { t.Fatalf("fragmented write %d %v",got,err) }
		i += n
	}
	p, e := q.w.finish()
	mustOK(t,e)
	if len(p)!=3 || q.n!=int64(len(raw)) {t.Fatal(q.n,len(p))}
	for i,x:=range p {
		a,b:=i*xdPieceSize,min((i+1)*xdPieceSize,len(raw))
		if x.SHA!=sha256.Sum256(raw[a:b])||x.Len!=int64(b-a){t.Fatal("fixed auth pieces differ",i)}
	}
	q.n=ma4208Bytes
	if n,e:=q.Write([]byte{1}); n!=1||e!=nil||!q.capped||q.w.ps!=nil||q.w.buf!=nil {t.Fatal("cap retained scratch")}
}
