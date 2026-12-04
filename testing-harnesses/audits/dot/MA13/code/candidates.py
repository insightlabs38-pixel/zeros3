"""Rebuild five standalone diffs from the pinned production file."""
from pathlib import Path
import difflib
import sys

base=Path(sys.argv[1]).read_text()
dst=Path(sys.argv[2]); dst.mkdir(parents=True,exist_ok=True)

def swap(s, old, new):
    assert s.count(old)==1, old
    return s.replace(old,new)

def write(name, body):
    (dst/(name+'.patch')).write_text(''.join(difflib.unified_diff(base.splitlines(keepends=True), body.splitlines(keepends=True), 'a/zeros3.go','b/zeros3.go')))

s=swap(base,'''	v, err := base64.StdEncoding.DecodeString(b64)
	n, perr := strconv.Atoi(parts)
	return err == nil && len(v) == algo.size() && perr == nil && n >= 1 && n <= maxPartNumber && strconv.Itoa(n) == parts''','''	// A nonzero leading digit, together with Atoi's decimal syntax, makes
	// the count canonical without building a decimal string to compare.
	if len(parts) == 0 || parts[0] < '1' || parts[0] > '9' {
		return false
	}
	n, err := strconv.Atoi(parts)
	if err != nil || n > maxPartNumber {
		return false
	}
	var buf [36]byte // Max checksum is 32 B; padded input can decode to <= 33.
	if base64.StdEncoding.DecodedLen(len(b64)) <= len(buf) {
		size, err := base64.StdEncoding.Decode(buf[:], []byte(b64))
		return err == nil && size == algo.size()
	}
	// DecodeString accepts CR/LF in base64, so long encoded text alone
	// cannot reject an otherwise valid checksum.
	v, err := base64.StdEncoding.DecodeString(b64)
	return err == nil && len(v) == algo.size()''')
write('composite',s)

s=swap(base,'''	return base64.RawURLEncoding.EncodeToString([]byte(continuationTokenVersion + lastKey))''','''	var prefix [128]byte
	raw := append(prefix[:0], continuationTokenVersion...)
	raw = append(raw, lastKey...)
	return base64.RawURLEncoding.EncodeToString(raw)''')
s=swap(s,'''	raw, err := base64.RawURLEncoding.DecodeString(tok)
	if err != nil {
		return "", fmt.Errorf("invalid continuation token")
	}
	s := string(raw)
	if !strings.HasPrefix(s, continuationTokenVersion) {
		return "", fmt.Errorf("unsupported or corrupt continuation token")
	}
	return strings.TrimPrefix(s, continuationTokenVersion), nil''','''	var short [128]byte
	n := base64.RawURLEncoding.DecodedLen(len(tok))
	raw := short[:]
	if n > len(short) {
		raw = make([]byte, n)
	}
	n, err := base64.RawURLEncoding.Decode(raw, []byte(tok))
	if err != nil {
		return "", fmt.Errorf("invalid continuation token")
	}
	raw = raw[:n]
	if !bytes.HasPrefix(raw, []byte(continuationTokenVersion)) {
		return "", fmt.Errorf("unsupported or corrupt continuation token")
	}
	return string(raw[len(continuationTokenVersion):]), nil''')
write('cursor',s)

s=swap(base, 'mpQuery, _ := url.ParseQuery(rawQuery)', 'mpQuery, queryErr := url.ParseQuery(rawQuery)')
s=swap(s,'srv.handleListObjectsV2(w, bucket, rawQuery)','srv.handleListObjectsV2(w, bucket, mpQuery, queryErr)')
prefix='(listType, prefix, delimiter, continuationToken, encodingType string, maxKeys int, err error)'
a='func parseListObjectsV2Query(rawQuery string) '+prefix+' {\n\tvalues, err := url.ParseQuery(rawQuery)\n'
s=swap(s,a,a+'''	return parseListObjectsV2Values(values, err)
}

func parseListObjectsV2Values(values url.Values, parseErr error) '''+prefix+''' {
	err = parseErr
''')
s=swap(s,'''func (srv *Server) handleListObjectsV2(w http.ResponseWriter, bucket, rawQuery string) {
	listType, prefix, delimiter, continuationToken, encodingType, maxKeys, err := parseListObjectsV2Query(rawQuery)''','''func (srv *Server) handleListObjectsV2(w http.ResponseWriter, bucket string, values url.Values, queryErr error) {
	listType, prefix, delimiter, continuationToken, encodingType, maxKeys, err := parseListObjectsV2Values(values, queryErr)''')
write('listparse',s)

s=swap(base,'''	for _, o := range req.Objects {
		if o.Key == nil || *o.Key == "" {
			writeS3Error(w, "MalformedXML", "every Object in the Delete request needs a Key", res)
			return
		}
	}''','''	var eligible int
	for _, o := range req.Objects {
		if o.Key == nil || *o.Key == "" {
			writeS3Error(w, "MalformedXML", "every Object in the Delete request needs a Key", res)
			return
		}
		if o.VersionID == "" || o.VersionID == "null" {
			eligible++
		}
	}''')
s=swap(s,'''	mutations := make([]*rootCommitReq, 0, len(req.Objects))
	for _, o := range req.Objects {
		if o.VersionID == "" || o.VersionID == "null" {
			mutations = append(mutations, &rootCommitReq{bucket: bucket, key: *o.Key, deleteRoot: true})
		}
	}''','''	// submitRootCommits joins the whole submitted batch before returning.
	// Keep the group's fixed request headers together without changing order.
	rows := make([]rootCommitReq, eligible)
	mutations := make([]*rootCommitReq, 0, eligible)
	for _, o := range req.Objects {
		if o.VersionID == "" || o.VersionID == "null" {
			req := &rows[len(mutations)]
			req.bucket, req.key, req.deleteRoot = bucket, *o.Key, true
			mutations = append(mutations, req)
		}
	}''')
write('delete',s)

s=swap(base,'''	if c.size > c.limit-n || len(c.cache) >= verifiedBodyMaxEntries {
		type candidate struct {''','''	if c.size > c.limit-n || len(c.cache) >= verifiedBodyMaxEntries {
		if price == nil && c.evictOneIfSufficient(n) {
			c.admitVerifiedBody(key, data, elapsed, n)
			return
		}
		type candidate struct {''')
s=swap(s,'''	c.cache[key] = &verifiedBody{data: data, seq: c.clock, buildNS: elapsed}
	c.size += n''','''	c.admitVerifiedBody(key, data, elapsed, n)
}

// evictOneIfSufficient handles an unambiguous unpriced single victim. With
// ties, pinned entries or a larger deficit, preserve the collective planner.
func (c *verifiedBodyCache) evictOneIfSufficient(n int) bool {
	var oldest *verifiedBody
	var key verifiedReplayRevision
	tied := false
	for k, body := range c.cache {
		if body.refs > 0 {
			continue
		}
		if oldest == nil || body.seq < oldest.seq {
			oldest, key, tied = body, k, false
		} else if body.seq == oldest.seq {
			tied = true
		}
	}
	if oldest == nil || tied || c.size-cap(oldest.data) > c.limit-n || len(c.cache) > verifiedBodyMaxEntries {
		return false
	}
	delete(c.cache, key)
	c.stats.Evicted++
	c.size -= cap(oldest.data)
	return true
}

func (c *verifiedBodyCache) admitVerifiedBody(key verifiedReplayRevision, data []byte, elapsed int64, n int) {
	c.cache[key] = &verifiedBody{data: data, seq: c.clock, buildNS: elapsed}
	c.size += n''')
write('verified',s)
