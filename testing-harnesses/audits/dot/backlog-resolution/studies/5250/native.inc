// RecordsRangeBatchQuery supplies the trust root and selected complete ordered
// range out of band. A batch is not a privacy boundary; raw pages may expose
// descriptors and neighboring inline values just like NRP1.
type RecordsRangeBatchQuery struct {
	Contents [32]byte
	Options  RecordsRangeProofOptions
}
type RecordsRangeBatchLimits struct {
	MaxBytes, MaxExpandedBytes    int64
	MaxQueries, MaxPages, MaxRows int
}
type RecordsRangeBatchReceipt struct {
	ProofBytes, ExpandedBytes  int64
	UniquePages, Queries, Rows int
	Results                    []*RecordsRangeProofReceipt
}

func recBatchLimits(o RecordsRangeBatchLimits) (RecordsRangeBatchLimits, error) {
	if o.MaxBytes == 0 {
		o.MaxBytes = 64 << 20
	}
	if o.MaxExpandedBytes == 0 {
		o.MaxExpandedBytes = 128 << 20
	}
	if o.MaxQueries == 0 {
		o.MaxQueries = 1024
	}
	if o.MaxPages == 0 {
		o.MaxPages = 1 << 16
	}
	if o.MaxRows == 0 {
		o.MaxRows = 1 << 20
	}
	if o.MaxBytes < 12 || o.MaxBytes > int64(math.MaxInt) || o.MaxExpandedBytes < 40 || o.MaxQueries < 1 || o.MaxPages < 1 || o.MaxRows < 1 {
		return o, fmt.Errorf("%w: range batch budget", errRecords)
	}
	return o, nil
}

type recBatchCursor struct{ b []byte }

func (c *recBatchCursor) take(n uint64) ([]byte, error) {
	if n > uint64(len(c.b)) {
		return nil, fmt.Errorf("%w: truncated range batch", errRecordsNode)
	}
	p := c.b[:int(n)]
	c.b = c.b[int(n):]
	return p, nil
}
func (c *recBatchCursor) u() (uint32, error) {
	b, e := c.take(4)
	if e != nil {
		return 0, e
	}
	return binary.LittleEndian.Uint32(b), nil
}
func recBatchBad() error { return fmt.Errorf("%w: invalid ordered range batch", errRecordsNode) }
func recBatchPageList(raw []byte, visit func([]byte) error) error {
	if len(raw) < 40 || string(raw[:4]) != "NRP1" {
		return recBatchBad()
	}
	c := recBatchCursor{raw[40:]}
	n := uint64(binary.LittleEndian.Uint32(raw[36:40]))
	if n > uint64(len(c.b)/4) {
		return recBatchBad()
	}
	for i := uint64(0); i < n; i++ {
		z, e := c.u()
		if e != nil || z == 0 {
			return recBatchBad()
		}
		p, e := c.take(uint64(z))
		if e != nil {
			return e
		}
		if e = visit(p); e != nil {
			return e
		}
	}
	if len(c.b) != 0 {
		return recBatchBad()
	}
	return nil
}
func recEncodeRangeBatch(q []RecordsRangeBatchQuery, read func(int) ([]byte, error), options RecordsRangeBatchLimits) ([]byte, error) {
	o, e := recBatchLimits(options)
	if e != nil {
		return nil, e
	}
	if len(q) > o.MaxQueries || uint64(len(q)) > math.MaxUint32 {
		return nil, recBatchBad()
	}
	pages := [][]byte{}
	ids := map[[32]byte][]uint32{}
	refs := make([][]uint32, len(q))
	var expanded int64
	rows := 0
	size := int64(12)
	charge := func(n int64) error {
		if n < 0 || n > o.MaxBytes-size {
			return fmt.Errorf("%w: range batch byte budget", errRecords)
		}
		size += n
		return nil
	}
	for i, x := range q {
		raw, e := read(i)
		if e != nil {
			return nil, e
		}
		if int64(len(raw)) > o.MaxExpandedBytes-expanded {
			return nil, fmt.Errorf("%w: expanded batch bytes", errRecords)
		}
		expanded += int64(len(raw))
		p, e := VerifyRecordsRangeProof(raw, x.Contents, x.Options)
		if e != nil {
			return nil, e
		}
		if len(p.Rows) > o.MaxRows-rows {
			return nil, fmt.Errorf("%w: batch rows", errRecords)
		}
		rows += len(p.Rows)
		if e = charge(36); e != nil {
			return nil, e
		}
		e = recBatchPageList(raw, func(page []byte) error {
			if e := charge(4); e != nil {
				return e
			}
			h := sha256.Sum256(page)
			var id uint32
			found := false
			for _, j := range ids[h] {
				if bytes.Equal(pages[j], page) {
					id = j
					found = true
					break
				}
			}
			if !found {
				if len(pages) >= o.MaxPages || uint64(len(pages)) >= math.MaxUint32 {
					return fmt.Errorf("%w: range batch page budget", errRecords)
				}
				if e := charge(4 + int64(len(page))); e != nil {
					return e
				}
				id = uint32(len(pages))
				pages = append(pages, slices.Clone(page))
				ids[h] = append(ids[h], id)
			}
			refs[i] = append(refs[i], id)
			return nil
		})
		if e != nil {
			return nil, e
		}
	}
	b := make([]byte, 0, int(size))
	b = append(b, "NDB1"...)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(pages)))
	b = binary.LittleEndian.AppendUint32(b, uint32(len(q)))
	for _, p := range pages {
		b = binary.LittleEndian.AppendUint32(b, uint32(len(p)))
		b = append(b, p...)
	}
	for i, x := range q {
		b = append(b, x.Contents[:]...)
		b = binary.LittleEndian.AppendUint32(b, uint32(len(refs[i])))
		for _, id := range refs[i] {
			b = binary.LittleEndian.AppendUint32(b, id)
		}
	}
	if int64(len(b)) != size {
		return nil, recBatchBad()
	}
	return b, nil
}

// EncodeRecordsRangeProofBatch validates and combines separately produced
// ordinary complete proofs. It does not infer a trustworthy Contents root.
func EncodeRecordsRangeProofBatch(proofs [][]byte, queries []RecordsRangeBatchQuery, o RecordsRangeBatchLimits) ([]byte, error) {
	if len(proofs) != len(queries) {
		return nil, recBatchBad()
	}
	return recEncodeRangeBatch(queries, func(i int) ([]byte, error) { return proofs[i], nil }, o)
}

type RecordsRangeBatchItem struct {
	Reader  *RecordsReader
	Options RecordsRangeProofOptions
}

// ProveRecordsRangeProofBatch operates sequentially on the caller's pinned
// readers and shares exact native pages across their respective generations.
func ProveRecordsRangeProofBatch(items []RecordsRangeBatchItem, o RecordsRangeBatchLimits) ([]byte, error) {
	lim, e := recBatchLimits(o)
	if e != nil {
		return nil, e
	}
	if len(items) > lim.MaxQueries {
		return nil, recBatchBad()
	}
	q := make([]RecordsRangeBatchQuery, len(items))
	for i, x := range items {
		if x.Reader == nil {
			return nil, recBatchBad()
		}
		q[i] = RecordsRangeBatchQuery{x.Reader.root.Contents(), x.Options}
	}
	return recEncodeRangeBatch(q, func(i int) ([]byte, error) { return items[i].Reader.ProveRange(items[i].Options) }, o)
}

// VerifyRecordsRangeProofBatch reconstructs and checks each ordinary range
// proof against the caller's explicit root/query; no result on partial error.
func VerifyRecordsRangeProofBatch(raw []byte, q []RecordsRangeBatchQuery, options RecordsRangeBatchLimits) (*RecordsRangeBatchReceipt, error) {
	o, e := recBatchLimits(options)
	if e != nil {
		return nil, e
	}
	bad := recBatchBad()
	if len(raw) < 12 || int64(len(raw)) > o.MaxBytes || string(raw[:4]) != "NDB1" || len(q) > o.MaxQueries {
		return nil, bad
	}
	n, nq := uint64(binary.LittleEndian.Uint32(raw[4:8])), uint64(binary.LittleEndian.Uint32(raw[8:12]))
	c := recBatchCursor{raw[12:]}
	if nq != uint64(len(q)) || n > uint64(o.MaxPages) || n > uint64(len(c.b)/4) || nq > uint64(len(c.b)/36) {
		return nil, bad
	}
	pages := make([][]byte, 0, int(n))
	ids := map[[32]byte][]int{}
	for i := uint64(0); i < n; i++ {
		z, e := c.u()
		if e != nil || z < ftNodeHeader || z > cdcMaxChunkSize {
			return nil, bad
		}
		b, e := c.take(uint64(z))
		if e != nil {
			return nil, e
		}
		h := sha256.Sum256(b)
		for _, j := range ids[h] {
			if bytes.Equal(pages[j], b) {
				return nil, bad
			}
		}
		ids[h] = append(ids[h], int(i))
		pages = append(pages, b)
	}
	seen := make([]bool, len(pages))
	next := 0
	r := &RecordsRangeBatchReceipt{ProofBytes: int64(len(raw)), UniquePages: len(pages), Queries: len(q), Results: []*RecordsRangeProofReceipt{}}
	for _, x := range q {
		root, e := c.take(32)
		if e != nil || !bytes.Equal(root, x.Contents[:]) {
			return nil, bad
		}
		n, e := c.u()
		if e != nil || uint64(n) > uint64(len(c.b)/4) {
			return nil, bad
		}
		lim, e := recRangeProofOptions(x.Options)
		if e != nil || uint64(n) > uint64(lim.MaxNodes) {
			return nil, bad
		}
		b := append([]byte("NRP1"), root...)
		b = binary.LittleEndian.AppendUint32(b, n)
		if int64(len(b)) > lim.MaxBytes || int64(len(b)) > o.MaxExpandedBytes-r.ExpandedBytes {
			return nil, bad
		}
		for i := uint32(0); i < n; i++ {
			id, e := c.u()
			if e != nil || uint64(id) >= uint64(len(pages)) {
				return nil, bad
			}
			if !seen[id] {
				if int(id) != next {
					return nil, bad
				}
				seen[id] = true
				next++
			}
			p := pages[id]
			if int64(len(p))+4 > lim.MaxBytes-int64(len(b)) || int64(len(p))+4 > o.MaxExpandedBytes-r.ExpandedBytes-int64(len(b)) {
				return nil, bad
			}
			b = binary.LittleEndian.AppendUint32(b, uint32(len(p)))
			b = append(b, p...)
		}
		p, e := VerifyRecordsRangeProof(b, x.Contents, lim)
		if e != nil {
			return nil, e
		}
		if len(p.Rows) > o.MaxRows-r.Rows {
			return nil, bad
		}
		r.Rows += len(p.Rows)
		r.ExpandedBytes += int64(len(b))
		r.Results = append(r.Results, p)
	}
	if len(c.b) != 0 || next != len(pages) {
		return nil, bad
	}
	return r, nil
}
