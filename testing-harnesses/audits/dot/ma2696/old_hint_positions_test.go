package main

func ma2696OldHintPositions(a, b []byte, width, leaf int) []projectionPosition {
	seen := make(map[[32]byte]int, len(b)/width)
	for at := 0; at < len(b); at += width {
		var digest [32]byte
		copy(digest[:], b[at:at+width])
		seen[digest]++
	}
	var out []projectionPosition
	for at := 0; at < len(a); at += width {
		var digest [32]byte
		copy(digest[:], a[at:at+width])
		if seen[digest] > 0 {
			seen[digest]--
		} else {
			out = append(out, projectionPosition{leaf, at / width})
		}
	}
	return out
}
