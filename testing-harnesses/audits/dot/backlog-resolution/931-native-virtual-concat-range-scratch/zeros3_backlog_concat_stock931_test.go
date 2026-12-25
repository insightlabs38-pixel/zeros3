package main

import "io"

func concatLargeRangeStock931(c *repCall, m *repMember, pos, off, end int64, w io.Writer) error {
	lo, hi := max(off-pos, 0), min(end-pos, m.Size)
	buf := make([]byte, 64<<10)
	for at := lo; at < hi; {
		n := int(min(int64(len(buf)), hi-at))
		if err := repReadFull(c.env.Src, m.SHA, buf[:n], at); err != nil {
			return err
		}
		if _, err := w.Write(buf[:n]); err != nil {
			return err
		}
		at += int64(n)
	}
	return nil
}
