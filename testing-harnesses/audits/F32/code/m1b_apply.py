"""m1b_apply.py: POST-HOC extension of M1 (after the held-out run): repStageMem (B10 splice components) also
writes through authOutSink, so ZEROS3_AUTH_PACKED_OUTPUTS=1 covers the third loose writer found on c-parquet."""
import sys
p = sys.argv[1]; s = open(p).read()
old = """	b := s.newCASBatch()
	defer b.Abort()
	for _, c := range cl.chunks {
		sum, _ := decodeHexSHA256(c.SHA256)
		if n, err := s.casStat(sum); err == nil && n == c.Length {
			continue
		}
		data, ok := mem[sum]
		if !ok || int64(len(data)) != c.Length {
			return fmt.Errorf("%w: component %x of the plan is not held", errAuthMismatch, sum[:6])
		}
		if got, err := b.Add(data); err != nil || got != sum {
			return cmp.Or(err, fmt.Errorf("%w: staged component digest", errAuthMismatch))
		}
	}
	return b.Flush()"""
new = """	var total int64
	for _, c := range cl.chunks {
		total += c.Length
	}
	b := s.authOutSink(total)
	defer b.Abort()
	for _, c := range cl.chunks {
		sum, _ := decodeHexSHA256(c.SHA256)
		if n, err := s.casStat(sum); err == nil && n == c.Length {
			continue
		}
		data, ok := mem[sum]
		if !ok || int64(len(data)) != c.Length {
			return fmt.Errorf("%w: component %x of the plan is not held", errAuthMismatch, sum[:6])
		}
		if sha256.Sum256(data) != sum {
			return fmt.Errorf("%w: staged component digest", errAuthMismatch)
		}
		if err := b.Put(sum, data); err != nil {
			return err
		}
	}
	return b.Flush()"""
assert s.count(old) == 1, "anchor"
open(p, "w").write(s.replace(old, new))
