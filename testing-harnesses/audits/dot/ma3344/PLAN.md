# MA3344: Elide two remaining advisory prefetch costs on DF103

ReadAt's request-end offset stays constant as returned bytes
increase both the file position and the filled prefix. Compute
its frame bound once when any parallel candidates are possible.
Separately choose all eligible jobs before reading their bodies;
a single surviving job cannot be parallel and currently causes
a speculative allocation/read followed by the ordinary decode.

Use genuine native archived LZRC and a no-LZRC control,
with actual stored authority pieces and fresh read contexts.
Compare exact smaller range and whole-body bytes alongside
per-request end searches and speculative reads. No new cache
policy, error propagation or format change. Do not select
a default from call counts alone.
