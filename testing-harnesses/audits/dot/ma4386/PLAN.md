# MA4386: clean digest-owner accounting on frozen DF117/118

Adopt the exact owner ordinal and explicit empty-missing set
control from the earlier signed experiment, no change to transfer,
commit or wire. Preserve repeated occurrences, the identity of the
first successful owner and the existing handling of rejects. Test
independent accounting reference and genuine signed cold/all-
present runs and exact payloads. One producer stamp and byte-exact
patch/reverse with both Linux builds. This is independent from the
count-only Native commit budget patch on the older baseline.
