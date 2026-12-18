package main

import (
	"errors"
	"testing"
)

func TestConsolidationNamespaceSeekPreservesPendingError(t *testing.T) {
	sentinel := errors.New("test pending namespace read error")
	v := &nsView[*objectEntry]{base: &nsTableIter{err: sentinel}}
	prior := v.base
	v.seek("bucket\x00later")
	if v.base != prior || !errors.Is(v.err, sentinel) || v.next() {
		t.Fatalf("seek lost pending error: err=%v", v.err)
	}
}
