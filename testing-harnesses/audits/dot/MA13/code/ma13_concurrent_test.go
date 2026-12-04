package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMA13ConcurrentDeleteGroups(t *testing.T) {
	s, creds := ma13Open(t)
	type group struct {
		body       string
		keep, drop []string
	}
	var cases [4]group
	for g := range cases {
		c := &cases[g]
		c.body = "<Delete>"
		for k := range 12 {
			key := fmt.Sprintf("group-%d-key-%02d", g, k)
			w := httptest.NewRecorder()
			s.ServeHTTP(w, ma13Sign(t, creds, http.MethodPut, "/audit/"+key, []byte(key)))
			if w.Code != http.StatusOK {
				t.Fatalf("seed %s: %d %s", key, w.Code, w.Body.String())
			}
			if k%4 == 0 {
				c.keep = append(c.keep, key)
				c.body += "<Object><Key>" + key + "</Key><VersionId>other</VersionId></Object>"
			} else {
				c.drop = append(c.drop, key)
				c.body += "<Object><Key>" + key + "</Key><VersionId>null</VersionId></Object>"
			}
		}
		c.body += "</Delete>"
	}
	ready := make(chan struct{})
	out := make(chan *httptest.ResponseRecorder, len(cases))
	for _, c := range cases {
		r := ma13Sign(t, creds, http.MethodPost, "/audit?delete", []byte(c.body))
		go func() {
			w := httptest.NewRecorder()
			<-ready
			s.ServeHTTP(w, r)
			out <- w
		}()
	}
	close(ready)
	for range cases {
		w := <-out
		if w.Code != http.StatusOK || strings.Count(w.Body.String(), "<Deleted>") != 9 || strings.Count(w.Body.String(), "<Error>") != 3 {
			t.Fatalf("batch response: %d %s", w.Code, w.Body.String())
		}
	}
	for _, c := range cases {
		for _, set := range []struct {
			keys   []string
			status int
		}{{c.keep, 200}, {c.drop, 404}} {
			for _, key := range set.keys {
				w := httptest.NewRecorder()
				s.ServeHTTP(w, ma13Sign(t, creds, http.MethodHead, "/audit/"+key))
				if w.Code != set.status {
					t.Fatalf("retention of %s: %d want %d", key, w.Code, set.status)
				}
			}
		}
	}
}
