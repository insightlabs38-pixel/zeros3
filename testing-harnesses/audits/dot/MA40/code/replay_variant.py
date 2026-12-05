"""Give the range and whole replay frames exact-triplet scratch, without changing readers."""
from pathlib import Path
import sys
from variants import change
s=Path(sys.argv[1]).read_text()
a='func (m *repZSmatchModel) decode(r io.ByteReader, v *repZSblockView, n int) ([]repZSseqRec, error) {'
s=change(s,a+'\n\ttrip := make([]repZSseqRec, n)',a.replace('n int','trip []repZSseqRec'))
a='func repZSreadTriples(r io.ByteReader, n int) ([]repZSseqRec, error) {\n\ttrip := make([]repZSseqRec, n)'
s=change(s,a,'''func repZSreadTriples(r io.ByteReader, n int) ([]repZSseqRec, error) {
	return repZSreadTriplesInto(r, make([]repZSseqRec, n))
}

func repZSreadTriplesInto(r io.ByteReader, trip []repZSseqRec) ([]repZSseqRec, error) {''')
# This unit's only model decode call is part of replay, not parsing.
s=change(s,'''model *repZSmatchModel
	bmax  int''','''model *repZSmatchModel
	bmax  int
	trip  []repZSseqRec''')
s=change(s,'''if k.NSeq > 0 {
			if k.Model {''','''if k.NSeq > 0 {
			n := int(k.NSeq)
			if cap(rf.trip) < n {
				rf.trip = make([]repZSseqRec, n, max(n, 2*cap(rf.trip)))
			} else {
				rf.trip = rf.trip[:n]
			}
			if k.Model {''')
s=change(s,'rf.model.decode(units, v, int(k.NSeq))','rf.model.decode(units, v, rf.trip)')
s=change(s,'repZSreadTriples(units, int(k.NSeq))','repZSreadTriplesInto(units, rf.trip)')
Path(sys.argv[2]).write_text(s)
