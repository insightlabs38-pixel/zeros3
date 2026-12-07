package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"math/rand/v2"
	"reflect"
	"runtime"
	"testing"
	"time"
)

type listToken172 struct {
	XMLName               xml.Name          `xml:"ListBucketResult"`
	Name                  string            `xml:"Name"`
	Prefix                string            `xml:"Prefix"`
	Delimiter             string            `xml:"Delimiter,omitempty"`
	MaxKeys               int               `xml:"MaxKeys"`
	EncodingType          string            `xml:"EncodingType,omitempty"`
	KeyCount              int               `xml:"KeyCount"`
	IsTruncated           bool              `xml:"IsTruncated"`
	ContinuationToken     string            `xml:"ContinuationToken,omitempty"`
	NextContinuationToken string            `xml:"NextContinuationToken,omitempty"`
	Contents              []recordToken172  `xml:"Contents"`
	CommonPrefixes        []xmlCommonPrefix `xml:"CommonPrefixes,omitempty"`
}
type recordToken172 xmlContent

func (c *recordToken172) UnmarshalXML(d *xml.Decoder, begin xml.StartElement) error {
	for {
		token, err := d.Token()
		if err != nil {
			return err
		}
		switch x := token.(type) {
		case xml.StartElement:
			var ptr any
			switch x.Name.Local {
			case "Key":
				ptr = &c.Key
			case "LastModified":
				ptr = &c.LastModified
			case "ETag":
				ptr = &c.ETag
			case "Size":
				ptr = &c.Size
			case "StorageClass":
				ptr = &c.StorageClass
			}
			if ptr == nil {
				if err := d.Skip(); err != nil {
					return err
				}
			} else if err := d.DecodeElement(ptr, &x); err != nil {
				return err
			}
		case xml.EndElement:
			if x.Name == begin.Name {
				return nil
			}
		}
	}
}

func normalize172(x listToken172) listBucketResult {
	var rows []xmlContent
	for _, r := range x.Contents {
		rows = append(rows, xmlContent(r))
	}
	return listBucketResult{XMLName: x.XMLName, Name: x.Name, Prefix: x.Prefix, Delimiter: x.Delimiter, MaxKeys: x.MaxKeys, EncodingType: x.EncodingType, KeyCount: x.KeyCount, IsTruncated: x.IsTruncated, ContinuationToken: x.ContinuationToken, NextContinuationToken: x.NextContinuationToken, Contents: rows, CommonPrefixes: x.CommonPrefixes}
}
func TestLR172SchemaAwareParsing(t *testing.T) {
	b := page295(t, 5, "next")
	for _, v := range [][]byte{
		b, []byte("<ListBucketResult/>"),
		[]byte("<ListBucketResult><Contents><Size> 501 </Size><Unknown><Size>1</Size></Unknown><Key>a</Key><Key>b</Key></Contents></ListBucketResult>"),
		[]byte("<ListBucketResult xmlns='http://s3.amazonaws.com/doc/2006-03-01/' xmlns:q='x'><Contents><q:Size>12</q:Size><Key>a&amp;b</Key></Contents></ListBucketResult>"),
		[]byte("<ListBucketResult><Contents><Size>11x</Size></Contents></ListBucketResult>"),
		[]byte("<ListBucketResult><Contents><Key><Nested>deep</Nested>ref</Key><Size /></Contents></ListBucketResult>"),
		[]byte("<ListBucketResult><Contents><Size>9223372036854775808</Size></Contents></ListBucketResult>"),
		b[:len(b)/3],
		append(bytes.Clone(b), []byte(" arbitrary trailing")...),
	} {
		var a listBucketResult
		var f listToken172
		ea, ef := xml.Unmarshal(v, &a), xml.Unmarshal(v, &f)
		if fmt.Sprint(ea) != fmt.Sprint(ef) || ea == nil && !reflect.DeepEqual(a, normalize172(f)) {
			t.Fatal("wire semantics", string(v), ea, ef, a, f)
		}
	}
	for _, n := range []int{32, 1000, 4000} {
		data := page295(t, n, "next")
		for r := range 6 {
			for q := range 3 {
				arm := (r + q) % 3
				var a, b runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&a)
				start := time.Now()
				count := max(9, min(400, 30000/n))
				for range count {
					if arm == 1 {
						var p listToken172
						if e := xml.NewDecoder(bytes.NewReader(data)).Decode(&p); e != nil || len(p.Contents) != n {
							t.Fatal(e, n)
						}
					} else {
						var p listBucketResult
						if e := xml.NewDecoder(bytes.NewReader(data)).Decode(&p); e != nil || len(p.Contents) != n {
							t.Fatal(e, n)
						}
					}
				}
				ns := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&b)
				fmt.Printf("LR172 %d %d %d %d %d %d\n", n, r, arm, count, b.TotalAlloc-a.TotalAlloc, ns)
			}
		}
	}
}

func TestLR172GeneratedListForms(t *testing.T) {
	rng := rand.New(rand.NewPCG(172, 671))
	fragments := []string{
		"<Key>ab&amp;c</Key>", "<Key><![CDATA[raw<>]]></Key>",
		"<Key>head<Nested>ignored</Nested>tail</Key>", "<q:Key xmlns:q='ext'>ns</q:Key>",
		"<Size> +3 </Size>", "<Size>  </Size>", "<Size>9.2</Size>", "<Size>-9</Size>",
		"<LastModified>2026-10-08T20:18:11Z</LastModified>",
		"<Unknown><Size>83</Size></Unknown>", "<!--json {}-->", "<StorageClass>WARM</StorageClass>",
		"<ETag>one</ETag><ETag>two</ETag>", "<Key>utf8 α</Key>", "<StorageClass>frozen",
	}
	for i := range 3500 {
		var v bytes.Buffer
		v.WriteString("<ListBucketResult xmlns='namespace/root'>")
		for range 1 + rng.IntN(7) {
			v.WriteString("<Contents>")
			for range 1 + rng.IntN(11) {
				v.WriteString(fragments[rng.IntN(len(fragments))])
			}
			v.WriteString("</Contents>")
		}
		v.WriteString("<IsTruncated>false</IsTruncated></ListBucketResult>")
		a, b := listBucketResult{}, listToken172{}
		e, f := xml.Unmarshal(v.Bytes(), &a), xml.Unmarshal(v.Bytes(), &b)
		if (e == nil) != (f == nil) || e == nil && !reflect.DeepEqual(a, normalize172(b)) {
			t.Fatal(i, e, f, a, b)
		}
	}
}
