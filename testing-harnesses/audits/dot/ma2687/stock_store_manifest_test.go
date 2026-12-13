package main

func (s *Store) ma2687StockReadBundleManifest(r bundleManifestRef) ([]byte, manifestV1, error) {
	m, data, err := s.readManifestSHA(r.uuid, r.sha)
	if err != nil {
		return nil, m, manifestUnavailable(err)
	}
	if len(data) > maxBundleManifest {
		return nil, m, bundleErr("manifest %s of %d bytes is too large for a bundle", r.uuid, len(data))
	}
	if _, err := parseBundleManifest(r.uuid, data, r.sha); err != nil {
		return nil, m, err
	}
	return data, m, nil
}
