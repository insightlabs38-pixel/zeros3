from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def edit(s,a,b,n=1):
    assert s.count(a)==n,(a,s.count(a))
    return s.replace(a,b)
if sys.argv[3] in ("raw","both"):
    s=edit(s,'func (p *bundleRecordPipe) slot(stored, logical uint32)',
                'func (p *bundleRecordPipe) slot(stored, logical uint32, codec byte)')
    s=edit(s,'''	r.payload = r.payload[:stored]
	if cap(r.buf) < int(logical) {''','''	r.payload = r.payload[:stored]
	// Raw chunks verify in the payload buffer itself. Charge the same
	// conservative inflight bytes but do not allocate unused decode scratch.
	if codec != packCodecRaw && cap(r.buf) < int(logical) {''')
    s=edit(s,'pipe.slot(stored, logical)','pipe.slot(stored, logical, codec)',2)
    s=edit(s,'pipe.slot(0, 0)','pipe.slot(0, 0, packCodecRaw)')
if sys.argv[3] in ("labels","both"):
    a=s.index('// bundleReadN reads')
    s=s[:a]+'''// readBundleChunkPayload formats the digest only if a record is short.
func readBundleChunkPayload(r io.Reader, dst []byte, sum [32]byte) error {
	if _, err := io.ReadFull(r, dst); err != nil {
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			return bundleErr("truncated chunk %x payload", sum)
		}
		return err
	}
	return nil
}

'''+s[a:]
    s=edit(s,'bundleReadFull(hr, r.payload, fmt.Sprintf("chunk %x payload", sum))',
                'readBundleChunkPayload(hr, r.payload, sum)',2)
Path(sys.argv[2]).write_text(s)
