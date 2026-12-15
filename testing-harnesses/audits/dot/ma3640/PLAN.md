# Direct only the large pretty history JSON rows
MA3614 bounds heap, but still constructs Go row values,
reflectively encodes them and reindents each JSON row.
Try a byte-exact direct pretty emitter reusing the existing
validated snapshot JSON string escaper, AppendInt and
time.AppendFormat. No new JSON parser, wire shape, or public
setting. Compare old one-array model, two bounded-encoder
stocks and direct row writer, including escaped/legacy
strings and empty/current fixtures. Keep text output
unchanged and measure formatting, not namespace decoding.
