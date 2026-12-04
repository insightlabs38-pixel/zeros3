from pathlib import Path
import difflib,sys

base=Path(sys.argv[1]).read_text()
out=Path(sys.argv[2]);out.mkdir(parents=True,exist_ok=True)

def s(x,a,b):
    assert x.count(a)==1,a
    return x.replace(a,b)

def sub(x,start,end,a,b):
    i=x.index(start);j=x.index(end,i+len(start))
    return x[:i]+s(x[i:j],a,b)+x[j:]

def write(name,src):
    (out/(name+'.patch')).write_text(''.join(difflib.unified_diff(base.splitlines(keepends=True),src.splitlines(keepends=True),'a/zeros3.go','b/zeros3.go')))

a=sub(base,'func (s *Store) ListPartsPage(', '// AbortMultipartUpload', '''	if maxParts <= 0 {
		return listPartsPage{}, nil
	}
	nums''','''	if maxParts <= 0 {
		return listPartsPage{}, nil
	}
	if len(up.parts) >= 128 {
		if page, ok := boundedPartsPage(up.parts, partNumberMarker, maxParts); ok {
			return page, nil
		}
	}
	nums''')
a=s(a,'// AbortMultipartUpload permanently invalidates uploadID.', '''// boundedPartsPage selects the same ascending entries and cursor without
// sorting the whole map. Unbounded internal callers use the normal fallback.
func boundedPartsPage(parts map[int]*multipartPart, marker, count int) (listPartsPage, bool) {
	var occupied [(maxPartNumber + 64) / 64]uint64
	n := 0
	for number := range parts {
		if number <= marker {
			continue
		}
		if number < 1 || number > maxPartNumber {
			return listPartsPage{}, false
		}
		occupied[number/64] |= uint64(1) << uint(number%64)
		n++
	}
	p := listPartsPage{parts: make([]*multipartPart, min(n, count)), truncated: n > count}
	i, last := 0, 0
	for block, word := range occupied {
		for word != 0 && i < len(p.parts) {
			last = block*64 + bits.TrailingZeros64(word)
			p.parts[i] = parts[last]
			i++
			word &= word - 1
		}
		if i == len(p.parts) {
			break
		}
	}
	if p.truncated {
		p.nextPartNumberMarker = last
	}
	return p, true
}

// AbortMultipartUpload permanently invalidates uploadID.''')
a=a.replace("// capped at maxParts entries. It re-sorts up.parts (a plain map) on every\n// call rather than maintaining a separate index -- parts-per-upload is\n// bounded by maxPartNumber (10000) and this mirrors the ordering approach\n// ListParts and ListMultipartUploads already use, so a page is always\n// correct even immediately after a part is replaced (UploadPart overwrites\n// the map entry in place, so a replaced part number never appears twice).","// capped at maxParts entries. Small maps use an ordered list of keys;\n// larger maps select from bounded part numbers without a maintained index.\n// Replacing a part still replaces its only current map entry.")
write('partbits',a)

a=sub(base,'func (s *Store) ListMultipartUploads(', '// multipartETag', '''	s.mu.Lock()
	if _, ok := s.buckets[bucket]; !ok {
		s.mu.Unlock()
		return listMultipartUploadsPage{}, errNoSuchBucket
	}
	var out []*multipartUpload
	for _, up := range s.uploads {
		if up.bucket == bucket && strings.HasPrefix(up.key, prefix) {
			out = append(out, up)
		}
	}
	s.mu.Unlock()
	sort.Slice(out, func(i, j int) bool {
		if out[i].key != out[j].key {
			return out[i].key < out[j].key
		}
		return out[i].uploadID < out[j].uploadID
	})

	var page listMultipartUploadsPage
	if maxUploads <= 0 {
		return page, nil
	}
	if keyMarker == "" {
		uploadIDMarker = ""
	}''','''	if keyMarker == "" {
		uploadIDMarker = ""
	}
	s.mu.Lock()
	if _, ok := s.buckets[bucket]; !ok {
		s.mu.Unlock()
		return listMultipartUploadsPage{}, errNoSuchBucket
	}
	var page listMultipartUploadsPage
	if maxUploads <= 0 {
		s.mu.Unlock()
		return page, nil
	}
	var out []*multipartUpload
	for _, up := range s.uploads {
		if up.bucket == bucket && strings.HasPrefix(up.key, prefix) &&
			afterMultipartMarker(up.key, up.uploadID, keyMarker, uploadIDMarker) {
			out = append(out, up)
		}
	}
	s.mu.Unlock()
	slices.SortFunc(out, func(a, b *multipartUpload) int {
		if cmp := strings.Compare(a.key, b.key); cmp != 0 {
			return cmp
		}
		return strings.Compare(a.uploadID, b.uploadID)
	})''')
a=sub(a,'func (s *Store) ListMultipartUploads(', '// multipartETag', '''		if !afterMultipartMarker(up.key, up.uploadID, keyMarker, uploadIDMarker) {
			continue
		}
		remainder''','''		remainder''')
write('uploadfilter',a)

a=sub(base,'func (s *Store) ListMultipartUploads(', '// multipartETag', '''				cp := prefix + remainder[:idx+len(delimiter)]''','''				cp := up.key[:len(prefix)+idx+len(delimiter)]''')
a=sub(a,'func (s *Store) ListMultipartUploads(', '// multipartETag', '''				page.commonPrefixes = append(page.commonPrefixes, cp)''','''				// Own only prefixes actually retained in the response.
				// With no supplied prefix the old concatenation already
				// returned a view into the selected upload's key.
				if prefix == "" {
					page.commonPrefixes = append(page.commonPrefixes, cp)
				} else {
					page.commonPrefixes = append(page.commonPrefixes, strings.Clone(cp))
				}''')
write('uploadgroups',a)

a=s(base,'''	h := md5.New() //nolint:gosec // S3-compatible multipart ETag construction, not a security use of MD5.
	for _, p := range parts {
		raw, err := hex.DecodeString(p.etag)
		if err != nil || len(raw) != md5.Size {
			return "", fmt.Errorf("multipart: part %d has a malformed stored etag", p.partNumber)
		}
		h.Write(raw)
	}
	return hex.EncodeToString(h.Sum(nil)) + "-" + strconv.Itoa(len(parts)), nil''','''	h := md5.New() //nolint:gosec // S3-compatible multipart ETag construction, not a security use of MD5.
	var raw [md5.Size]byte
	for _, p := range parts {
		if len(p.etag) != hex.EncodedLen(md5.Size) {
			return "", fmt.Errorf("multipart: part %d has a malformed stored etag", p.partNumber)
		}
		if _, err := hex.Decode(raw[:], []byte(p.etag)); err != nil {
			return "", fmt.Errorf("multipart: part %d has a malformed stored etag", p.partNumber)
		}
		h.Write(raw[:])
	}
	var result [2*md5.Size + 1 + 20]byte
	n := hex.Encode(result[:], h.Sum(raw[:0]))
	return string(strconv.AppendInt(append(result[:n], '-'), int64(len(parts)), 10)), nil''')
write('etag',a)

a=s(base,'''	index := journalPartPage(journalPartPageIndex, len(refs))
	for page := range slices.Chunk(refs, journalPartPageRows) {
		leaf := journalPartPage(journalPartPageLeaf, len(page))''','''	children := (len(refs) + journalPartPageRows - 1) / journalPartPageRows
	index := make([]byte, 0, journalPartPageHeader+children*sha256.Size)
	index = append(index, journalPartPageIndex...)
	index = binary.LittleEndian.AppendUint32(index, uint32(len(refs)))
	leaf := make([]byte, 0, journalPartPageHeader+min(len(refs), journalPartPageRows)*journalPartPageRow)
	for page := range slices.Chunk(refs, journalPartPageRows) {
		// publish consumes the bytes synchronously before this buffer is reused.
		leaf = append(leaf[:0], journalPartPageLeaf...)
		leaf = binary.LittleEndian.AppendUint32(leaf, uint32(len(page)))''')
write('pagebuf',a)

tag=lambda x:'\x60'+x+'\x60'
a=sub(base,'type completedPart struct {','// CreateMultipartUpload', '''	PartNumber int
	ETag       string''','''	PartNumber int    '''+tag('xml:"PartNumber"')+'''
	ETag       string '''+tag('xml:"ETag"'))
a=s(a,'''type completedPartXML struct {
	PartNumber int    '''+tag('xml:"PartNumber"')+'''
	ETag       string '''+tag('xml:"ETag"')+'''
}

''','')
a=s(a,'Part    []completedPartXML','Part    []completedPart')
a=s(a,'XMLName xml.Name           '+tag('xml:"CompleteMultipartUpload"'),'XMLName xml.Name        '+tag('xml:"CompleteMultipartUpload"'))
a=s(a,'''	parts := make([]completedPart, len(reqXML.Part))
	for i, p := range reqXML.Part {
		parts[i] = completedPart{PartNumber: p.PartNumber, ETag: p.ETag}
	}
	entry, _, err := srv.store.completeMultipartUpload(bucket, key, uploadID, parts, object)''','''	entry, _, err := srv.store.completeMultipartUpload(bucket, key, uploadID, reqXML.Part, object)''')
write('partxml',a)
