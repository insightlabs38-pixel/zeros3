package main

import (
	"bytes"
	"fmt"
	"testing"
	"time"
)

var ma3233Sink []byte

func BenchmarkMA3233Render(b *testing.B) {
	for _, n := range []int{0, 16, 1000} {
		for _, shape := range []string{"parts", "uploads", "escaped", "grouped"} {
			parts, uploads := listPartsPage{}, listMultipartUploadsPage{}
			when := time.Date(2026, 9, 7, 4, 2, 1, 789000123, time.UTC)
			pr := listPartsResult{Bucket: "b", Key: "example", UploadId: "u", MaxParts: n}
			ur := listMultipartUploadsResult{Bucket: "b", Prefix: "feature/", MaxUploads: n}
			if shape == "grouped" {
				ur.Delimiter = "/"
			}
			for i := range n {
				k := fmt.Sprintf("feature/f-%05d", i)
				if shape == "escaped" {
					k = fmt.Sprintf("feature/猫<&xyz--%05d", i)
				}
				if shape == "grouped" {
					uploads.commonPrefixes = append(uploads.commonPrefixes, k+"/")
					continue
				}
				uploads.uploads = append(uploads.uploads, &multipartUpload{key: k, uploadID: fmt.Sprintf("01821ab0-985e-7fd3-9b73-%012d", i), createdAt: when})
				parts.parts = append(parts.parts, &multipartPart{partNumber: i + 1, size: 65536, etag: fmt.Sprintf("%032x", i), uploadedAt: when})
			}
			stock := func() []byte {
				if shape == "parts" {
					r := pr
					for _, p := range parts.parts {
						r.Part = append(r.Part, partXML{PartNumber: p.partNumber, LastModified: iso8601(p.uploadedAt), ETag: `"` + p.etag + `"`, Size: p.size})
					}
					return r.appendXML(make([]byte, 0, 512))
				}
				r := ur
				for _, u := range uploads.uploads {
					r.Upload = append(r.Upload, uploadXML{Key: u.key, UploadId: u.uploadID, Initiated: iso8601(u.createdAt)})
				}
				for _, p := range uploads.commonPrefixes {
					r.CommonPrefixes = append(r.CommonPrefixes, xmlCommonPrefix{Prefix: p})
				}
				return r.appendXML(make([]byte, 0, 512))
			}
			direct := func() []byte {
				if shape == "parts" {
					return pr.appendCapturedParts(parts)
				}
				return ur.appendCapturedUploads(uploads)
			}
			if !bytes.Equal(stock(), direct()) {
				b.Fatal("renderer control differs", shape, n)
			}
			for _, modern := range []bool{false, true} {
				b.Run(fmt.Sprintf("%s/%d/%v", shape, n, modern), func(b *testing.B) {
					f := stock
					if modern {
						f = direct
					}
					b.ReportAllocs()
					for i := 0; i < b.N; i++ {
						ma3233Sink = f()
					}
				})
			}
		}
	}
}
