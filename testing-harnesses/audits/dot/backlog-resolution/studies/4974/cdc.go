package main
import("crypto/sha256";"encoding/binary";"fmt")
const(
	cdcMinChunkSize    = 16 * 1024
	cdcTargetChunkSize = 64 * 1024
	cdcMaxChunkSize    = 256 * 1024
	// cdcMaskS/cdcMaskL implement FastCDC-style normalized chunking: a
	// stricter (more bits required to be zero) mask is used below the
	// target size to discourage tiny chunks, and a looser mask above the
	// target size to converge toward a cut before the hard max.
	cdcMaskS    = (1 << 16) - 1 // ~1/65536 boundary probability, size < target
	cdcGearSeed = "ZeroS3/CDCv1/GearTable"
	cdcMaskL    = (1 << 15) - 1 // ~1/32768 boundary probability, size >= target

cdcMaskLookback=16
)
var gearTable = buildGearTable()

func buildGearTable() [256]uint64 {
	var t [256]uint64
	for i := 0; i < 256; i++ {
		h := sha256.Sum256([]byte(fmt.Sprintf("%s/%d", cdcGearSeed, i)))
		t[i] = binary.BigEndian.Uint64(h[:8])
	}
	return t
}

// findCDCBoundary returns the length of the chunk that begins at data[0]: the
// first content-defined cut, a forced cut at cdcMaxChunkSize, or all of data
// when no cut is found, which is final only when no bytes follow data;
// streaming callers use cdcCut to resume instead.
func findCDCBoundary(data []byte) int {
	d := data[:min(len(data), cdcMaxChunkSize)]
	if n, _, _ := cdcCut(d, 0, 0); n > 0 {
		return n
	}
	return len(d) // the short final chunk
}

// cdcCut continues the boundary search of a chunk that begins at d[0], where d
// holds its bytes seen so far (at most cdcMaxChunkSize), from offset i with
// rolled state hash; a new chunk starts at i = 0. It returns the cut length
// (content-defined, or cdcMaxChunkSize when d is full), or 0 with the offset
// and state to resume from once more bytes follow; cuts do not depend on how
// the chunk's bytes arrived.
//
// hash = (hash<<1)+gear[b] keeps byte j positions back only in bits >= j, so
// the masked low bits depend on the last cdcMaskLookback bytes alone: nothing
// before min-cdcMaskLookback can change a decision and no cut is possible
// below min, so the roll starts there from zero (high bits differ from a roll
// from the chunk start; no decision reads them).
func cdcCut(d []byte, i int, hash uint64) (int, int, uint64) {
	if len(d) <= i {
		return 0, i, hash
	}
	if i < cdcMinChunkSize-cdcMaskLookback {
		if len(d) < cdcMinChunkSize {
			return 0, i, hash
		}
		i, hash = cdcMinChunkSize-cdcMaskLookback, 0
		for ; i < cdcMinChunkSize-1; i++ {
			hash = hash<<1 + gearTable[d[i]]
		}
	}
	if i < cdcTargetChunkSize-1 {
		end := min(len(d), cdcTargetChunkSize-1)
		j, h := cdcScan(d[i:end], hash, cdcMaskS)
		if j >= 0 {
			return i + j + 1, 0, 0
		}
		i, hash = end, h
	}
	j, h := cdcScan(d[i:], hash, cdcMaskL)
	if j >= 0 {
		return i + j + 1, 0, 0
	}
	if len(d) == cdcMaxChunkSize {
		return len(d), 0, 0
	}
	return 0, len(d), h
}

// cdcScan rolls the gear hash over p and returns the index of the first byte
// after which hash&mask == 0 with that state, or -1 and the final state.
// Each four-byte step derives every state from the carried hash by exact
// modulo-2^64 reassociation (h_k = hash<<(k+1) + t_k, t_k from the step's own
// bytes), so the loop-carried chain is one shift and one add per four bytes
// instead of four dependent shift-adds; indexing from zero below len(p)-3
// proves every load in bounds.
func cdcScan(p []byte, hash, mask uint64) (int, uint64) {
	j := 0
	for ; j < len(p)-3; j += 4 {
		g0, g1, g2, g3 := gearTable[p[j]], gearTable[p[j+1]], gearTable[p[j+2]], gearTable[p[j+3]]
		t1 := g0<<1 + g1
		t2 := t1<<1 + g2
		t3 := t2<<1 + g3
		h0 := hash<<1 + g0
		h1 := hash<<2 + t1
		h2 := hash<<3 + t2
		h3 := hash<<4 + t3
		if h0&mask == 0 {
			return j, h0
		}
		if h1&mask == 0 {
			return j + 1, h1
		}
		if h2&mask == 0 {
			return j + 2, h2
		}
		if h3&mask == 0 {
			return j + 3, h3
		}
		hash = h3
	}
	for ; j < len(p); j++ {
		hash = hash<<1 + gearTable[p[j]]
		if hash&mask == 0 {
			return j, hash
		}
	}
	return -1, hash
}

