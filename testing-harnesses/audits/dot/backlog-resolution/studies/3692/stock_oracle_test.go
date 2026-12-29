package main
import ("context";"io";"crypto/sha256")
func fsVerityBuildMappedStock3692(ctx context.Context, r io.ReaderAt, g fsVerityGeometry, salt []byte, write func([]byte, int64) error, spans [][2]int64, sparse bool) (root [64]byte, flat [32]byte, readBytes, zeroBytes int64, err error) {
	padded := g.paddedSalt(salt)
	h := g.hash()
	fh := sha256.New()
	levels := make([]fsVerityLevel, len(g.counts))
	for i := range levels {
		levels[i].buf = make([]byte, g.block)
	}
	roots := 0
	var push func(int, [64]byte) error
	var flush func(int) error
	flush = func(i int) error {
		l := &levels[i]
		if l.used == 0 {
			return nil
		}
		if l.written >= g.counts[i] {
			return fsVerityBad("tree level overflow")
		}
		if e := write(l.buf, g.offsets[i]+l.written*g.block); e != nil {
			return e
		}
		sum := fsVeritySum(h, padded, l.buf)
		clear(l.buf)
		l.used = 0
		l.written++
		return push(i+1, sum)
	}
	push = func(i int, sum [64]byte) error {
		if i == len(levels) {
			root = sum
			roots++
			if roots != 1 {
				return fsVerityBad("multiple root digests")
			}
			return nil
		}
		l := &levels[i]
		copy(l.buf[l.used:], sum[:g.digest])
		l.used += g.digest
		if l.used == g.block {
			return flush(i)
		}
		return nil
	}
	batch := max(g.block, (int64(1)<<20)/g.block*g.block)
	buf := make([]byte, batch)
	var zero []byte
	var zd [64]byte
	si := 0
	for at := int64(0); at < g.size; {
		if e := ctx.Err(); e != nil {
			return root, flat, readBytes, zeroBytes, e
		}
		limit := g.size
		hole := false
		if sparse {
			for si < len(spans) && at >= spans[si][1] {
				si++
			}
			if si == len(spans) {
				hole = true
			} else if at < spans[si][0] {
				hole = true
				limit = spans[si][0]
			} else {
				limit = spans[si][1]
			}
		}
		n := min(batch, limit-at)
		if n <= 0 {
			return root, flat, readBytes, zeroBytes, fsVerityBad("extent coverage")
		}
		if hole {
			if zero == nil {
				zero = make([]byte, batch)
				zd = fsVeritySum(h, padded, zero[:g.block])
			}
			fh.Write(zero[:n])
			for j := int64(0); j < n; j += g.block {
				if e := push(0, zd); e != nil {
					return root, flat, readBytes, zeroBytes, e
				}
			}
			zeroBytes += n
		} else {
			if e := fsVerityRead(r, buf[:n], at); e != nil {
				return root, flat, readBytes, zeroBytes, e
			}
			fh.Write(buf[:n])
			rounded := (n + g.block - 1) / g.block * g.block
			clear(buf[n:rounded])
			for j := int64(0); j < rounded; j += g.block {
				if e := push(0, fsVeritySum(h, padded, buf[j:j+g.block])); e != nil {
					return root, flat, readBytes, zeroBytes, e
				}
			}
			readBytes += n
		}
		at += n
	}

	for i := range levels {
		if e := flush(i); e != nil {
			return root, flat, readBytes, zeroBytes, e
		}
		if levels[i].written != g.counts[i] {
			return root, flat, readBytes, zeroBytes, fsVerityBad("incomplete level")
		}
	}
	if g.size > 0 && roots != 1 {
		return root, flat, readBytes, zeroBytes, fsVerityBad("missing root")
	}
	fh.Sum(flat[:0])
	return root, flat, readBytes, zeroBytes, nil
}

