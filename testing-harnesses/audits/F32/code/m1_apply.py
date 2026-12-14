#!/usr/bin/env python3
"""m1_apply.py ZEROS3_GO: applies the F32 M1 research patch (packed optimize outputs, off by default) in place."""
import sys
p=sys.argv[1]; s=open(p).read()
def rep(old,new):
    global s
    assert s.count(old)==1, old[:80]
    s=s.replace(old,new)
rep('''	b := g.s.newCASBatch()
	defer b.Abort()
	var off int64
	for _, c := range nd.obj.man.Chunks {
		sum, _ := decodeHexSHA256(c.SHA256)
		if n, err := g.s.casStat(sum); err != nil || n != c.Length {
			data := make([]byte, c.Length)
			if _, err := nd.canon.File.ReadAt(data, off); err != nil {
				return err
			}
			got, err := b.Add(data)
			if err != nil {
				return err
			}
			if got != sum {
				return fmt.Errorf("%w: canonical chunk at %d", errAuthMismatch, off)
			}
		}''','''	b := g.s.authOutSink(nd.obj.man.TotalLength)
	defer b.Abort()
	var off int64
	for _, c := range nd.obj.man.Chunks {
		sum, _ := decodeHexSHA256(c.SHA256)
		if n, err := g.s.casStat(sum); err != nil || n != c.Length {
			data := make([]byte, c.Length)
			if _, err := nd.canon.File.ReadAt(data, off); err != nil {
				return err
			}
			if sha256.Sum256(data) != sum {
				return fmt.Errorf("%w: canonical chunk at %d", errAuthMismatch, off)
			}
			if err := b.Put(sum, data); err != nil {
				return err
			}
		}''')
rep('''	b := g.s.newCASBatch()
	defer b.Abort()
	var ps []authPiece
	off := 0
	for _, end := range ends {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		sum, err := b.Add(blob[off:end])
		if err != nil {
			return nil, err
		}''','''	b := g.s.authOutSink(int64(len(blob)))
	defer b.Abort()
	var ps []authPiece
	off := 0
	for _, end := range ends {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		sum := sha256.Sum256(blob[off:end])
		if err := b.Put(sum, blob[off:end]); err != nil {
			return nil, err
		}''')
rep('''func (l looseSink) Abort()       { l.b.Abort() }
''','''func (l looseSink) Abort()       { l.b.Abort() }

// F32 (research, off by default): authority optimize writes the components it constructs itself, canonical
// stream chunks and delta envelope pieces, as loose uncompressed CAS files, which only an offline `compact`
// ever packs. With authPackedOutputs they stream into hot packs through the ingest pack sink with adaptive
// DEFLATE records (the codec compact and repack use), so the online store realizes what the plan priced.
// New content only: nothing is moved or deleted, the publication and GC protocol is the ingest one (mpin,
// presence check, pack verified before it is published, remainder below the flush minimum stays loose).
var authPackedOutputs = os.Getenv("ZEROS3_AUTH_PACKED_OUTPUTS") == "1"

// authOutSink is the sink for components an optimize pass constructs; size is about how much it may write.
func (s *Store) authOutSink(size int64) chunkSink {
	if !authPackedOutputs {
		return looseSink{s.newCASBatch()}
	}
	p := s.newPackSink(size)
	p.comp = newPackCompressor()
	return p
}
''')
open(p,'w').write(s)
