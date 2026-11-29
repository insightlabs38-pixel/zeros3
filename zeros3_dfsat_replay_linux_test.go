package main

import "context"

func (s *verifiedReplayScheduler) serve(store *Store, ctx context.Context, bucket, key string, man *servedManifest) (objectReader, error) {
	id, work := planVerifiedDeflateReplay(store, bucket, key, man)
	if work == nil {
		return nil, nil
	}
	return s.open(ctx, id, work)
}
