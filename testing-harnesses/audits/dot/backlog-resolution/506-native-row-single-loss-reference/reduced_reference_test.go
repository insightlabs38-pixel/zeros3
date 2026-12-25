package main

func reduced504(k int, use []int) ([][]byte, error) {
	var known [protMaxData]int
	var missing, parity [protMaxParity]int
	for j := range k {
		known[j] = -1
	}
	d, p := 0, 0
	for i, r := range use {
		if r < k {
			known[r] = i
		} else {
			parity[p] = i
			p++
		}
	}
	for j := range k {
		if known[j] < 0 {
			missing[d] = j
			d++
		}
	}
	if p != d {
		return protDecoder(k, use)
	}
	// Augmented reduced matrix, stack only. Existing native GF arithmetic.
	var a [protMaxParity][2 * protMaxParity]byte
	for r := range d {
		for j := range d {
			a[r][j] = protCoef(k, use[parity[r]], missing[j])
		}
		a[r][d+r] = 1
	}
	for i := range d {
		pivot := i
		for pivot < d && a[pivot][i] == 0 {
			pivot++
		}
		if pivot == d {
			return protDecoder(k, use)
		}
		a[i], a[pivot] = a[pivot], a[i]
		f := protInv(a[i][i])
		for j := range 2 * d {
			a[i][j] = protMul(a[i][j], f)
		}
		for r := range d {
			if f := a[r][i]; r != i && f != 0 {
				for j := range 2 * d {
					a[r][j] ^= protMul(f, a[i][j])
				}
			}
		}
	}
	// Full output shape preserved; one contiguous allocation.
	flat := make([]byte, k*k)
	out := make([][]byte, k)
	for j := range k {
		out[j] = flat[j*k : (j+1)*k : (j+1)*k]
		if known[j] >= 0 {
			out[j][known[j]] = 1
		}
	}
	for i := range d {
		row := out[missing[i]]
		for r := range d {
			row[parity[r]] = a[i][d+r]
		}
		for j := range k {
			if known[j] >= 0 {
				var v byte
				for r := range d {
					v ^= protMul(a[i][d+r], protCoef(k, use[parity[r]], j))
				}
				row[known[j]] = v
			}
		}
	}
	return out, nil
}
