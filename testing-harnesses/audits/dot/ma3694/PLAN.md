# MA3694: bound STORED ZIP read-ahead by the actual clipped bytes

MA3672's large-entry experiment exposed a separate small
range cost: 4 KiB near a large STORED segment allocated
about 16.85 MB, unchanged by the big-entry route. The
request-private read-ahead window is capped at the end of
the last *entry*, not the requested end. For a final STORED
segment each archive byte is one plaintext byte; use that
exact bound, keeping the same locked reader and lower-level
verification. Do not apply this shortcut to DEFLATE or RAW.
Compare whole, small interior, raw-header boundary, and
large clipped reads on native verified ZIP representations.

Wrap the original canonical plaintext reader to count bytes
requested by read-ahead. This observes logical reader
traffic independently of allocation, not actual device or
remote I/O. Exact payload and error witnesses are unchanged.
