# MA162 next: ListObjectsV2 per-object metadata materialization

Audit signed LIST on sealed and loose stores separately. The miss path only
returns CreatedAt but materializes a whole manifest including hex strings for
all binary chunks. Compare: (1) exact binary validation without chunk
materialization, preserving parse-before-hash behavior and JSON fallback;
(2) page-local reuse/preallocation for already owned result strings and XML
arrays; (3) no cache population or widened integrity assumptions. Measure
small and many-chunk objects, sparse pages and multi-character delimiters.
Verify timestamps/response bodies, count, cursor, and defensive error behavior.
A bounded request-local handle may reduce packed opens; keep this separate from projection and leave the redundant digest check alone.
Do not write the engine at repository root or change stored formats.
