package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func fetchRepairManifestStock2738(ctx context.Context, cfg syncClientConfig, uuid string, sha [32]byte) ([]byte, error) {
	hexDigest := hex.EncodeToString(sha[:])
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(cfg.Endpoint, "/")+zeros3SyncChunksPrefix+hexDigest+"?manifest="+url.QueryEscape(uuid), nil)
	if err != nil {
		return nil, fmt.Errorf("repair: building peer manifest request: %w", err)
	}
	emptyHash := sha256.Sum256(nil)
	if err := signSigV4Request(req, cfg.Creds, cfg.Region, hex.EncodeToString(emptyHash[:]), time.Now()); err != nil {
		return nil, fmt.Errorf("repair: signing peer manifest request: %w", err)
	}
	resp, err := cfg.client().Do(req)
	if err != nil {
		return nil, fmt.Errorf("repair: peer manifest fetch failed: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxManifestBin+1))
	if err != nil {
		return nil, fmt.Errorf("repair: reading peer manifest response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("repair: peer manifest fetch failed: status %d: %s", resp.StatusCode, body[:min(len(body), 512)])
	}
	if len(body) > maxManifestBin {
		return nil, fmt.Errorf("repair: peer response for manifest %s exceeds the maximum manifest size -- rejected before publication", uuid)
	}
	if sha256.Sum256(body) != sha {
		return nil, fmt.Errorf("repair: peer returned content that does not match the recorded manifest digest %s -- rejected before publication", hexDigest)
	}
	return body, nil
}
