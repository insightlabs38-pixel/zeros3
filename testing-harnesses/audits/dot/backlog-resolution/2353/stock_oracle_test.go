package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"fmt")
func (c *streamStateClient) stockWhole2353(ctx context.Context, r stateRun) (*stateRunIndex, []byte, error) {
	b, _, ok, err := c.get(ctx, c.runKey(r), 0, -1)
	if err != nil {
		return nil, nil, err
	}
	if s := sha256.Sum256(b); !ok || hex.EncodeToString(s[:]) != r.Sum || int64(len(b)) != r.Size || !bytes.HasPrefix(b, []byte(stateRunMagic)) {
		return nil, nil, fmt.Errorf("%w: %.12s", errStateRun, r.Sum)
	}
	ix, err := parseStateRunIndex(r, b[r.IndexAt:])
	if err == nil && r.IDs > 0 {
		err = ix.parseSet(b[r.SetAt:r.IndexAt])
	}
	if err != nil {
		return nil, nil, err
	}
	c.cache[r.Sum] = ix
	return ix, b, nil
}
func (c *streamStateClient) stockPutRun2353(ctx context.Context, b []byte, r stateRun) error {
	if _, err := c.put(ctx, c.runKey(r), b, nil); err != nil {
		return err
	}
	c.stats.RunsWritten++
	ix, err := parseStateRunIndex(r, b[r.IndexAt:])
	if err == nil && r.IDs > 0 {
		err = ix.parseSet(b[r.SetAt:r.IndexAt])
	}
	if err != nil {
		return err
	}
	c.cache[r.Sum] = ix
	return nil
}
