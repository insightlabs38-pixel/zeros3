package main
import("bufio";"crypto/sha256";"encoding/binary";"encoding/hex";"errors";"fmt";"hash/crc32";"io";"math";"os")
func stockOpenSimilarity2336(src io.ReaderAt, size int64) (*authSimilarityRun, error) {
	var header [authSimilarityRunHeader + 4]byte
	if size < int64(len(header)) {
		return nil, fmt.Errorf("%w: truncated header", errAuthSimilarityRun)
	}
	if _, err := src.ReadAt(header[:], 0); err != nil {
		return nil, err
	}
	prefix := 16
	switch string(header[:4]) {
	case authSimilarityRunMagic:
	case authSimilarityCompactMagic:
		prefix = int(header[20])
		if prefix != 0 && prefix != 8 && prefix != 12 || !allZero(header[21:]) {
			return nil, fmt.Errorf("%w: unsupported prefix or reserved bytes", errAuthSimilarityRun)
		}
	default:
		return nil, fmt.Errorf("%w: unsupported format", errAuthSimilarityRun)
	}
	layout := authSimilarityGeometry(prefix)
	gen, count := binary.LittleEndian.Uint64(header[4:]), binary.LittleEndian.Uint64(header[12:])
	if gen == 0 || count > math.MaxUint32 || size != layout.base+int64(count)*int64(layout.entry)+4 {
		return nil, fmt.Errorf("%w: generation, count, or file size", errAuthSimilarityRun)
	}
	directory := make([]byte, int(layout.base)-layout.header)
	if _, err := src.ReadAt(directory, int64(layout.header)); err != nil {
		return nil, err
	}
	r := &authSimilarityRun{authSimilarityLayout: layout, src: src, size: size,
		generation: gen, count: uint32(count), directory: make([]uint32, len(directory)/4)}
	var prev uint32
	for i := range r.directory {
		off := binary.LittleEndian.Uint32(directory[i*4:])
		if off < prev || off > r.count || i == 0 && off != 0 {
			return nil, fmt.Errorf("%w: bucket directory at %d", errAuthSimilarityRun, i)
		}
		r.directory[i], prev = off, off
	}
	if prev != r.count {
		return nil, fmt.Errorf("%w: bucket directory end", errAuthSimilarityRun)
	}

	crc, sha := crc32.New(castagnoliTable), sha256.New()
	verified := io.MultiWriter(crc, sha)
	verified.Write(header[:layout.header])
	verified.Write(directory)
	body := io.NewSectionReader(src, layout.base, size-layout.base-4)
	reader := bufio.NewReaderSize(io.TeeReader(body, verified), 64<<10)
	var raw [authSimilarityMaxEntry]byte
	for bucket := 0; bucket+1 < len(r.directory); bucket++ {
		start, end := r.directory[bucket], r.directory[bucket+1]
		var lastFeature uint64
		var lastID uint32
		for i := start; i < end; i++ {
			if _, err := io.ReadFull(reader, raw[:r.entry]); err != nil {
				return nil, err
			}
			feature, id, valid := r.posting(raw[:r.entry])
			if !valid || id == 0 || i > start && (feature < lastFeature || feature == lastFeature && id <= lastID) {
				return nil, fmt.Errorf("%w: posting order, feature or ID at %d", errAuthSimilarityRun, i)
			}
			lastFeature, lastID = feature, id
			r.highestID = max(r.highestID, id)
		}
	}
	var trailer [4]byte
	if _, err := src.ReadAt(trailer[:], size-4); err != nil {
		return nil, err
	}
	if binary.LittleEndian.Uint32(trailer[:]) != crc.Sum32() {
		return nil, fmt.Errorf("%w: checksum", errAuthSimilarityRun)
	}
	sha.Write(trailer[:])
	sha.Sum(r.digest[:0])
	return r, nil
}
func stockAppendSimilarity2336(path string, generation uint64, desc authSimilarityStageRun, dst []authSimilarityEntry) ([]authSimilarityEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	run, err := stockOpenSimilarity2336(f, st.Size())
	if err != nil {
		return nil, err
	}
	if run.generation != generation || run.count != desc.Postings || hex.EncodeToString(run.digest[:]) != desc.SHA256 {
		return nil, errors.New("similarity compaction input differs from its descriptor")
	}
	reader := bufio.NewReaderSize(io.NewSectionReader(f, run.base, int64(run.count)*int64(run.entry)), 64<<10)
	var raw [authSimilarityMaxEntry]byte
	for bucket := 0; bucket+1 < len(run.directory); bucket++ {
		for i := run.directory[bucket]; i < run.directory[bucket+1]; i++ {
			if _, err := io.ReadFull(reader, raw[:run.entry]); err != nil {
				return nil, err
			}
			feature, id, ok := run.posting(raw[:run.entry])
			if !ok {
				return nil, errAuthSimilarityRun
			}
			dst = append(dst, authSimilarityEntry{feature | uint64(bucket)<<(64-run.prefix), id})
		}
	}
	return dst, nil
}
