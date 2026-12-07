package main

import "net/http"

func stockListPartsPage303(w http.ResponseWriter, bucket, key, uploadID string, marker, limit int, page listPartsPage) {
	result := listPartsResult{
		Bucket: bucket, Key: key, UploadId: uploadID,
		PartNumberMarker:     marker,
		NextPartNumberMarker: page.nextPartNumberMarker,
		MaxParts:             limit,
		IsTruncated:          page.truncated,
	}
	for _, p := range page.parts {
		result.Part = append(result.Part, partXML{
			PartNumber: p.partNumber, LastModified: iso8601(p.uploadedAt),
			ETag: `"` + p.etag + `"`, Size: p.size,
		})
	}
	writeXML(w, http.StatusOK, result)
}

func reservedListPartsPage303(w http.ResponseWriter, bucket, key, uploadID string, marker, limit int, page listPartsPage) {
	result := listPartsResult{
		Bucket: bucket, Key: key, UploadId: uploadID,
		PartNumberMarker:     marker,
		NextPartNumberMarker: page.nextPartNumberMarker,
		MaxParts:             limit,
		IsTruncated:          page.truncated,
		Part:                 make([]partXML, 0, len(page.parts)),
	}
	for _, p := range page.parts {
		result.Part = append(result.Part, partXML{
			PartNumber: p.partNumber, LastModified: iso8601(p.uploadedAt),
			ETag: `"` + p.etag + `"`, Size: p.size,
		})
	}
	writeXML(w, http.StatusOK, result)
}
