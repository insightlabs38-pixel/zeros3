package main

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMA331IdentityProjectionRequiresVerifiedManifest(t *testing.T) {
	st, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer st.Close()
	if e = st.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	key := "one"
	entry, e := st.PutObject("b", key, []byte("generated checked manifest"), "text/plain", nil)
	if e != nil {
		t.Fatal(e)
	}
	creds := Credentials{AccessKeyID: "AKIATESTACCESSKEY0001", SecretAccessKey: "TestSecretKeyForZeroS3UnitTests0123456789"}
	h := httptest.NewServer(NewServer(st, creds, "us-east-1"))
	defer h.Close()
	cfg := syncClientConfig{Endpoint: h.URL, Creds: creds, Region: "us-east-1", Bucket: "b", Key: key}
	if x, _, _, e := describeSyncDestination(cfg); e != nil || !x {
		t.Fatal(x, e)
	}
	tamperManifest(t, st, entry.manifestUUID, []byte("{generated invalid manifest content"))
	st.mcache.purge() // cold verified lookup must reject the damaged generated manifest
	_, normal := requestSyncDescriptor(cfg, false, false, "")
	_, project := requestSyncDescriptorProjected331(context.Background(), cfg, false, false, "", true)
	if normal == nil || project == nil || !strings.Contains(normal.Error(), "status 500") || normal.Error() != project.Error() {
		t.Fatalf("stock request err=%v; projected request err=%v", normal, project)
	}
}
