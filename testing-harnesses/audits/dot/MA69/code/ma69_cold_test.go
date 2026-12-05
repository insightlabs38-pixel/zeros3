package main

import "testing"

func BenchmarkMA69ColdTable(b *testing.B) {
	dir, fs := ma69Fixtures(b)
	for _, ca := range fs {
		if ca.Name != "linux-amd64-v2-linked" && ca.Name != "windows-amd64-v2-stripped" && ca.Name != "gofmt-holdout" {
			continue
		}
		raw := ma69Bytes(b, dir, ca)
		s, r, c, _, e := ma69Build(b, raw)
		if e != nil {
			b.Fatal(e)
		}
		env, call, body := ma69Env(b, s, r, c)
		env.Cache = nil
		b.Run(ca.Name, func(b *testing.B) {
			body.reset()
			b.ReportAllocs()
			for b.Loop() {
				if _, _, e := exeLoad(call); e != nil {
					b.Fatal(e)
				}
			}
			b.ReportMetric(float64(body.bytes.Load())/float64(b.N), "body_B/op")
		})
	}
}
func BenchmarkMA69ParseImage(b *testing.B) {
	dir, fs := ma69Fixtures(b)
	for _, ca := range fs {
		if ca.Name != "linux-amd64-v2-linked" && ca.Name != "windows-amd64-v2-stripped" && ca.Name != "gofmt-holdout" {
			continue
		}
		raw := ma69Bytes(b, dir, ca)
		goal, e := exeParse(raw)
		if e != nil {
			b.Fatal(e)
		}
		b.Run(ca.Name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				im, e := exeParse(raw)
				if e != nil || len(im.units) != len(goal.units) {
					b.Fatalf("parser drift %v", e)
				}
			}
		})
	}
}
