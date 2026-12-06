- Compare the encoded suffix against the previous key before overwriting the
  shared scratch, preserving exact byte order including non-maximal prefixes.
- Only after an isolated win, test whether inherited separator offsets avoid
  rescanning long bucket prefixes. Check sparse buckets and short-key controls.
- Do not pool names or retain per-generation bucket maps merely to remove the
  one allocation per page run; the whole-startup effect is currently small.
