package main

import (
	"container/list"
	"sync"
)

type ma1730BeforeCtx struct {
	s      *Store
	open   map[[32]byte]authBody
	path   map[[32]byte]bool
	budget int64
	// overlay resolves a not-yet-published candidate record (proof, probes).
	overlay    map[[32]byte]*authRecord
	gzipReplay *repIRStreamDecodeOptions
	// fetched counts logical CAS bytes read, the unit of read amplification.
	fetched int64
	// pieces is a request-local FIFO of verified chunks shared by every body of
	// the closure (a base chunk is often read through several dependents).
	pmu        sync.Mutex // guards pieces, pieceLRU, pieceBytes and fetched
	pieces     map[[32]byte][]byte
	pieceLRU   list.List // of [32]byte, least recently used first (P8: a FIFO re-inflated roaming bases)
	pieceAt    map[[32]byte]*list.Element
	pieceBytes int64
	pieceCap   int64
	// sparse lets a ranged read of at most authSpanReadMax bytes read only the blocks of restartable
	// pieces it needs; spans holds them (same budget as pieces). Longer reads decode pieces whole.
	sparse          bool
	structuredRange bool         // native structured base seeks for small output requests
	win             *packWindows // sparse reads: raw pack windows around the records they missed
	// prefetch lets bodies read the pieces a read will need on up to authPrefetchWorkers
	// goroutines ahead of it (served reads); fly single-flights a piece being read.
	prefetch  bool
	release   func() // leaves Store.auth.active (served reads)
	pf        chan struct{}
	pfwg      sync.WaitGroup
	fly       map[[32]byte]chan struct{}
	spans     map[[32]byte][]authSpan
	spanOrder [][32]byte
	spanBytes int64
	// wc, when set, shares decoded windows of delta bodies between the readers of one planning pass.
	wc *authWinCache
	// frameCap is how many decoded frames each in-memory delta body keeps (0: 16); a proof or a planning reader
	// walking a chain of deltas revisits the frames of its bases.
	frameCap int
	st       authReadStats
	// cc, when set, is the store's chunk cache: served reads share the verified chunks their dependencies
	// revisit (base chunks are read by every dependent). Proofs, verification and pricing read storage.
	cc      *chunkCache
	ccEpoch uint64
	// tag is the journal digest of the manifest a served read resolved (DF50; zero otherwise): the chunk and
	// program cache entries it inserts carry it, so a prune of that manifest evicts them.
	tag   [32]byte
	pcGen uint64 // the program cache generation the served read began under
	agen  uint64 // the authority generation it began under (entries of an older one leave at a purge point)
	// ranged lets windowed bodies serve part of a frame by executing its program over authenticated inputs
	// instead of reconstructing and digest-checking the whole frame. Proofs and verification leave it off.
	ranged bool
	// pc, set only for served reads, is the store's compiled XD frame cache (a serving cache, never proof).
	pc *xdProgCache
	// pcScan: this served request continues the previous one on its content; its units are admitted at once.
	pcScan bool
	// topRec is the record a served read already loaded for its own content: record returns it instead of
	// loading and parsing it a second time. It is not an overlay: a B10 reload may still replace it.
	topRec *authRecord
	// trace, when set, observes reconstruction events: 'r' chunk requested, 'c' chunk fetched, 'w' window reconstructed,
	// 'p' program parsed, 'i' pinned interval read (experiments only; sha names the chunk or the record).
	trace func(kind byte, sha [32]byte, off, n int64)
}
