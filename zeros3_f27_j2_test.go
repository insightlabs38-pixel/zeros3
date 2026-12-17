package main

import (
	"encoding/binary"
	"hash/crc32"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestF27J2SealedUnknownRecordTypeFailsClosed (F27 P4, adopted by DF73) asks of the grouped journal
// what TestJournal_GenuinelyUnknownRecordTypeStillFailsClosed asks of the
// ungrouped one: a record type this build does not know stops the open. The
// group carrying it is sealed, so it was written whole by some build and must
// not be cut off as an interrupted final group. The same group with its last
// bytes missing is still a torn tail and opens, as before.
func TestF27J2SealedUnknownRecordTypeFailsClosed(t *testing.T) {
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	for _, torn := range []bool{false, true} {
		dir := t.TempDir()
		s, err := OpenStore(dir)
		mustOK(t, err)
		mustOK(t, s.CreateBucket("b"))
		if s.journal.group == nil {
			t.Fatal("store is not grouped")
		}
		pos := *s.journal.group
		mustOK(t, s.Close())

		payload := []byte(`{"bogus":true}`)
		fr := make([]byte, journalHeaderSize)
		copy(fr[0:4], journalMagic)
		binary.BigEndian.PutUint16(fr[4:6], journalFrameVersion)
		fr[6] = 200 // no build has defined this type
		binary.BigEndian.PutUint64(fr[8:16], pos.sequence+1)
		binary.BigEndian.PutUint32(fr[16:20], uint32(len(payload)))
		fr = append(fr, payload...)
		fr = binary.BigEndian.AppendUint32(fr, crc32.Checksum(fr, castagnoliTable))
		g, _ := journalSealGroup(append(make([]byte, journalGroupBegin), fr...), pos, 1)
		if torn {
			g = g[:len(g)-7]
		}

		p := filepath.Join(dir, "journal", "visibility.log")
		f, err := os.OpenFile(p, os.O_WRONLY|os.O_APPEND, 0)
		mustOK(t, err)
		_, err = f.Write(g)
		mustOK(t, err)
		mustOK(t, f.Close())
		want := pos.end + int64(len(g))

		s2, err := OpenStore(dir)
		fi, serr := os.Stat(p)
		mustOK(t, serr)
		if torn {
			if err != nil {
				t.Fatalf("torn group: open refused: %v", err)
			}
			mustOK(t, s2.Close())
			continue
		}
		if err == nil {
			s2.Close()
			t.Fatalf("sealed group with an unknown record type was accepted (journal %d -> %d bytes)", want, fi.Size())
		}
		if !strings.Contains(err.Error(), "unknown record type 200") {
			t.Fatalf("refusal does not name the record type: %v", err)
		}
		if fi.Size() != want {
			t.Fatalf("refused open still changed the journal: %d -> %d bytes", want, fi.Size())
		}
	}
}
