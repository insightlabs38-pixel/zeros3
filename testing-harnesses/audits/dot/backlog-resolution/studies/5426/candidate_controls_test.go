package main

import (
	"context"
	"testing"
)

func TestNativeDictionaryMemoEviction5426(t *testing.T) {
	m, e := bagMemory(context.Background(), 1<<20, t.TempDir(), 1<<30)
	if e != nil {
		t.Fatal(e)
	}
	d := &bagDictMemo{m: m, dict: &RelDict{B: [][]byte{[]byte("a")}}, e: []bagDictMemoEntry{{key: []byte("native"), hash: 7}}, charged: 128}
	if !m.take(d.charged) {
		t.Fatal("memo charge")
	}
	m.ops = append(m.ops, d)
	before := m.used
	need := m.limit - before + 1
	if e = m.need(need); e != nil || d.charged != 0 || d.e != nil || d.dict == nil {
		t.Fatal("memo eviction", e, d.charged, m.used)
	}
	m.charge(-need)
	d.close()
	m.close()
	if m.used != 0 {
		t.Fatal("memo cleanup", m.used)
	}
}
