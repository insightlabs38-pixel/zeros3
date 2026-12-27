package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

type reservation2280 struct {
	Slot   string `json:"slot"`
	Bytes  int    `json:"bytes"`
	Digest string `json:"digest"`
}
type decision2280 struct {
	Kind   string `json:"kind"`
	Slot   string `json:"slot"`
	Digest string `json:"digest,omitempty"`
	Data   []byte `json:"data,omitempty"`
}

func TestBacklogPACEOrderedReservation2280(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base227/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("reserved2280"))
	cred := Credentials{AccessKeyID: "LOCAL2280", SecretAccessKey: "OwnedReservationStudy"}
	native := NewServer(s, cred, "us-east-1")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut && strings.Contains(r.URL.Path, "/timed/") {
			time.Sleep(8 * time.Millisecond)
		}
		native.ServeHTTP(w, r)
	}))
	defer srv.Close()
	cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
	ctx := context.Background()
	get := func(key string) ([]byte, int, error) {
		r, b, e := cfg.signAndDo(ctx, http.MethodGet, syncObjectPath("reserved2280", key), nil, nil)
		if e != nil {
			return nil, 0, e
		}
		return b, r.StatusCode, nil
	}
	put := func(key string, data []byte) (int, error) {
		r, _, e := cfg.signAndDo(ctx, http.MethodPut, syncObjectPath("reserved2280", key), data, map[string]string{"If-None-Match": "*"})
		if e != nil {
			return 0, e
		}
		return r.StatusCode, nil
	}
	enc := func(v any) []byte { b, e := json.Marshal(v); must(e); return b }
	verify := func(slot string) (decision2280, error) {
		// The reference intentionally has no public namespace projection until the
		// exact metadata slot exists and a matching value or explicit abort is read.
		m, status, e := get(slot + "/reserve")
		if e != nil || status != 200 {
			return decision2280{}, fmt.Errorf("no reserved slot: %d %v", status, e)
		}
		var r reservation2280
		if e = json.Unmarshal(m, &r); e != nil {
			return decision2280{}, e
		}
		d, status, e := get(slot + "/decision")
		if e != nil || status != 200 {
			return decision2280{}, fmt.Errorf("unresolved decision: %d %v", status, e)
		}
		var v decision2280
		if e = json.Unmarshal(d, &v); e != nil {
			return v, e
		}
		if v.Slot != slot || r.Slot != slot {
			return v, fmt.Errorf("slot differs")
		}
		switch v.Kind {
		case "abort":
			if len(v.Data) != 0 || v.Digest != "" {
				return v, fmt.Errorf("invalid abort")
			}
		case "data":
			if len(v.Data) != r.Bytes || v.Digest != r.Digest || fmt.Sprintf("%x", sha256.Sum256(v.Data)) != r.Digest {
				return v, fmt.Errorf("exact promise differs")
			}
		default:
			return v, fmt.Errorf("unknown decision")
		}
		return v, nil
	}
	for i := 0; i < 36; i++ {
		slot := fmt.Sprintf("control/%02d", i)
		data := raw[i*1237 : i*1237+(64<<10)]
		digest := fmt.Sprintf("%x", sha256.Sum256(data))
		reserve := enc(reservation2280{slot, len(data), digest})
		payload := enc(decision2280{Kind: "data", Slot: slot, Digest: digest, Data: data})
		abort := enc(decision2280{Kind: "abort", Slot: slot})
		status, e := put(slot+"/reserve", reserve)
		must(e)
		if status != 200 {
			t.Fatal(status)
		}
		if _, e = verify(slot); e == nil {
			t.Fatal("reservation treated as visible data")
		}
		var statuses [2]int
		switch i % 3 {
		case 0:
			statuses[0], e = put(slot+"/decision", payload)
			must(e)
			statuses[1], e = put(slot+"/decision", abort)
			must(e)
		case 1:
			statuses[1], e = put(slot+"/decision", abort)
			must(e)
			statuses[0], e = put(slot+"/decision", payload)
			must(e)
		case 2:
			var wg sync.WaitGroup
			var errs [2]error
			wg.Add(2)
			go func() { defer wg.Done(); statuses[0], errs[0] = put(slot+"/decision", payload) }()
			go func() { defer wg.Done(); statuses[1], errs[1] = put(slot+"/decision", abort) }()
			wg.Wait()
			for _, e := range errs {
				must(e)
			}
		}
		if !((statuses[0] == 200 && statuses[1] == 412) || (statuses[0] == 412 && statuses[1] == 200)) {
			t.Fatal("exact single outcome", statuses)
		}
		for j := 0; j < 3; j++ {
			v, e := verify(slot)
			must(e)
			if (v.Kind == "data") != (statuses[0] == 200) {
				t.Fatal("different resolution", v.Kind, statuses)
			}
			if v.Kind == "data" && !bytes.Equal(v.Data, data) {
				t.Fatal("exact data")
			}
		}
	}
	// Detached orphan control: data PUT before failed/unpublished reservation
	// may occupy storage but no ordered slot is visible.
	d := enc(decision2280{Kind: "data", Slot: "orphan", Digest: fmt.Sprintf("%x", sha256.Sum256(raw[:200])), Data: raw[:200]})
	status, e := put("orphan/decision", d)
	must(e)
	if status != 200 {
		t.Fatal(status)
	}
	if _, e = verify("orphan"); e == nil {
		t.Fatal("unpublished data visible")
	}
	// Same metadata+decision work, actual owned-server-shaped request latency.
	// Normal comparison excludes reader aborts; latency is diagnostic local only.
	for rep := 0; rep < 2; rep++ {
		for j := 0; j < 2; j++ {
			arm := (rep + j) % 2
			var samples []time.Duration
			for i := 0; i < 12; i++ {
				slot := fmt.Sprintf("timed/%d/%d/%d", rep, arm, i)
				data := raw[i*1777 : i*1777+(128<<10)]
				digest := fmt.Sprintf("%x", sha256.Sum256(data))
				reserve := enc(reservation2280{slot, len(data), digest})
				payload := enc(decision2280{Kind: "data", Slot: slot, Digest: digest, Data: data})
				start := time.Now()
				if arm == 0 {
					status, e := put(slot+"/decision", payload)
					must(e)
					if status != 200 {
						t.Fatal(status)
					}
					status, e = put(slot+"/reserve", reserve)
					must(e)
					if status != 200 {
						t.Fatal(status)
					}
				} else {
					var wg sync.WaitGroup
					var statuses [2]int
					var errs [2]error
					wg.Add(2)
					go func() { defer wg.Done(); statuses[0], errs[0] = put(slot+"/decision", payload) }()
					go func() { defer wg.Done(); statuses[1], errs[1] = put(slot+"/reserve", reserve) }()
					wg.Wait()
					for _, e := range errs {
						must(e)
					}
					if statuses[0] != 200 || statuses[1] != 200 {
						t.Fatal(statuses)
					}
				}
				samples = append(samples, time.Since(start))
				v, e := verify(slot)
				must(e)
				if v.Kind != "data" || !bytes.Equal(v.Data, data) {
					t.Fatal("actual exact acknowledged data")
				}
			}
			var total time.Duration
			for _, d := range samples {
				total += d
			}
			t.Logf("mode=%d rep=%d average=%s exact 12 successful reservations; same two PUT and two GET", arm, rep, total/time.Duration(len(samples)))
		}
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
	t.Log("36 stable outcomes, explicit abort or exact durable data; unreserved orphan not visible")
}
