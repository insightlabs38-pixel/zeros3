package main

func c331view(o *rgOpt) ([]rgCopy, int, int64) {
	if o.copies32 == nil {
		return o.copies, 0, int64(cap(o.copies)) * 32
	}
	out := make([]rgCopy, o.copyCount())
	for i := range out {
		out[i] = o.copyAt(i)
	}
	return out, len(out), int64(cap(o.copies32)) * 16
}
