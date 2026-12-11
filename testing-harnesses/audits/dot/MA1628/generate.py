from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
sub('type segReq struct {\n\trecs []segRecord','type segReq struct {\n\trecs []segRecord\n\tpayloadBytes int64 // immutable while this request is queued')
sub('r := &segReq{recs: recs, done: make(chan error, 1)}','''r := &segReq{recs: recs, done: make(chan error, 1)}
	for _, rec := range recs {
		r.payloadBytes += int64(len(rec.data))
	}''')
sub('n, bytes := 0, 0\n\tfor n < len(m.queue)', 'n, records, payload := 0, 0, int64(0)\n\tfor n < len(m.queue)')
sub('''		b := 0
		for _, rec := range m.queue[n].recs {
			b += packRecordHeaderSize + len(rec.data)
		}
		if n > 0 && bytes+b > segMaxBatchBytes {
			break
		}
		bytes += b''','''		req := m.queue[n]
		nextRecords := records + len(req.recs)
		nextPayload := payload + req.payloadBytes
		// Keep the existing conservative queue limit independent of the
		// segment's current header format.
		if n > 0 && nextPayload+int64(nextRecords)*packRecordHeaderSize > segMaxBatchBytes {
			break
		}
		records, payload = nextRecords, nextPayload''')
sub('return m.runBatch(batch)','return m.runBatch(batch, records, payload)')
sub('func (m *segMgr) runBatch(batch []*segReq) error {','func (m *segMgr) runBatch(batch []*segReq, records int, payload int64) error {')
sub('''	est := int64(0)
	for _, r := range batch {
		for _, rec := range r.recs {
			est += rh + int64(len(rec.data))
		}
	}''','''	est := payload + int64(records)*rh''')
sub('''	sums := sumBuf[:0]
	for _, r := range batch {
		for _, rec := range r.recs {
			sums = append(sums, rec.sum)
		}
	}''','''	sums := sumBuf[:0]
	if records > len(sumBuf) {
		sums = make([][32]byte, 0, records)
	}
	for _, r := range batch {
		for _, rec := range r.recs {
			sums = append(sums, rec.sum)
		}
	}''')
p.write_text(s)
