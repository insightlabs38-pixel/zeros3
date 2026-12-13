from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
before='''resp, _, err := cfg.signAndDo(context.Background(), http.MethodHead, syncObjectPath(cfg.Bucket, cfg.Key), nil, nil)
	if err != nil {
		return false, "", fmt.Errorf("HEAD destination failed: %w", err)
	}
	switch resp.StatusCode'''
after='''// HEAD's Content-Length describes the hypothetical GET response, not
	// an actual response body. Inspect only status and headers; body-size
	// limits for payload-bearing endpoints must not constrain object size.
	resp, err := cfg.signAndDoStream(context.Background(), http.MethodHead, syncObjectPath(cfg.Bucket, cfg.Key), nil, nil)
	if err != nil {
		return false, "", fmt.Errorf("HEAD destination failed: %w", err)
	}
	defer resp.Body.Close()
	switch resp.StatusCode'''
assert s.count(before)==1
Path(sys.argv[2]).write_text(s.replace(before,after))
