"""Independent Git read window, decode-state, and replay allocation ablations."""
from pathlib import Path
import sys

src,mode,dst=sys.argv[1:]
s=Path(src).read_text()
def repl(a,b):
 global s
 assert s.count(a)==1,(s.count(a),a)
 s=s.replace(a,b)
if mode in ('ahead','ingest'):
 # Only this caller advances sequentially through entries of one fixed pack
 # body. A random InflateTo retains reset's empty-window semantics.
 repl('zr.reset(p.src, e.ZOff, body, crc32.ChecksumIEEE(d[:i]))',
      'zr.resetPack(p.src, e.ZOff, body, crc32.ChecksumIEEE(d[:i]))')
 marker='func (z *repGTzreader) sync() {'
 repl(marker,'''func (z *repGTzreader) resetPack(r *io.SectionReader, off, end int64, crc uint32) {
	// Bytes already fetched from this pack body are valid on the same
	// forward parse, but the next entry needs its own header CRC.
	if z.r == r && z.end == end && off >= z.pos() && off <= z.next {
		z.i = z.n - int(z.next-off)
		z.h, z.crc = z.i, crc
		return
	}
	z.reset(r, off, end, crc)
}

'''+marker)
if mode in ('flate','ingest'):
 repl('type repGTzreader struct {','''type repGTzreader struct {
	flate io.ReadCloser // owned by this byte reader, never shared between active streams''')
 a=s.index('func repGTinflateZlibFrom('); b=s.index('// InflateTo',a)
 p=s[a:b]
 needle='fr := flate.NewReader(z)\n\tdefer fr.Close()'
 assert p.count(needle)==1
 p=p.replace(needle,'''if z.flate == nil {
		z.flate = flate.NewReader(z)
	} else if err := z.flate.(flate.Resetter).Reset(z, nil); err != nil {
		return 0, repGTcorrupt("inflate reset: %v", err)
	}
	fr := z.flate
	defer fr.Close()''')
 s=s[:a]+p+s[b:]
if mode in ('reserve-copy','ingest'):
 repl('type repGTzreader struct {','''type repGTzreader struct {
	copyBuf []byte // scratch used only while this reader owns an inflate stream''')
 repl('n, err := io.Copy(io.MultiWriter(sink, w), io.LimitReader(fr, want+1))','''if z.copyBuf == nil {
		z.copyBuf = make([]byte, 32<<10)
	}
	n, err := io.CopyBuffer(io.MultiWriter(sink, w), io.LimitReader(fr, want+1), z.copyBuf)''')
if mode in ('typed','replay'):
 repl('func repGitRebuildSeq(meta []byte, pieces []gitEntry, get func([32]byte) ([]byte, error), w io.Writer) error {',
      '''func repGitRebuildSeq(meta []byte, pieces []gitEntry, get func([32]byte) ([]byte, error), w io.Writer) error {
	return repGitRebuildExactSeq(meta, pieces, func(pc gitEntry) ([]byte, error) { return get(pc.sha) }, w)
}

func repGitRebuildExactSeq(meta []byte, pieces []gitEntry, get func(gitEntry) ([]byte, error), w io.Writer) error {''')
 repl('b, err := get(pc.sha)','b, err := get(pc)')
 repl('''pieces := tab
	size := map[[32]byte]int64{}
	for _, e := range tab {
		size[e.sha] = e.size
	}
	fetched := 0
	err = repGitRebuildSeq(meta, pieces, func(id [32]byte) ([]byte, error) {
		fetched++
		return c.getExact([32]byte(id), size[id])''','''pieces := tab
	fetched := 0
	err = repGitRebuildExactSeq(meta, pieces, func(pc gitEntry) ([]byte, error) {
		fetched++
		return c.getExact(pc.sha, pc.size)''')
if mode in ('nocopy','replay'):
 repl('''z = append(z, b...)
			}
		} else {
			return repGTErrUnsupported // plaintext/set forms remain research-only''','''if nz == 1 {
					z = b
				} else {
					z = append(z, b...)
				}
			}
		} else {
			return repGTErrUnsupported // plaintext/set forms remain research-only''')
if mode not in {'ahead','flate','reserve-copy','ingest','typed','nocopy','replay'}:
 raise ValueError(mode)
Path(dst).write_text(s)
