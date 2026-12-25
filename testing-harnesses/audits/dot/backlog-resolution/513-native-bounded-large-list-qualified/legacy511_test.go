package main

import (
	"encoding/xml"
	"net/http"
)

func (srv *Server) legacy511List(w http.ResponseWriter, bucket, rawQuery string) {
	listType, prefix, delimiter, continuationToken, encodingType, maxKeys, err := parseListObjectsV2Query(rawQuery)
	if err != nil {
		writeS3Error(w, "InvalidArgument", err.Error(), "/"+bucket)
		return
	}
	// ZeroS3 implements only the V2 listing API; the legacy V1 GET-bucket
	// listing shape (no list-type param) is rejected explicitly rather
	// than silently misinterpreted as V2.
	if listType != "2" {
		writeS3Error(w, "InvalidArgument", "only list-type=2 (ListObjectsV2) is supported", "/"+bucket)
		return
	}

	var startAfterKey string
	if continuationToken != "" {
		startAfterKey, err = decodeContinuationToken(continuationToken)
		if err != nil {
			writeS3Error(w, "InvalidArgument", "invalid continuation token", "/"+bucket)
			return
		}
	}

	page, err := srv.store.ListObjectsV2(bucket, prefix, delimiter, startAfterKey, maxKeys)
	if err != nil {
		writeBucketOrInternalError(w, err, "/"+bucket)
		return
	}

	// The body is the ListBucketResult schema above, appended directly; a
	// manifest error discards it before any status is written.
	urlKeys := encodingType == "url"
	// Capacity: fixed markup, the values, 20 size digits and an eighth of each
	// key for escapes; only an escape-heavy page grows the buffer.
	size := 512 + len(bucket) + 3*(len(prefix)+len(delimiter)) + 2*len(continuationToken)
	for _, obj := range page.contents {
		size += 176 + len(obj.key) + len(obj.key)/8 + len(obj.entry.etag)
	}
	for _, cp := range page.commonPrefixes {
		size += 48 + len(cp) + len(cp)/8
	}
	b := append(make([]byte, 0, size), xml.Header+"<ListBucketResult>"...)
	b = xmlAppendElem(b, "Name", bucket)
	b = xmlAppendListKey(b, "Prefix", prefix, urlKeys)
	if delimiter != "" {
		b = xmlAppendListKey(b, "Delimiter", delimiter, urlKeys)
	}
	b = xmlAppendInt(b, "MaxKeys", int64(maxKeys))
	if encodingType != "" {
		b = xmlAppendElem(b, "EncodingType", encodingType)
	}
	b = xmlAppendInt(b, "KeyCount", int64(len(page.contents)+len(page.commonPrefixes)))
	b = xmlAppendBool(b, "IsTruncated", page.truncated)
	if continuationToken != "" {
		b = xmlAppendElem(b, "ContinuationToken", continuationToken)
	}
	if page.truncated {
		b = xmlAppendElem(b, "NextContinuationToken", encodeContinuationToken(page.lastConsumedKey))
	}
	// This page uses each verified manifest only for its timestamp. Reuse
	// bounded decode scratch without changing DF123's descriptor lifetime.
	h := &packHandles{fds: &srv.store.fds, scratch: true}
	closePage := func() {
		h.close()
		h.buf, h.out = nil, nil
	}
	for _, obj := range page.contents {
		createdAt, merr := srv.store.manifestCreatedAt(obj.entry, h)
		if cap(h.buf)+cap(h.out) > 256<<10 {
			h.buf, h.out = nil, nil
		}
		if merr != nil {
			closePage()
			writeS3Error(w, "InternalError", merr.Error(), "/"+bucket)
			return
		}
		b = xmlAppendListKey(append(b, "<Contents>"...), "Key", obj.key, urlKeys)
		b = appendISO8601(append(b, "<LastModified>"...), createdAt)
		b = xmlAppendETag(append(b, "</LastModified>"...), obj.entry.etag)
		b = xmlAppendInt(b, "Size", obj.entry.size)
		b = append(b, "<StorageClass>STANDARD</StorageClass></Contents>"...)
	}
	closePage()
	for _, cp := range page.commonPrefixes {
		b = append(xmlAppendListKey(append(b, "<CommonPrefixes>"...), "Prefix", cp, urlKeys), "</CommonPrefixes>"...)
	}
	writeXMLBody(w, http.StatusOK, append(b, "</ListBucketResult>"...))
}
