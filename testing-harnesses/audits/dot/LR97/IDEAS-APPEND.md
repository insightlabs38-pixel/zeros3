# Follow-ups

- Use proof-resource measurements to diagnose scale, not blanket
  whole-store admission. Most concurrent SharedOpen allocation lies
  outside this proof on the tested small real root.
- A live window count is not the whole heap. If a future production
  memory gate is warranted, measure unrelated stores, sustained
  queueing and end-to-end p95 before interpreting slab bounds.
- Avoid shared verified results across opens based on file metadata
  or a stored checksum. An independent proof remains mandatory.
- MA160 will examine the independent journal-prefix startup cost.
