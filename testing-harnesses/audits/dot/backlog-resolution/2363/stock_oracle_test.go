package main
import("bytes";"slices")
func (w *consumeLines) stockWrite2363(b []byte) (int, error) {
	n := len(b)
	if len(w.carry) > 0 {
		b = append(w.carry, b...)
		w.carry = nil
	}
	end := w.at + int64(len(w.pend))
	for len(b) > 0 {
		i := bytes.IndexByte(b, '\n')
		if i < 0 {
			w.carry = slices.Clone(b)
			break
		}
		if w.stop > 0 && end >= w.stop {
			w.stopped = true
			return n, errConsumeStop
		}
		w.pend, end, b = append(w.pend, b[:i+1]...), end+int64(i)+1, b[i+1:]
	}
	return n, nil
}
