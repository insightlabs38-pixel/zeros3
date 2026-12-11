package main

import "bytes"

func (s *Store) listMA1378Baseline(bucket, prefix, delimiter, startAfterKey string, maxKeys int) (listObjectsV2Page, error) {
	var page listObjectsV2Page
	lo := nsKey(bucket, prefix)
	from := lo
	if sk := nsKey(bucket, startAfterKey); startAfterKey != "" && sk > lo {
		from = sk
		// A cursor inside a delimiter group resumes after the whole group: a
		// page that emitted a common prefix ends its cursor on it (older
		// cursors name the group's last key, which this equally passes).
		if group, ok := listGroup(startAfterKey, prefix, delimiter); ok {
			end := nsPrefixEnd(group)
			if end == "" {
				return page, nil
			}
			from = nsKey(bucket, end)
		}
	}
	s.mu.Lock()
	if _, ok := s.buckets[bucket]; !ok {
		s.mu.Unlock()
		return page, errNoSuchBucket
	}
	view, release, err := s.nsObjectView(from)
	s.mu.Unlock()
	if err != nil {
		return page, err
	}
	defer release()
	if maxKeys <= 0 {
		return page, nil
	}

	var lastGroup, last []byte
	haveGroup, folded := false, 0
	for view.next() {
		ck := view.key
		if !bytes.HasPrefix(ck, []byte(lo)) {
			break
		}
		key := ck[len(bucket)+1:]
		if startAfterKey != "" && nsCmpBS(key, startAfterKey) <= 0 {
			continue
		}
		if delimiter != "" {
			if idx := bytes.Index(key[len(prefix):], []byte(delimiter)); idx >= 0 {
				cp := key[:len(prefix)+idx+len(delimiter)]
				if haveGroup && bytes.Equal(cp, lastGroup) {
					// Another key folding into the group already emitted: it adds no
					// result unit. Past a few, seek over the rest of the group.
					if folded++; folded == 8 {
						end := nsPrefixEnd(string(cp))
						if end == "" {
							break
						}
						view.seek(nsKey(bucket, end))
					}
					continue
				}
				if len(page.contents)+len(page.commonPrefixes) >= maxKeys {
					page.truncated = true
					break
				}
				page.commonPrefixes = append(page.commonPrefixes, string(cp))
				lastGroup = append(lastGroup[:0], cp...)
				haveGroup, folded = true, 0
				last = append(last[:0], cp...)
				continue
			}
		}
		if len(page.contents)+len(page.commonPrefixes) >= maxKeys {
			page.truncated = true
			break
		}
		entry, err := view.value()
		if err != nil {
			return listObjectsV2Page{}, s.nsFailed(err)
		}
		k := string(key)
		page.contents = append(page.contents, listedObject{key: k, entry: entry})
		last = append(last[:0], key...)
	}
	if err := s.nsFailed(view.err); err != nil {
		return listObjectsV2Page{}, err
	}
	page.lastConsumedKey = string(last)
	return page, nil
}
