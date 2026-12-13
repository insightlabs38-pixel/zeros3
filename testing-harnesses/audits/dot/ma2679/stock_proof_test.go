package main

import (
	"fmt"
	"io"
	"os"
	"slices"
)

func (im *bundleImporter) ma2679StockRecord(sum [32]byte, data, payload []byte, codec byte) error {
	s := im.s
	im.res.LogicalBytes += int64(len(data))
	if _, serr := s.casStat(sum); serr == nil {
		d := slices.Clone(data)
		if err := im.proofs().submit(func(p *importProofs, h *packHandles) error {
			if _, rerr := s.casReadH(sum, nil, h); rerr == nil {
				p.reused.Add(1)
				return nil
			}
			// Every existing copy is corrupt: add a verified loose copy.
			if perr := s.casRepairPublish(sum, d); perr != nil {
				return perr
			}
			if _, rerr := s.casRead(sum); rerr != nil {
				return fmt.Errorf("bundle import: chunk %x is still unreadable after repair: %w", sum, rerr)
			}
			p.repaired.Add(1)
			return nil
		}); err != nil {
			return err
		}
	} else if !os.IsNotExist(serr) {
		return serr
	} else {
		if im.sink == nil {
			im.sink = im.newSink()
		}
		if aerr := im.sink.putRecord(sum, data, payload, codec); aerr != nil {
			return aerr
		}
		im.res.ChunksImported++
	}
	fireTestHook(hookBundleChunk)
	return nil
}

func (s *Store) ma2679StockImport(r io.Reader) (BundleImportResult, error) {
	im := s.newBundleImporter()
	defer im.close()
	st, err := readBundle(r, bundleSink{descriptor: im.descriptor, manifest: im.manifest, record: im.ma2679StockRecord, payload: im.setPayload})
	if err != nil {
		return im.res, err
	}
	im.res.PayloadBytesRead = st.StoredPayloadBytes
	return im.publish()
}
