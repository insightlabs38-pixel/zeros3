package main

func tokenCPP1894(src []byte, top uint, hf func(u, mask uint32) uint32, emit func(repSNCmd)) {
	n := len(src)
	if n == 0 {
		return
	}
	if n < 15 {
		tokenLiteral1894(emit, len(src))
		return
	}
	tableSize := 256
	for tableSize < 1<<top && tableSize < n {
		tableSize *= 2
	}
	mask := uint32(tableSize - 1)
	sc := repSNscratchPool.Get().(*repSNscratch) // DF113: the table and padded copy are reused, not reallocated per fragment
	defer repSNscratchPool.Put(sc)
	if cap(sc.table) < tableSize {
		sc.table = make([]uint16, tableSize)
	}
	table := sc.table[:tableSize]
	clear(table)
	sc.buf = append(append(sc.buf[:0], src...), make([]byte, 16)...) // loads may run 15 bytes past ip_limit
	buf := sc.buf
	ipLimit := n - 15
	ip, nextEmit := 0, 0
	preload := repSNload32(buf, 1)
	for {
		nextEmit = ip
		ip++
		data := repSNload64(buf, ip)
		skip := uint32(32)
		cand := 0
		found := false
		if ipLimit-ip >= 16 {
			delta := ip
		scan:
			for j := 0; j < 4; j++ {
				for k := 0; k < 4; k++ {
					i := 4*j + k
					dword := uint32(data)
					if i == 0 {
						dword = preload
					}
					h := hf(dword, mask)
					cand = int(table[h])
					table[h] = uint16(delta + i)
					if repSNload32(buf, cand) == dword {
						tokenLiteral1894(emit, ip+i-nextEmit)
						ip += i
						found = true
						break scan
					}
					data >>= 8
				}
				data = repSNload64(buf, ip+4*j+4)
			}
			if !found {
				ip += 16
				skip += 16
			}
		}
		if !found {
			for {
				data = repSNload64(buf, ip)
				h := hf(uint32(data), mask)
				step := skip >> 5
				skip += step
				nextIP := ip + int(step)
				if nextIP > ipLimit {
					ip = nextEmit
					goto remainder
				}
				cand = int(table[h])
				table[h] = uint16(ip)
				if uint32(data) == repSNload32(buf, cand) {
					break
				}
				ip = nextIP
			}
			tokenLiteral1894(emit, ip-nextEmit)
		}
		for {
			base := ip
			l := 4
			for ip+l < n && src[cand+l] == src[ip+l] {
				l++
			}
			ip += l
			tokenCopy1894(emit, base-cand, l)
			if ip >= ipLimit {
				goto remainder
			}
			data = repSNload64(buf, ip)
			table[hf(repSNload32(buf, ip-1), mask)] = uint16(ip - 1)
			h := hf(uint32(data), mask)
			cand = int(table[h])
			table[h] = uint16(ip)
			if uint32(data) != repSNload32(buf, cand) {
				break
			}
		}
		preload = uint32(data >> 8)
	}
remainder:
	if ip < n {
		tokenLiteral1894(emit, len(src)-ip)
	}
	return
}

func tokenLiteral1894(emit func(repSNCmd), n int) {
	emit(repSNCmd{Kind: repSNLiteral, Form: repSNminForm(uint32(n)), Len: uint32(n)})
}
func tokenCopy1894(emit func(repSNCmd), offset, n int) {
	for n >= 68 {
		emit(repSNCmd{Kind: repSNCopy2, Len: 64, Off: uint32(offset)})
		n -= 64
	}
	if n > 64 {
		emit(repSNCmd{Kind: repSNCopy2, Len: 60, Off: uint32(offset)})
		n -= 60
	}
	kind := repSNCopy1
	if n >= 12 || offset >= 2048 {
		kind = repSNCopy2
	}
	emit(repSNCmd{Kind: kind, Len: uint32(n), Off: uint32(offset)})
}
