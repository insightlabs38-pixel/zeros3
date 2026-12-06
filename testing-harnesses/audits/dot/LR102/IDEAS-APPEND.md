- Explore a bounded private stored/decoded buffer for the serial multipart
  reader: it copies the current chunk into its outbound slice before
  loading another chunk, so no returned alias needs to survive a fetch.
- Separate serving vs maintenance validation policy from handle reuse;
  never alter normal CAS full digest verification or fallback order.
- If useful, measure again with mixed raw/DEFLATE/blocked read codecs and
  both aligned/unaligned seams before calling this a general improvement.
