package main

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func (r *remoteStore) ma297StockListEach(ctx context.Context, sub string, visit func(remoteListing)) error {
	root := r.keyRoot()
	token := ""
	for {
		q := url.Values{"list-type": {"2"}, "prefix": {root + sub}}
		if token != "" {
			q.Set("continuation-token", token)
		}
		var page listBucketResult
		u := strings.TrimRight(r.cfg.Endpoint, "/") + "/" + r.cfg.Bucket + "?" + q.Encode()
		err := r.do(ctx, "list", http.MethodGet, u, nil, nil, func(resp *http.Response) error {
			if resp.StatusCode != http.StatusOK {
				if _, err := readPeerBody(resp, 16<<20); err != nil {
					return remoteRetryable{err}
				}
				return fmt.Errorf("status %d", resp.StatusCode)
			}
			return decodeRemoteList295(resp, 16<<20, &page)
		})
		r.stats.Lists.Add(1)
		if err != nil {
			return err
		}
		for _, c := range page.Contents {
			key, ok := strings.CutPrefix(c.Key, root)
			t, err := time.Parse(time.RFC3339, c.LastModified)
			if !ok || err != nil {
				continue // not this store's, or of unknown age: never collected
			}
			visit(remoteListing{Key: key, Size: c.Size, LastModified: t})
		}
		if !page.IsTruncated || page.NextContinuationToken == "" {
			return nil
		}
		token = page.NextContinuationToken
	}
}
