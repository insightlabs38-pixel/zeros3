package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type ref99Panel struct {
	batch   []compactCandidate
	data    map[[32]byte][]byte
	logical int64
}

func ref99Records(t *testing.T, root string, seen map[[32]byte]bool, unique bool) ref99Panel {
	t.Helper()
	var p ref99Panel
	p.data = map[[32]byte][]byte{}
	var paths []string
	e := filepath.WalkDir(root, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.IsDir() {
			paths = append(paths, path)
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	slices.Sort(paths)
	for _, path := range paths {
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		ch := newCDCChunker(bytes.NewReader(b))
		for {
			v, e := ch.nextView()
			if e == io.EOF {
				break
			}
			if e != nil {
				ch.release()
				t.Fatal(e)
			}
			id := sha256.Sum256(v)
			if _, ok := p.data[id]; ok || unique && seen[id] {
				continue
			}
			p.data[id] = bytes.Clone(v)
			p.batch = append(p.batch, compactCandidate{sum: id, size: int64(len(v))})
			p.logical += int64(len(v))
			seen[id] = true
		}
		ch.release()
	}
	return p
}

type ref99Pack struct {
	size, pageBytes int64
	relative        int
	codecs          map[byte]int
}

func ref99Write(t *testing.T, p ref99Panel, r *packRefEnc) ref99Pack {
	t.Helper()
	if len(p.batch) == 0 {
		return ref99Pack{}
	}
	c := newPackCompressor()
	c.static = packStaticRecords
	c.ref = r
	type encoded struct {
		id      [32]byte
		logical int
		z       []byte
		codec   byte
	}
	var data []encoded
	result := ref99Pack{codecs: map[byte]int{}}
	for _, row := range p.batch {
		b := p.data[row.sum]
		v, k := c.encode(b)
		if k == packCodecRel {
			result.relative++
		}
		data = append(data, encoded{row.sum, len(b), bytes.Clone(v), k})
		result.codecs[k]++
	}
	if result.relative == 0 {
		r = nil
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	b, e := s.newPackBuilder(tierWarm, nil, len(data))
	if e != nil {
		t.Fatal(e)
	}
	if r != nil {
		for i, z := range r.pages {
			logical := min(refPageSize, len(r.data)-i*refPageSize)
			plain, e := decodeRefPage(z, uint32(logical), r.sums[i])
			if e != nil || !bytes.Equal(plain, r.data[i*refPageSize:i*refPageSize+logical]) {
				t.Fatal("verified reference page", e)
			}
			b.addEncoded(r.sums[i], logical, z, packCodecRefPage)
			result.pageBytes += int64(len(z)) + packRecordBytes
		}
	}
	for _, v := range data {
		b.addEncoded(v.id, v.logical, v.z, v.codec)
	}
	path, entries, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	info, e := s.publishPack(tierWarm, path, entries)
	if e != nil {
		t.Fatal("native physical pack", e)
	}
	result.size = info.size
	// Native CAS reader verifies the full body against its original digest.
	for _, row := range p.batch {
		v, e := s.casReadExcluding(row.sum, nil)
		if e != nil || !bytes.Equal(v, p.data[row.sum]) {
			t.Fatal("verified relative read", e)
		}
	}
	return result
}
func ref99Segments(r *packRefEnc) map[[32]byte]int {
	out := map[[32]byte]int{}
	if r == nil {
		return out
	}
	for _, s := range refSegments(nil, r.data, 0) {
		b := r.data[s.off : s.off+s.n]
		out[sha256.Sum256(b)] = len(b)
	}
	return out
}
func TestBacklogRef99(t *testing.T) {
	root := os.Getenv("ZEROS3_REF99_ROOT")
	for _, family := range []string{"ref64-structured/cldr-dates", "ref64-structured/formatjs-locale", "ref64-structured/certmgr-crd", "ref72-structured/gateway-crd"} {
		t.Run(filepath.Base(family), func(t *testing.T) {
			dirs, e := os.ReadDir(filepath.Join(root, family))
			if e != nil {
				t.Fatal(e)
			}
			var labels []string
			for _, d := range dirs {
				if d.IsDir() {
					labels = append(labels, d.Name())
				}
			}
			slices.Sort(labels)
			for _, unique := range []bool{false, true} {
				t.Run(fmt.Sprint(unique), func(t *testing.T) {
					seen := map[[32]byte]bool{}
					priorPages := map[[32]byte]bool{}
					priorSegments := map[[32]byte]int{}
					var previous, anchor *packRefEnc
					for _, label := range labels {
						p := ref99Records(t, filepath.Join(root, family, label), seen, unique)
						if len(p.batch) == 0 {
							continue
						}
						read := func(id [32]byte) ([]byte, error) {
							b, ok := p.data[id]
							if !ok {
								return nil, fmt.Errorf("missing owned input")
							}
							return b, nil
						}
						c := newPackCompressor()
						c.static = packStaticRecords
						at := time.Now()
						r, e := choosePackReference(p.batch, read, c, nil)
						if e != nil {
							t.Fatal(e)
						}
						chosen := time.Since(at)
						independent := ref99Write(t, p, r)
						var exactPageBytes int64
						pageHits, segmentHits, segmentBytes := 0, 0, 0
						if r != nil && independent.relative > 0 {
							for i, z := range r.pages {
								if priorPages[r.sums[i]] {
									pageHits++
									exactPageBytes += int64(len(z)) + packRecordBytes
								}
							}
							for id, n := range ref99Segments(r) {
								if _, ok := priorSegments[id]; ok {
									segmentHits++
									segmentBytes += n
								}
							}
						}
						var reuse ref99Pack
						var reuseCost int64
						if previous != nil {
							reuse = ref99Write(t, p, previous)
							// Counterfactual external reference price: local physical proof pack
							// remains intact. If prior reference survives, charge every page pointer.
							reuseCost = reuse.size - reuse.pageBytes
							if reuse.relative > 0 {
								reuseCost += int64(len(previous.pages))*40 + 32
							}
						}
						var anchorPack ref99Pack
						var anchorCost int64
						if anchor != nil && len(labels) > 2 {
							anchorPack = ref99Write(t, p, anchor)
							anchorCost = anchorPack.size - anchorPack.pageBytes
							if anchorPack.relative > 0 {
								anchorCost += int64(len(anchor.pages))*40 + 32
							}
						}
						nref := 0
						refBytes := 0
						if r != nil && independent.relative > 0 {
							nref = len(r.pages)
							refBytes = len(r.data)
							for _, id := range r.sums {
								priorPages[id] = true
							}
							for id, n := range ref99Segments(r) {
								priorSegments[id] = n
							}
							if anchor == nil {
								anchor = r
							}
							previous = r
						}
						dedupCost := independent.size - exactPageBytes + int64(pageHits)*40
						t.Logf("family=%s generation=%s global_dedup=%t records=%d logical=%d independent_pack=%d independent_rel=%d ref_data=%d ref_pages=%d ref_stored=%d identical_pages=%d exact_page_bytes=%d exact_segment_hits=%d exact_segment_bytes=%d same_page_counterfactual=%d stable_ref_proof_pack=%d stable_ref_rel=%d stable_ref_external_counterfactual=%d fixed_anchor_proof_pack=%d fixed_anchor_rel=%d fixed_anchor_external_counterfactual=%d selection_wall=%s", strings.TrimPrefix(family, "ref64-structured/"), label, unique, len(p.batch), p.logical, independent.size, independent.relative, refBytes, nref, independent.pageBytes, pageHits, exactPageBytes, segmentHits, segmentBytes, dedupCost, reuse.size, reuse.relative, reuseCost, anchorPack.size, anchorPack.relative, anchorCost, chosen)
					}
				})
			}
		})
	}
}
