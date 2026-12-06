package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func init() { ma109Opaque = os.Getenv("MA109_OPAQUE") == "1" }

func BenchmarkMA109Sections(b *testing.B) {
	for _, p := range ma100Files(b) {
		if !strings.HasSuffix(p, ".dex") {
			continue
		}
		data, e := os.ReadFile(p)
		if e != nil {
			b.Fatal(e)
		}
		f, e := repDXParse(bytes.NewReader(data), int64(len(data)), repDXLimits{})
		if e != nil {
			b.Fatal(e)
		}
		f.Lim.MaxSlots = 4 << 20
		for _, phase := range []string{"debug", "annotations", "opaque"} {
			b.Run(phase+"/"+filepath.Base(p), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					source := &repDXwalkSource{r: bytes.NewReader(data), size: f.Size, lo: -1}
					k := &repDXwalker{data: source, f: f, w: &repDXWalked{}, o: repDXWalkOpts{Offsets: true}, visit: func(repDXSlot) error { return nil }}
					k.cnt = [repDXnumSpaces]uint32{0, f.Hdr.StringIDs, f.Hdr.TypeIDs, f.Hdr.ProtoIDs, f.Hdr.FieldIDs, f.Hdr.MethodIDs, 0}
					for _, span := range f.Spans {
						valid := false
						switch phase {
						case "debug":
							valid = span.Type == repDXTypeDebugInfo
						case "annotations":
							valid = span.Type == repDXTypeAnnotation || span.Type == repDXTypeEncodedArray
						default:
							valid = span.Type == repDXTypeAnnoSet || span.Type == repDXTypeAnnoSetRef || span.Type == repDXTypeAnnoDir
						}
						if valid {
							if e := k.dataItems2(span, phase != "opaque"); e != nil || source.err != nil {
								b.Fatalf("native section: %v %v", e, source.err)
							}
						}
					}
					ma109Sink = k.w
				}
			})
		}
	}
}
