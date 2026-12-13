package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"runtime"
	"slices"
	"sync"
)

type ma2668RawbundleRecordPipe struct {
	slots   []ma2668RawbundleRecordSlot
	work    chan *ma2668RawbundleRecordSlot
	wg      sync.WaitGroup
	head    int // oldest undelivered record
	tail    int // next record to read
	bytes   int // stored+logical bytes of the records in flight
	started bool
	closed  bool
	deliver func(r *ma2668RawbundleRecordSlot) error
}

type ma2668RawbundleRecordSlot struct {
	sum     [32]byte
	logical uint32
	codec   byte
	ref     bool   // a base reference: nothing to decode
	size    int    // bytes it holds in flight (0 for a base reference)
	payload []byte // stored bytes, read by the reader
	buf     []byte // decode buffer
	data    []byte
	err     error
	done    chan struct{}
}

const (
	ma2668RawbundleRecordInflight      = 32
	ma2668RawbundleRecordInflightBytes = 16 << 20
	ma2668RawbundleRecordWorkers       = 4
)

func ma2668RawnewBundleRecordPipe(deliver func(r *ma2668RawbundleRecordSlot) error) *ma2668RawbundleRecordPipe {
	p := &ma2668RawbundleRecordPipe{slots: make([]ma2668RawbundleRecordSlot, ma2668RawbundleRecordInflight), deliver: deliver}
	for i := range p.slots {
		p.slots[i].done = make(chan struct{}, 1)
	}
	return p
}

func (p *ma2668RawbundleRecordPipe) start() {
	p.started = true
	p.work = make(chan *ma2668RawbundleRecordSlot, ma2668RawbundleRecordInflight)
	for range max(1, min(runtime.GOMAXPROCS(0)-1, ma2668RawbundleRecordWorkers)) {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			for r := range p.work {
				func() {
					defer func() {
						if v := recover(); v != nil {
							r.data, r.err = nil, fmt.Errorf("chunk %x: decoder panic: %v", r.sum, v)
						}
						r.done <- struct{}{}
					}()
					r.data, r.err = decodePackPayload(r.codec, r.payload, r.logical, r.sum, r.buf)
				}()
			}
		}()
	}
}

// slot returns the slot for the next record, sized for stored bytes, first
// delivering the oldest records while the pipe is full.
func (p *ma2668RawbundleRecordPipe) slot(stored, logical uint32, codec byte) (*ma2668RawbundleRecordSlot, error) {
	for p.tail-p.head >= len(p.slots) || p.tail > p.head && p.bytes+int(stored)+int(logical) > ma2668RawbundleRecordInflightBytes {
		if err := p.deliverHead(); err != nil {
			return nil, err
		}
	}
	r := &p.slots[p.tail%len(p.slots)]
	if cap(r.payload) < int(stored) {
		r.payload = make([]byte, stored, max(stored, 64<<10))
	}
	r.payload = r.payload[:stored]
	// Raw chunks verify in the payload buffer itself. Charge the same
	// conservative inflight bytes but do not allocate unused decode scratch.
	if codec != packCodecRaw && cap(r.buf) < int(logical) {
		r.buf = make([]byte, 0, max(logical, 64<<10))
	}
	return r, nil
}

// submit queues the slot returned by the last call to slot, filled.
func (p *ma2668RawbundleRecordPipe) submit(r *ma2668RawbundleRecordSlot) {
	p.tail++
	r.size = 0
	if !r.ref {
		r.size = len(r.payload) + int(r.logical)
	}
	p.bytes += r.size
	if r.ref {
		r.done <- struct{}{}
		return
	}
	if !p.started {
		p.start()
	}
	p.work <- r
}

func (p *ma2668RawbundleRecordPipe) deliverHead() error {
	r := &p.slots[p.head%len(p.slots)]
	<-r.done
	p.head++
	p.bytes -= r.size
	if r.err != nil {
		return bundleErr("%v", r.err)
	}
	return p.deliver(r)
}

// flush delivers every record read so far.
func (p *ma2668RawbundleRecordPipe) flush() error {
	for p.head < p.tail {
		if err := p.deliverHead(); err != nil {
			return err
		}
	}
	return nil
}

// fail returns the error of the earliest undelivered record if there is one,
// else delivers them all and returns err (a stream error found after them).
func (p *ma2668RawbundleRecordPipe) fail(err error) error {
	if ferr := p.flush(); ferr != nil {
		return ferr
	}
	return err
}

// close stops the workers once the records in flight are decoded.
func (p *ma2668RawbundleRecordPipe) close() {
	if p.closed {
		return
	}
	p.closed = true
	if p.started {
		close(p.work)
		p.wg.Wait()
	}
}

func ma2668RawreadBundle(r io.Reader, sink bundleSink) (BundleStats, error) {
	hr := &bundleHashReader{r: bufio.NewReaderSize(r, 1<<20), h: sha256.New()}
	hdrBytes := make([]byte, bundleHeaderSize)
	if err := bundleReadFull(hr, hdrBytes, "header"); err != nil {
		return BundleStats{}, err
	}
	hdr, err := parseBundleHeader(hdrBytes)
	if err != nil {
		return BundleStats{}, err
	}
	frame, err := bundleReadN(hr, int(hdr.descLen), "snapshot descriptor")
	if err != nil {
		return BundleStats{}, err
	}
	d, err := decodeSnapshotDescriptor(frame)
	if err != nil {
		return BundleStats{}, bundleErr("snapshot descriptor: %v", err)
	}
	refs, err := bundleManifestRefs(d)
	if err != nil {
		return BundleStats{}, err
	}
	if uint64(len(refs)) != uint64(hdr.manifests) {
		return BundleStats{}, bundleErr("header declares %d manifests but the snapshot references %d", hdr.manifests, len(refs))
	}
	if sink.descriptor != nil {
		if err := sink.descriptor(d, frame); err != nil {
			return BundleStats{}, err
		}
	}
	st := bundleDescriptorStats(d, len(refs))

	plan, err := readBundleManifests(hr, refs, sink.manifest)
	if err != nil {
		return BundleStats{}, err
	}
	st.ChunkOccurrences = int64(len(plan))
	if plan, err = planBundleChunks(plan); err != nil {
		return BundleStats{}, err
	}
	var uniqueBytes int64
	for _, c := range plan {
		uniqueBytes += int64(c.length)
	}
	if uint64(len(plan)) != hdr.chunks {
		return BundleStats{}, bundleErr("header declares %d unique chunks but the manifests require %d", hdr.chunks, len(plan))
	}
	if uint64(uniqueBytes) != hdr.uniqueBytes {
		return BundleStats{}, bundleErr("header declares %d unique chunk bytes but the manifests require %d", hdr.uniqueBytes, uniqueBytes)
	}
	st.UniqueChunks, st.UniqueLogicalBytes = int64(len(plan)), uniqueBytes
	if sink.payload != nil {
		sink.payload(uniqueBytes)
	}

	crec := make([]byte, bundleChunkHdr)
	pipe := ma2668RawnewBundleRecordPipe(func(r *ma2668RawbundleRecordSlot) error {
		return deliverBundleChunk(sink.record, sink.chunk, r.sum, r.data, r.payload, r.codec)
	})
	defer pipe.close()
	for i, want := range plan {
		if err := bundleReadFull(hr, crec, "chunk record"); err != nil {
			return BundleStats{}, pipe.fail(err)
		}
		sum := [32]byte(crec[:32])
		if sum != want.sha {
			if i > 0 && sum == plan[i-1].sha {
				return BundleStats{}, pipe.fail(bundleErr("duplicate chunk record %x", sum))
			}
			if _, ok := slices.BinarySearchFunc(plan, sum, func(c bundleChunkDesc, s [32]byte) int { return bytes.Compare(c.sha[:], s[:]) }); !ok {
				return BundleStats{}, pipe.fail(bundleErr("chunk %x is not required by any manifest", sum))
			}
			return BundleStats{}, pipe.fail(bundleErr("chunk record %x is out of order or %x is missing", sum, want.sha))
		}
		logical := binary.BigEndian.Uint32(crec[32:])
		stored := binary.BigEndian.Uint32(crec[36:])
		codec := crec[40]
		if logical != want.length {
			return BundleStats{}, pipe.fail(bundleErr("chunk %x declares length %d but its manifests record %d", sum, logical, want.length))
		}
		if err := checkPackLengths(codec, stored, logical); err != nil {
			return BundleStats{}, pipe.fail(bundleErr("chunk %x: %v", sum, err))
		}
		r, err := pipe.slot(stored, logical, codec)
		if err != nil {
			return BundleStats{}, err
		}
		if err := bundleReadFull(hr, r.payload, fmt.Sprintf("chunk %x payload", sum)); err != nil {
			return BundleStats{}, pipe.fail(err)
		}
		r.sum, r.logical, r.codec, r.ref = sum, logical, codec, false
		pipe.submit(r)
		st.StoredPayloadBytes += int64(stored)
		if codec == bundleCodecDeflate {
			st.CompressedRecords++
		} else {
			st.RawRecords++
		}
	}
	if err := pipe.flush(); err != nil {
		return BundleStats{}, err
	}

	foot := make([]byte, 32)
	if err := bundleReadFull(hr, foot, "footer"); err != nil {
		return BundleStats{}, err
	}
	want := hr.h.Sum(nil)
	var got [sha256.Size]byte
	if err := bundleReadFull(hr.r, got[:], "footer hash"); err != nil {
		return BundleStats{}, err
	}
	if string(foot[:8]) != bundleFooterMagic {
		return BundleStats{}, bundleErr("bad footer magic")
	}
	if !bytes.Equal(want, got[:]) {
		return BundleStats{}, bundleErr("whole-bundle SHA-256 mismatch")
	}
	if int64(binary.BigEndian.Uint64(foot[8:])) != st.StoredPayloadBytes ||
		int64(binary.BigEndian.Uint64(foot[16:])) != st.RawRecords ||
		int64(binary.BigEndian.Uint64(foot[24:])) != st.CompressedRecords {
		return BundleStats{}, bundleErr("footer statistics disagree with the records")
	}
	if _, err := hr.r.ReadByte(); err != io.EOF {
		return BundleStats{}, bundleErr("trailing bytes after the footer")
	}
	st.BundleBytes = hr.n + sha256.Size
	st.Status = "verified"
	st.FormatVersion = bundleFormatVersion
	st.finish()
	return st, nil
}
