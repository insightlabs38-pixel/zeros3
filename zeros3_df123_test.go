package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"math/rand/v2"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// TestDF123HeldDescriptorDropsEvicted: a serving handle that still holds a
// descriptor whose path the cache evicted (its file removed or replaced) gives
// it back and reads through a fresh one, as a fresh get would; nothing stays
// referenced after close.
func TestDF123HeldDescriptorDropsEvicted(t *testing.T) {
	g1CDCSpecific(t, "layout")
	s, sums, locs, _ := df64Store(t, 8, 16<<10, 64<<10, 0)
	st := s.packSnap()
	h := &packHandles{fds: &s.fds}
	want, err := s.casReadH(sums[0], nil, h)
	mustOK(t, err)
	if len(h.held) != 1 {
		t.Fatalf("holds %d descriptors", len(h.held))
	}
	old := h.held[0]
	path := st.packs[locs[0].pack].path
	if old.path != path {
		t.Fatalf("held %s, read %s", old.path, path)
	}
	opens := s.fds.opens.Load()
	got, err := s.casReadH(sums[0], nil, h) // a live held descriptor is reused
	mustOK(t, err)
	if n := s.fds.opens.Load() - opens; n != 0 || !bytes.Equal(got, want) {
		t.Fatalf("reuse opened %d", n)
	}
	s.fds.evict(path)
	if !old.dead.Load() || old.refs != 1 {
		t.Fatalf("evicted descriptor: dead=%v refs=%d", old.dead.Load(), old.refs)
	}
	got, err = s.casReadH(sums[0], nil, h)
	mustOK(t, err)
	if !bytes.Equal(got, want) {
		t.Fatal("bytes differ after eviction")
	}
	if s.fds.opens.Load()-opens != 1 || len(h.held) != 1 || h.held[0] == old || old.refs != 0 {
		t.Fatalf("after eviction: opens=%d held=%d same=%v oldrefs=%d", s.fds.opens.Load()-opens, len(h.held), h.held[0] == old, old.refs)
	}
	h.close()
	if r := df64Refs(&s.fds); r != 0 {
		t.Fatalf("%d descriptor references held after close", r)
	}
}

// TestDF123ListReleasesDescriptors: a LIST page reads its manifests through
// one handle, opens each pack at most once, and leaves no descriptor referenced
// on success or on a manifest failure.
func TestDF123ListReleasesDescriptors(t *testing.T) {
	srv, keys := df68Store(t, 300, 123)
	for range 2 {
		srv.store.purgeReadCaches()
		opens := srv.store.fds.opens.Load()
		got := df68Compare(t, srv, "bkt", "list-type=2")
		if got.code != http.StatusOK {
			t.Fatal(got.code)
		}
		if n, p := srv.store.fds.opens.Load()-opens, int64(len(srv.store.packSnap().packs)); n > p {
			t.Fatalf("one page opened %d descriptors for %d packs", n, p)
		}
		if r := df64Refs(&srv.store.fds); r != 0 {
			t.Fatalf("%d descriptor references held after LIST", r)
		}
	}
	page, err := srv.store.ListObjectsV2("bkt", "", "", "", 1000)
	if err != nil || len(page.contents) != len(keys) {
		t.Fatal(err, len(page.contents))
	}
	e := page.contents[len(page.contents)/2].entry
	saved := e.manifestSHA256
	e.manifestSHA256[0] ^= 0xff
	srv.store.purgeReadCaches()
	got := df68Compare(t, srv, "bkt", "list-type=2")
	e.manifestSHA256 = saved
	if got.code != http.StatusInternalServerError {
		t.Fatal(got.code)
	}
	if r := df64Refs(&srv.store.fds); r != 0 {
		t.Fatalf("%d descriptor references held after a failed LIST", r)
	}
}

// df123DeleteOracle is the request decoding parseDeleteObjects replaces.
func df123DeleteOracle(body []byte) (deleteObjectsRequestXML, error) {
	var req deleteObjectsRequestXML
	err := xml.Unmarshal(body, &req)
	return req, err
}

func df123CheckDelete(t testing.TB, body []byte) (plain bool) {
	t.Helper()
	want, werr := df123DeleteOracle(body)
	got, gerr := parseDeleteObjects(body)
	if (werr == nil) != (gerr == nil) || werr == nil && !reflect.DeepEqual(got, want) {
		t.Fatalf("body %q:\n got %+v %v\nwant %+v %v", body, df123DeleteShow(got), gerr, df123DeleteShow(want), werr)
	}
	if p, ok := parseDeleteObjectsPlain(body); ok {
		if werr != nil || !reflect.DeepEqual(p, want) {
			t.Fatalf("plain path accepted %q: %+v, encoding/xml: %+v %v", body, df123DeleteShow(p), df123DeleteShow(want), werr)
		}
		return true
	}
	return false
}

func df123DeleteShow(r deleteObjectsRequestXML) string {
	s := fmt.Sprintf("%v quiet=%v [", r.XMLName, r.Quiet)
	for _, o := range r.Objects {
		if o.Key == nil {
			s += "<nil>"
		} else {
			s += strconv.Quote(*o.Key)
		}
		s += "/" + strconv.Quote(o.VersionID) + " "
	}
	return s + "]"
}

// df123Pick returns one of the pieces a DeleteObjects body is built from:
// mostly what clients send, plus every form the plain path must refuse.
func df123Text(r *rand.Rand) string {
	parts := []string{"k", "dir/", "a b", "日本", "\U0001F600", "&amp;", "&lt;", "&gt;", "&quot;", "&apos;", "&#34;", "&#39;",
		"&#xA;", "&#x9;", "&#xD;", "&#10;", "&#0;", "&#x1F600;", "&#xd800;", "&#xFFFE;", "&#X41;", "&#;", "&#x;", "&bogus;",
		"&amp", "&", "]]>", "]]", ">", "]", "\r", "\r\n", "\n", "\t", "\x00", "\x01", "\x7f", "\xff", "\xc3", "\uFFFE",
		"<![CDATA[x]]>", "<!--c-->", " ", "  true ", "true", "false", "1", "0", "TRUE", "yes", "%2F", "null", "&#1114112;",
		"&#00000065;", "&#x000041;", "&#123456789;", "]&#93;>", "]]&gt;"}
	var b strings.Builder
	for range r.IntN(4) {
		b.WriteString(parts[r.IntN(len(parts))])
	}
	return b.String()
}

func df123DeleteBody(r *rand.Rand) []byte {
	var b strings.Builder
	ws := func() {
		if r.IntN(3) == 0 {
			b.WriteString([]string{" ", "\n", "\t", "\n  ", "\r\n", ""}[r.IntN(6)])
		}
	}
	switch r.IntN(8) {
	case 0:
		b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	case 1:
		b.WriteString(`<?xml version="1.0"?>`)
	case 2:
		b.WriteString([]string{`<?xml version="1.0" encoding="utf-8"?>`, `<?xml version='1.0'?>`, `<?xml version="1.1"?>`,
			`<?xml version="1.0" encoding="ISO-8859-1"?>`, "\uFEFF", " ", "<!--x-->", "junk"}[r.IntN(8)])
	}
	ws()
	b.WriteString([]string{"<Delete>", "<Delete>", `<Delete xmlns="http://s3.amazonaws.com/doc/2006-03-01/">`, `<Delete xmlns="">`,
		`<Delete xmlns="a&amp;b">`, `<Delete foo="1">`, "<Delete >", "<s3:Delete xmlns:s3=\"x\">", "<Deletes>", "<delete>"}[r.IntN(10)])
	for range r.IntN(6) {
		ws()
		switch r.IntN(10) {
		case 0, 1:
			b.WriteString("<Quiet>" + df123Text(r) + "</Quiet>")
		case 2:
			b.WriteString([]string{"<Quiet/>", "<Other>x</Other>", "text", "<!--c-->", "<Quiet>true</Quiet><Quiet>false</Quiet>"}[r.IntN(5)])
		default:
			b.WriteString("<Object>")
			for range r.IntN(4) {
				ws()
				switch r.IntN(6) {
				case 0, 1, 2:
					b.WriteString("<Key>" + df123Text(r) + "</Key>")
				case 3:
					b.WriteString("<VersionId>" + df123Text(r) + "</VersionId>")
				case 4:
					b.WriteString([]string{"<Key/>", "<Key a=\"1\">k</Key>", "<ETag>e</ETag>", "<Key>k</key>", "<Key>k"}[r.IntN(5)])
				}
			}
			ws()
			b.WriteString("</Object>")
		}
	}
	ws()
	if r.IntN(12) != 0 {
		b.WriteString("</Delete>")
	}
	if r.IntN(5) == 0 {
		b.WriteString([]string{"trailing", "<x>", "\x00", "</Delete>", " <Delete/>"}[r.IntN(5)])
	}
	return []byte(b.String())
}

// TestDF123DeleteObjectsParserMatchesEncodingXML: on generated bodies and their
// byte mutations the direct reader yields exactly encoding/xml's value and
// accepts only what encoding/xml accepts; the shapes clients send take it.
func TestDF123DeleteObjectsParserMatchesEncodingXML(t *testing.T) {
	r := rand.New(rand.NewPCG(123, 1))
	plain, valid := 0, 0
	for range 200000 {
		body := df123DeleteBody(r)
		if r.IntN(4) == 0 && len(body) > 0 {
			i := r.IntN(len(body))
			switch r.IntN(3) {
			case 0:
				body[i] ^= byte(1 << r.IntN(8))
			case 1:
				body = append(body[:i:i], body[i+1:]...)
			default:
				body = append(body[:i:i], append([]byte{"<>&;]/\r\x00 \xff"[r.IntN(10)]}, body[i:]...)...)
			}
		}
		if df123CheckDelete(t, body) {
			plain++
		}
		if _, err := df123DeleteOracle(body); err == nil {
			valid++
		}
	}
	if plain < valid/5 { // the generator is weighted toward forms the plain path refuses
		t.Fatalf("plain path took %d of %d valid bodies", plain, valid)
	}
	// Bodies encoding/xml itself writes (as minio-go does), with every byte a key can hold.
	type obj struct {
		Key       string `xml:"Key"`
		VersionID string `xml:"VersionId,omitempty"`
	}
	type del struct {
		XMLName xml.Name `xml:"Delete"`
		Quiet   bool     `xml:"Quiet"`
		Objects []obj    `xml:"Object"`
	}
	for i := range 2000 {
		d := del{Quiet: i%2 == 0}
		for j := range 1 + r.IntN(20) {
			k := make([]rune, 1+r.IntN(12))
			for n := range k {
				k[n] = []rune{rune(r.IntN(128)), rune(0x80 + r.IntN(0x800)), rune(0x10000 + r.IntN(0x1000)), '"', '\'', '&', '<', '>', '\t', '\n', '\r'}[r.IntN(11)]
			}
			d.Objects = append(d.Objects, obj{Key: string(k), VersionID: []string{"", "null", "v" + strconv.Itoa(j)}[r.IntN(3)]})
		}
		body, err := xml.Marshal(d)
		mustOK(t, err)
		if i%3 == 0 {
			body = append([]byte(xml.Header), body...)
		}
		if _, err := df123DeleteOracle(body); err == nil && !df123CheckDelete(t, body) {
			t.Fatalf("a body encoding/xml wrote left the plain path: %q", body)
		}
	}
	// The shape AWS SDKs send.
	sdk := []byte(`<Delete xmlns="http://s3.amazonaws.com/doc/2006-03-01/"><Object><Key>a/b c&amp;d</Key></Object><Object><Key>x</Key><VersionId>null</VersionId></Object><Quiet>true</Quiet></Delete>`)
	// botocore 1.45 (escapes CR and LF, leaves tab and quote raw).
	boto := []byte("<Delete xmlns=\"http://s3.amazonaws.com/doc/2006-03-01/\"><Object><Key>a&amp;b\tc&#xD;&#xA;\"</Key></Object><Object><Key>x</Key><VersionId>null</VersionId></Object><Quiet>true</Quiet></Delete>")
	for _, b := range [][]byte{sdk, boto} {
		if !df123CheckDelete(t, b) {
			t.Fatalf("a client's shape left the plain path: %q", b)
		}
	}
}

func FuzzDF123DeleteObjectsParser(f *testing.F) {
	r := rand.New(rand.NewPCG(123, 2))
	for range 64 {
		f.Add(df123DeleteBody(r))
	}
	f.Fuzz(func(t *testing.T, body []byte) { df123CheckDelete(t, body) })
}

// df123IncumbentRawQueryParams is parseRawQueryParams as of fe1f3f01.
func df123IncumbentRawQueryParams(rawQuery string) (map[string]string, error) {
	out := map[string]string{}
	if rawQuery == "" {
		return out, nil
	}
	for _, p := range strings.Split(rawQuery, "&") {
		if p == "" {
			continue
		}
		rawK, rawV := p, ""
		if idx := strings.IndexByte(p, '='); idx >= 0 {
			rawK, rawV = p[:idx], p[idx+1:]
		}
		dk, err := percentDecodeToBytes(rawK)
		if err != nil {
			return nil, err
		}
		dv, err := percentDecodeToBytes(rawV)
		if err != nil {
			return nil, err
		}
		key := string(dk)
		if _, dup := out[key]; dup {
			return nil, fmt.Errorf("duplicate query parameter %q", key)
		}
		out[key] = string(dv)
	}
	return out, nil
}

func df123QueryText(r *rand.Rand, n int) string {
	const alpha = "%%%0123456789aAfFgG+/=&-_.~ zX"
	b := make([]byte, r.IntN(n+1))
	for i := range b {
		b[i] = alpha[r.IntN(len(alpha))]
		if r.IntN(40) == 0 {
			b[i] = byte(r.IntN(256))
		}
	}
	return string(b)
}

// TestDF123QueryDecoding: the allocation-free decoders agree with
// percentDecodeToBytes and the incumbent presign parameter parser, errors
// included, and the canonical query still excludes exactly the decoded name.
func TestDF123QueryDecoding(t *testing.T) {
	r := rand.New(rand.NewPCG(123, 3))
	for range 300000 {
		s := df123QueryText(r, 12)
		want, werr := percentDecodeToBytes(s)
		got, gerr := percentDecodeString(s)
		if fmt.Sprint(werr) != fmt.Sprint(gerr) || werr == nil && got != string(want) {
			t.Fatalf("%q: %q %v, want %q %v", s, got, gerr, want, werr)
		}
		for _, w := range []string{string(want), string(want) + "x", strings.TrimSuffix(string(want), string(want[len(want)-min(1, len(want)):])), "", df123QueryText(r, 3)} {
			if eq := percentDecodesTo(s, w); eq != (werr == nil && string(want) == w) {
				t.Fatalf("percentDecodesTo(%q, %q) = %v (decoded %q %v)", s, w, eq, want, werr)
			}
		}
		q := df123QueryText(r, 40)
		if r.IntN(3) == 0 {
			q += "&X-Amz-Signature=" + df123QueryText(r, 8)
		}
		pm, perr := parseRawQueryParams(q)
		im, ierr := df123IncumbentRawQueryParams(q)
		if fmt.Sprint(perr) != fmt.Sprint(ierr) || perr == nil && !reflect.DeepEqual(pm, im) {
			t.Fatalf("%q: %v %v, incumbent %v %v", q, pm, perr, im, ierr)
		}
	}
	for _, q := range []string{"X-Amz-Signature=s&a=1", "X-Amz-%53ignature=s&a=1", "X-Amz-Signaturex=s&a=1", "x-amz-signature=s"} {
		c, err := sigv4CanonicalQueryExcluding(q, "X-Amz-Signature")
		mustOK(t, err)
		if want := strings.Contains(q, "Signaturex") || strings.HasPrefix(q, "x-"); strings.Contains(c, "ignature") != want {
			t.Fatalf("%q -> %q", q, c)
		}
	}
}
