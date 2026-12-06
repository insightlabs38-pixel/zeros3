- Quantify threshold near 16–128 parts, pagination near high sparse ranges,
  and probe budget with partial hits before fallback.
- Keep private map authority; direct probes need the exact existing cursor
  when maxParts+1 is encountered.
- Separately audit locked ListMultipartUploads prefix/cursor prefilter, and
  its delimiter grouping before proposing a wider secondary index.
