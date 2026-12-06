package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ma108ReserveCount(f *repDXFile) int {
	n := 0
	for _, span := range f.Spans {
		switch span.Type {
		case repDXTypeTypeList,
			repDXTypeClassData, repDXTypeCode, repDXTypeDebugInfo, repDXTypeAnnotation, repDXTypeEncodedArray, repDXTypeAnnoSet, repDXTypeAnnoSetRef, repDXTypeAnnoDir:
			n += int(span.Count)
		}
	}
	return n
}

func TestMA108NativeShape(t *testing.T) {
	for _, path := range ma100Files(t) {
		if !strings.HasSuffix(path, ".dex") {
			continue
		}
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		f, e := repDXParse(bytes.NewReader(b), int64(len(b)), repDXLimits{})
		if e != nil {
			t.Fatal(e)
		}
		f.Lim.MaxSlots = 4 << 20
		classes, short4, members, code, withTries, units := 0, 0, 0, 0, 0, 0
		ma108Class = func(w int64, n [4]uint32) {
			classes++
			if w == 4 {
				short4++
			}
			for _, k := range n {
				members += int(k)
			}
		}
		ma108Code = func(n, tr uint32) {
			code++
			units += int(n)
			if tr > 0 {
				withTries++
			}
		}
		w, e := repDXWalkAtVisit(f, bytes.NewReader(b), repDXWalkOpts{Offsets: true, Debug: true}, func(repDXSlot) error { return nil })
		ma108Class, ma108Code = nil, nil
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("shape108\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d", filepath.Base(path), len(b), classes, short4, members, code, withTries, units, len(w.Items), cap(w.Items), ma108ReserveCount(f))
	}
}
