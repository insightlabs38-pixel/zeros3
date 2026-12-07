package main

func ma340Materialize(data []byte, reach *reachManifest) (manifestV1, error) {
	m, _, e := decodeBinaryManifestShared338(data, false, nil, reach)
	return m, e
}
