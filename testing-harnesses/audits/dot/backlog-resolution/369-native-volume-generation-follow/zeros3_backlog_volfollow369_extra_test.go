package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestBacklogVolumeFollow369IdleEpoch(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	v, e := s.VolumeCreate(4096, VolumeGeometry{Block: 4096, Fanout: 64})
	if e != nil {
		t.Fatal(e)
	}
	cc, stop := context.WithCancel(ctx)
	c := follow369Start(s, cc, v.Volume, v.Gen)
	follow369Wait(t, s, v.Volume, 1)
	if e = s.ops.wait(ctx, time.Second); e != nil {
		t.Fatal("idle follower holds actual maintenance grace period", e)
	}
	stop()
	if r := follow369Get(t, c); !errors.Is(r.e, context.Canceled) {
		t.Fatal(r.e)
	}
	for range 100 {
		cc, stop := context.WithCancel(ctx)
		c := follow369Start(s, cc, v.Volume, v.Gen)
		follow369Wait(t, s, v.Volume, 1)
		stop()
		if r := follow369Get(t, c); !errors.Is(r.e, context.Canceled) {
			t.Fatal(r.e)
		}
		follow369Wait(t, s, v.Volume, 0)
	}
	shared, e := OpenStoreShared(s.root)
	if e == nil {
		if r, e := shared.VolumeWaitReader(ctx, v.Volume, 0); r != nil || e == nil {
			t.Fatal("readonly follow permitted", e)
		}
		shared.Close()
	} else {
		t.Logf("read-only coexistence not available in this environment: %v", e)
	}
}
