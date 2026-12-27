package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

func stockDatasetCatalog2161(b []byte) (refs []datasetRef, err error) {
	var file struct {
		Version   int                        `json:"version"`
		Templates map[string]json.RawMessage `json:"templates"`
		Gen       []json.RawMessage          `json:"gen"`
		Refs      map[string]json.RawMessage `json:"refs"`
	}
	raw := map[string]json.RawMessage{}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, fmt.Errorf("catalog: %w", err)
	}
	if raw["refs"] != nil {
		if err := json.Unmarshal(b, &file); err != nil {
			return nil, fmt.Errorf("catalog: %w", err)
		}
		if raw = file.Refs; file.Version > 1 || len(file.Templates) > 0 || len(file.Gen) > 0 {
			return nil, errors.New("catalog: only plain references of version 1 are read, without templates and generated ones")
		}
	}
	for key, v := range raw {
		bad := func(why string) ([]datasetRef, error) { return nil, fmt.Errorf("catalog: %q: %s", key, why) }
		if key == "" || strings.HasPrefix(key, "/") || strings.HasSuffix(key, "/") || slices.ContainsFunc(strings.Split(key, "/"), func(p string) bool { return p == "" || p == "." || p == ".." }) {
			return bad("not a name of an object")
		}
		ref := datasetRef{key: key, n: -1}
		var text string
		var parts []json.RawMessage
		switch {
		case len(v) > 0 && v[0] == '{': // metadata written as JSON
			ref.data = v
		case json.Unmarshal(v, &text) == nil:
			if s, ok := strings.CutPrefix(text, "base64:"); ok {
				if ref.data, err = base64.StdEncoding.DecodeString(s); err != nil {
					return bad(err.Error())
				}
			} else {
				ref.data = []byte(text)
			}
		case json.Unmarshal(v, &parts) == nil && (len(parts) == 1 || len(parts) == 3) && json.Unmarshal(parts[0], &ref.url) == nil && ref.url != "":
			if len(parts) == 3 && (json.Unmarshal(parts[1], &ref.off) != nil || json.Unmarshal(parts[2], &ref.n) != nil || ref.off < 0 || ref.n < 0) {
				return bad("a reference is [url], or [url, offset, length]")
			}
		default:
			return bad("neither a text nor a reference")
		}
		refs = append(refs, ref)
	}
	slices.SortFunc(refs, func(a, b datasetRef) int { return strings.Compare(a.key, b.key) })
	return refs, nil
}
