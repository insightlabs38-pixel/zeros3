package main

import (
	"sort"
	"strings"
)

func (s *Store) listMultipartUploadsStock1663(bucket, prefix, delimiter, keyMarker, uploadIDMarker string, maxUploads int) (listMultipartUploadsPage, error) {
	s.mu.Lock()
	if _, ok := s.buckets[bucket]; !ok {
		s.mu.Unlock()
		return listMultipartUploadsPage{}, errNoSuchBucket
	}
	if maxUploads <= 0 {
		s.mu.Unlock()
		return listMultipartUploadsPage{}, nil
	}
	var out []*multipartUpload
	if keyMarker == "" {
		for _, up := range s.uploads {
			if up.bucket == bucket && strings.HasPrefix(up.key, prefix) {
				out = append(out, up)
			}
		}
	} else {
		for _, up := range s.uploads {
			if up.bucket == bucket && strings.HasPrefix(up.key, prefix) && afterMultipartMarker(up.key, up.uploadID, keyMarker, uploadIDMarker) {
				out = append(out, up)
			}
		}
	}
	s.mu.Unlock()
	// A flat page only needs maxUploads+1 accepted entries to prove
	// truncation. Do bounded selection on the detached pointer slice.
	if delimiter == "" && maxUploads > 0 &&
		len(out) >= 4096 && maxUploads <= len(out)/8 {
		out = multipartFlatTop(out, maxUploads+1)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].key != out[j].key {
			return out[i].key < out[j].key
		}
		return out[i].uploadID < out[j].uploadID
	})

	var page listMultipartUploadsPage
	if keyMarker == "" {
		uploadIDMarker = ""
	}

	var lastGroupPrefix string
	haveGroup := false
	var lastKey, lastUploadID string
	haveLast := false
	for _, up := range out {
		if !afterMultipartMarker(up.key, up.uploadID, keyMarker, uploadIDMarker) {
			continue
		}
		remainder := up.key[len(prefix):]
		if delimiter != "" {
			if idx := strings.Index(remainder, delimiter); idx >= 0 {
				cp := prefix + remainder[:idx+len(delimiter)]
				if cp <= keyMarker || (haveGroup && cp == lastGroupPrefix) {
					// Either already surfaced as this exact CommonPrefix on
					// an earlier page (cp <= keyMarker: see the doc comment
					// above), or another member of the group this page has
					// already emitted (haveGroup): in both cases this
					// upload adds no new result unit, but it does advance
					// the cursor past it.
					lastKey, lastUploadID = up.key, up.uploadID
					haveLast = true
					continue
				}
				if len(page.uploads)+len(page.commonPrefixes) >= maxUploads {
					page.truncated = true
					break
				}
				page.commonPrefixes = append(page.commonPrefixes, cp)
				lastGroupPrefix = cp
				haveGroup = true
				lastKey, lastUploadID = up.key, up.uploadID
				haveLast = true
				continue
			}
		}
		if len(page.uploads)+len(page.commonPrefixes) >= maxUploads {
			page.truncated = true
			break
		}
		page.uploads = append(page.uploads, up)
		lastKey, lastUploadID = up.key, up.uploadID
		haveLast = true
	}
	if page.truncated && haveLast {
		page.nextKeyMarker = lastKey
		page.nextUploadIDMarker = lastUploadID
	}
	return page, nil
}
