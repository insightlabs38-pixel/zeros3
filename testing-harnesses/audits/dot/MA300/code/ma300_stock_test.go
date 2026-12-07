package main

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"strconv"
)

func stockMultipartETag300(parts []*multipartPart) (string, error) {
	h := md5.New() //nolint:gosec // S3-compatible multipart ETag construction, not a security use of MD5.
	for _, p := range parts {
		raw, err := hex.DecodeString(p.etag)
		if err != nil || len(raw) != md5.Size {
			return "", fmt.Errorf("multipart: part %d has a malformed stored etag", p.partNumber)
		}
		h.Write(raw)
	}
	return hex.EncodeToString(h.Sum(nil)) + "-" + strconv.Itoa(len(parts)), nil
}
