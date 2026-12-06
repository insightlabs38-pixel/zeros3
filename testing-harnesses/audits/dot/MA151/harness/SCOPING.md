# MA151 candidate: bounded private scratch for whole-pack verification during recall

Remote recall copies one overlay pack, fsyncs and closes the file, and then
fully verifies the staged pack before replacing the stub. Keep that durable
verification and retirement order. Do not infer correctness from the input
pack digest or network checksum. Audit three separate paid costs:

1. A new up-to-1 MiB buffered verify reader for every recalled pack. Try a
   caller-owned reusable verify workspace across serial recalls, reset the
   reader each time and never share per-pack dictionaries or returned bytes.
2. When there is no callback borrowing logical output, measure the already
   tested MA147 bounded DEFLATE proof against the staged-pack verifier.
   Preserve existing fallback, precise diagnostics, per-block digest and
   whole-record digest, and the whole-file body checksum. Do not change
   LZRC or any accepted callback path without separate evidence.
3. Overlay copy separately pays a generic transfer buffer through WriteTo.
   Quantify reusable actual CopyBuffer scratch only if it preserves read
   sizing, local file durability and no growing remote-cache ownership.

Compare loopback raw/restartable DEFLATE/LZRC and controlled failures;
compare byte-identical durable pack contents and intact stub after refusal.
Measure actual native recall for both many small and fewer larger packs,
alongside isolated constructor/proof allocation. Do not overlap studies of
DF47 layout reuse or DF48 reachability.
