package main

func cdcScanStock276(d []byte, i, end int, hash uint64, mask uint64) (int, uint64) {
	for ; i+4 <= end; i += 4 {
		b := d[i : i+4 : i+4]
		h0 := (hash << 1) + gearTable[b[0]]
		h1 := (h0 << 1) + gearTable[b[1]]
		h2 := (h1 << 1) + gearTable[b[2]]
		h3 := (h2 << 1) + gearTable[b[3]]
		if h0&mask == 0 {
			return i, h0
		}
		if h1&mask == 0 {
			return i + 1, h1
		}
		if h2&mask == 0 {
			return i + 2, h2
		}
		if h3&mask == 0 {
			return i + 3, h3
		}
		hash = h3
	}
	for ; i < end; i++ {
		hash = (hash << 1) + gearTable[d[i]]
		if hash&mask == 0 {
			return i, hash
		}
	}
	return -(end + 1), hash
}
