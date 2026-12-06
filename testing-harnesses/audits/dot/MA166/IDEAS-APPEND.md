- This finishes the local multipart fallback buffer chain. Don't assume the
  same buffers are safe in unrelated GET consumers that return payload aliases.
- Move to measuring real metadata footprint of inline vs paged part recipes,
  including sealed history, rather than another memory micro-optimization.
