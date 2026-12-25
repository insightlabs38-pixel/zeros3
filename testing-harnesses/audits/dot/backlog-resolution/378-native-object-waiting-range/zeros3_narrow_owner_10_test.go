package main

// Exact owner test helper declarations extracted from zeros3_fb02_checksum_test.go.
import (
	"encoding/base64"
	"encoding/binary"
	"bytes"
	"hash/crc32"
	"fmt"
	"encoding/hex"
	"net/http"
	"io"
	"crypto/sha1"
	"crypto/sha256"
	"strconv"
	"strings"
	"time"
	"encoding/xml"
)

func fb02RefCRC64NVME(b []byte) uint64 {
	crc := ^uint64(0)
	for _, c := range b {
		crc ^= uint64(c)
		for i := 0; i < 8; i++ {
			if crc&1 == 1 {
				crc = crc>>1 ^ 0x9a6c9329ac4bc9b5
			} else {
				crc >>= 1
			}
		}
	}
	return ^crc
}

func fb02Sum(name string, b []byte) []byte {
	switch name {
	case "crc32":
		return binary.BigEndian.AppendUint32(nil, crc32.ChecksumIEEE(b))
	case "crc32c":
		return binary.BigEndian.AppendUint32(nil, crc32.Checksum(b, crc32.MakeTable(crc32.Castagnoli)))
	case "crc64nvme":
		return binary.BigEndian.AppendUint64(nil, fb02RefCRC64NVME(b))
	case "sha1":
		s := sha1.Sum(b) //nolint:gosec // see import.
		return s[:]
	case "sha256":
		s := sha256.Sum256(b)
		return s[:]
	}
	panic(name)
}

func fb02B64(name string, b []byte) string {
	return base64.StdEncoding.EncodeToString(fb02Sum(name, b))
}

type fb02TrailerPut struct {
	key      string
	payload  []byte
	sizes    []int
	unsigned bool
	algo     string
	xTrailer string                   // "" = x-amz-checksum-<algo>, "-" = omitted
	value    string                   // "" = the payload's real checksum
	lines    func([]string) []string  // the trailer lines before the blank one
	raw      func([]byte) []byte      // the encoded body
	hdr      map[string]string        // unsigned extra headers
	resign   func(prev string) string // override the trailer signature
}

func fb02TrailerSig(signer testSigner, when time.Time, prev, canon string) string {
	date := when.UTC().Format("20060102")
	scope := fmt.Sprintf("%s/%s/s3/aws4_request", date, signer.region)
	kDate := testHMAC([]byte("AWS4"+signer.secretKey), date)
	kSigning := testHMAC(testHMAC(testHMAC(kDate, signer.region), "s3"), "aws4_request")
	return hex.EncodeToString(testHMAC(kSigning, strings.Join([]string{
		"AWS4-HMAC-SHA256-TRAILER", when.UTC().Format("20060102T150405Z"), scope, prev, testHexSHA256([]byte(canon)),
	}, "\n")))
}

func (f *putFixture) putTrailer(c fb02TrailerPut) (int, string) {
	f.t.Helper()
	mode := "STREAMING-AWS4-HMAC-SHA256-PAYLOAD-TRAILER"
	if c.unsigned {
		mode = "STREAMING-UNSIGNED-PAYLOAD-TRAILER"
	}
	if c.algo == "" {
		c.algo = "crc32c"
	}
	req, err := http.NewRequest(http.MethodPut, f.ts.URL+"/b/"+c.key, nil)
	if err != nil {
		f.t.Fatal(err)
	}
	req.Header.Set("Content-Encoding", "aws-chunked")
	req.Header.Set("X-Amz-Decoded-Content-Length", strconv.Itoa(len(c.payload)))
	signed := []string{"content-encoding", "x-amz-decoded-content-length"}
	switch c.xTrailer {
	case "":
		req.Header.Set("X-Amz-Trailer", "x-amz-checksum-"+c.algo)
		signed = append(signed, "x-amz-trailer")
	case "-":
	default:
		req.Header.Set("X-Amz-Trailer", c.xTrailer)
		signed = append(signed, "x-amz-trailer")
	}
	now := time.Now()
	signTestRequest(f.t, req, f.signer, req.URL.Path, req.URL.RawQuery, nil, now, &signOpts{payloadHash: mode, extraSignedHeaders: signed})
	for k, v := range c.hdr {
		req.Header.Set(k, v)
	}
	auth := req.Header.Get("Authorization")
	seed := auth[strings.LastIndex(auth, "Signature=")+len("Signature="):]
	frames := signedAWSFrames(f.signer, now, seed, c.payload, c.sizes)
	var b bytes.Buffer
	for i, fr := range frames {
		if c.unsigned {
			fmt.Fprintf(&b, "%x\r\n", fr.declared)
		} else {
			fmt.Fprintf(&b, "%x;chunk-signature=%s\r\n", fr.declared, fr.sig)
		}
		if i < len(frames)-1 {
			b.Write(fr.data)
			b.WriteString("\r\n")
		}
	}
	value := c.value
	if value == "" {
		value = fb02B64(c.algo, c.payload)
	}
	canon := "x-amz-checksum-" + c.algo + ":" + value
	lines := []string{canon}
	if !c.unsigned {
		sig := fb02TrailerSig(f.signer, now, frames[len(frames)-1].sig, canon+"\n")
		if c.resign != nil {
			sig = c.resign(frames[len(frames)-1].sig)
		}
		lines = append(lines, "x-amz-trailer-signature:"+sig)
	}
	if c.lines != nil {
		lines = c.lines(lines)
	}
	for _, l := range lines {
		b.WriteString(l + "\r\n")
	}
	b.WriteString("\r\n")
	body := b.Bytes()
	if c.raw != nil {
		body = c.raw(body)
	}
	req.Body, req.ContentLength = io.NopCloser(bytes.NewReader(body)), int64(len(body))
	resp, err := f.ts.Client().Do(req)
	if err != nil {
		f.t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var e s3ErrorBody
	_ = xml.Unmarshal(raw, &e)
	return resp.StatusCode, e.Code
}
