# MA4836: reuse canonical authenticated rows for signed paged show
Keep both bounded controls from one pristine DF123/124 source. Only the wide
paged branch may use the row region of its freshly rendered and portable-SHA-
verified frame. The raw legacy frame can be semantically valid but reordered
or escaped differently; it never qualifies. Failed recognition takes the
bounded writer unchanged. Ordinary show, summary, bundle and frame APIs keep
their contract. No memo of rows and no change to validation or storage.

Require actual signed pages and legacy, HTTP/TLS, mixed Unicode/escaped keys,
identical bodies under normal and race, no header change on either small or
legacy paths, and a partial-close control. Measure saved allocation and elapsed
against duplicated rotated bounded controls. Existing bounded-hash alternative
avoids keeping a full frame; do not stack or infer combined improvements.
