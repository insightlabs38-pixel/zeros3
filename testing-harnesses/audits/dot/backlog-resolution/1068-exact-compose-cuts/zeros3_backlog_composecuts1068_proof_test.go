package main

import (
	"context"
	"io"
)

func (s *Store) proveIntoCuts1068(ctx context.Context, rec *authRecord, pins map[[32]byte]*authRecord, sink chunkSink, out *declaredObject, cuts func(int64) int64) error {
	pr, pw := io.Pipe()
	proof := make(chan error, 1)
	go func() {
		_, _, err := s.authProveWithOutput(ctx, rec, pins, 0, pw)
		pw.CloseWithError(err) // nil: end of the stream
		proof <- err
	}()
	opt := ingestOptions{size: rec.Size, noObject: true, sink: sink, cuts: cuts}
	if sink == nil {
		opt.expected = &xdBaseRef{SHA: rec.SHA, Size: rec.Size} // no chunk is published before the digest is right
	}
	ing, err := s.ingestStream(pr, true, opt)
	pr.CloseWithError(errAuthMismatch) // the prover stops if the reader did
	if perr := <-proof; perr != nil {
		err = perr
	}
	if err == nil && ing.size != rec.Size {
		err = errAuthMismatch
	}
	out.chunks, out.md5 = ing.chunks, ing.etagMD5
	return err
}
