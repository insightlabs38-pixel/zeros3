package main

import (
	"bytes"
	"errors"
	"testing"
)

func TestMA3097DefiniteNoWrite(t *testing.T) {
	df56Writer(t, true)
	s, dir := newBucketStore(t)
	if !s.txnOn() {
		t.Fatal("fixture requires transactional publication")
	}
	before := s.txnUnits.Load()
	// Internal sizing control only: the synthetic buffer is rejected
	// before its bytes or other segment data can be inspected.
	tail := make([]byte, txnTailBytes)
	f, e := s.commitTxn(nil, make([]byte, maxPackedChunkBytes), 0, 1, 1, tail)
	var absent *segWriteUndone
	if f != nil || !errors.As(e, &absent) || s.txnUnits.Load() != before {
		t.Fatal("preflight did not prove absence before submission", e)
	}
	s.journal.mu.Lock()
	beforeOffset, beforeSeq := s.journal.writeOffset, s.journal.nextSeq
	s.journal.mu.Unlock()
	// Exercise the real Journal classification using a small pending
	// record and the internal preflight result. No oversized record is
	// ever submitted to a segment or emitted to visibility.log.
	frames := []journalFrameIn{{recType: recordTypeCreateBucket, payload: []byte(`{"bucket":"not-written"}`)}}
	_, e = s.journal.appendFramesWith(frames, func(_ []byte, off int64, first uint64, n int, tail []byte) (func(bool), error) {
		return s.commitTxn(nil, make([]byte, maxPackedChunkBytes), off, first, n, tail)
	})
	s.journal.mu.Lock()
	stayed := s.journal.writeOffset == beforeOffset && s.journal.nextSeq == beforeSeq && s.journal.poisoned == nil
	s.journal.mu.Unlock()
	if !errors.As(e, &absent) || !stayed || s.txnUnits.Load() != before {
		t.Fatal("definite preflight refusal changed healthy journal state", e)
	}
	if _, e := s.PutObject("b", "supported", []byte("checked valid publication"), "", nil); e != nil {
		t.Fatal(e)
	}
	if s.txnUnits.Load() != before+1 {
		t.Fatal("rejection affected next valid write")
	}
	_, data, e := s.GetObject("b", "supported")
	if e != nil || !bytes.Equal(data, []byte("checked valid publication")) {
		t.Fatal("valid object changed", e)
	}
	if e := s.Close(); e != nil {
		t.Fatal(e)
	}
	re := df56Check(t, dir, map[string][]byte{"supported": []byte("checked valid publication")})
	re.Close()
	t.Log("MA3097 exact definite-not-written guard and healthy next unit")
}
