package main

// Exact focused owner helper declarations, source blob 3dd79c1b0b41acb20671b55c37c252f69ed3bda0
import (
	"encoding/binary"
	"math/rand"
)

func repTestSQLite(pages, ps int, seed int64) []byte {
	r := rand.New(rand.NewSource(seed))
	b := make([]byte, pages*ps)
	r.Read(b)
	copy(b, "SQLite format 3\x00")
	binary.BigEndian.PutUint16(b[16:], uint16(ps))
	b[18], b[19] = 1, 1
	for i := 0; i < pages; i++ {
		switch {
		case i == 0:
			b[100] = 0x0d
		case i%5 == 0: // overflow / freelist style page: starts with a page number
			binary.BigEndian.PutUint32(b[i*ps:], uint32(i+2))
		default:
			b[i*ps] = 0x0d
		}
	}
	return b
}

func repTestSQLiteUpdate(db []byte, ps int, pages []int, seed int64) []byte {
	out := append([]byte(nil), db...)
	r := rand.New(rand.NewSource(seed))
	for _, p := range pages {
		pg := out[p*ps : (p+1)*ps]
		r.Read(pg[16:])
		pg[0] = 0x0d
	}
	return out
}
