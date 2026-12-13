from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) verifyBodiesDeep(');b=s.index('// bodyProofBytes is',a)
part=s[a:b]
before='''		i := order[k]
		ctx := s.newAuthScanCtx()
		defer ctx.close()
		ctx.vp = pool
		if rec := jobs[i].rec; rec != nil {
			ctx.sizeForProof(rec.Size)
			ctx.pieceCap = authScanPieceBytes
			if rec.Size > authWindowMin {
				wide <- struct{}{}
				defer func() { <-wide }()
			}
			defer held.acquire(bodyProofBytes(rec))()
		}'''
after='''		i := order[k]
		rec := jobs[i].rec
		if rec != nil {
			if rec.Size > authWindowMin {
				wide <- struct{}{}
				defer func() { <-wide }()
			}
			defer held.acquire(bodyProofBytes(rec))()
		}
		// A context and its prefetches own the charged bytes until close
		// finishes. Register close after admission so it runs first.
		ctx := s.newAuthScanCtx()
		defer ctx.close()
		ctx.vp = pool
		if rec != nil {
			ctx.sizeForProof(rec.Size)
			ctx.pieceCap = authScanPieceBytes
		}'''
assert part.count(before)==1
part=part.replace(before,after)
Path(sys.argv[2]).write_text(s[:a]+part+s[b:])
