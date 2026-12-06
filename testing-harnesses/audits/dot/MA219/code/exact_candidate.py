from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('var ma219LazyDiag')
b=s.index('func bundleReadFull(',a)
s=s[:a]+'''// bundleReadChunkPayload formats the record identity only after failed reads.
func bundleReadChunkPayload(r io.Reader, p []byte, sum [32]byte) error {
	if _, err := io.ReadFull(r, p); err != nil {
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			return bundleErr("truncated chunk %x payload", sum)
		}
		return err
	}
	return nil
}

// bundleChunkScratch grows only to cover checked record lengths, retaining
// its storage for the stream without eagerly allocating buffers for base refs
// and raw chunks. Reserve geometrically within the existing chunk limit.
func bundleChunkScratch(b []byte, n int) []byte {
	if cap(b) >= n {
		return b[:n]
	}
	return make([]byte, n, min(cdcMaxChunkSize, max(n, max(4096, cap(b)*2))))
}

'''+s[b:]
assert s.count('bufio.NewReaderSize(r, ma219ReadBuffer)')==2
s=s.replace('bufio.NewReaderSize(r, ma219ReadBuffer)','bufio.NewReaderSize(r, 1<<20)')
a='''	var payload, decoded []byte
	if !ma219LazyScratch {
		payload = make([]byte, cdcMaxChunkSize)
		decoded = make([]byte, cdcMaxChunkSize)
	}'''
assert s.count(a)==2
s=s.replace(a,'	var payload, decoded []byte')
a='''		if ma219LazyScratch {
			payload = ma219EnsureScratch(payload, int(stored))
			if codec != bundleCodecRaw {
				decoded = ma219EnsureScratch(decoded, int(logical))
			}
		}
		if err := ma219ChunkRead(hr, payload[:stored], sum); err != nil {'''
b='''		payload = bundleChunkScratch(payload, int(stored))
		if codec != bundleCodecRaw {
			decoded = bundleChunkScratch(decoded, int(logical))
		}
		if err := bundleReadChunkPayload(hr, payload, sum); err != nil {'''
assert s.count(a)==2
s=s.replace(a,b)
assert 'ma219' not in s
Path(sys.argv[2]).write_text(s)
