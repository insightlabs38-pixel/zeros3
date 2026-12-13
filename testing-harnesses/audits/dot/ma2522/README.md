# MA2522: do not fetch destination chunk rosters for namespace comparison

MA2516 covers ordinary directory preconditions only. For namespace
replication, destination comparison uses the already established complete
whole-object hash, size, content type and metadata rule. Request those
fields plus the conditional ETag when IfUnchanged is set; otherwise only
the ETag is needed. Full source descriptions and old peer fallback retain
their existing validation. The compact descriptor is a distinct type,
bound to the requested mode and key and backed by the same verified
served manifest. Test equal content, metadata-only edits, different payload,
and missing destinations on real signed requests.

Result: native destination describes went from 37,599 bytes to 1,555
bytes in ETag-only mode or 2,873 with equivalence fields. Both signed
eight-object runs restored exact data and metadata, and transferred the
same 48,000 payload bytes. IfUnchanged skipped exactly the two equivalent
keys, not the two metadata-only changes. Version history and older
full-format decoding matched. Four focused and two race groups passed.
This optional extension applies after MA2516, not to bare b51.
