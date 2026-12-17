# LR1120: shrinking registry publication without weakening collection

The current binary reads one at-most-16 MiB sealed registry over signed requests. Release
tombstones are capped at 4,096 and active roots dominate size at scale.
One ordinary owner mutation can transfer the old image, the conditional
replacement and its read-back in full. The ASCII fixture model puts
a large active-root roster near the bound, not a typical 44-file
artifact near the bound: artifact data files and retained backups are
different populations. MA4594 protects the predecessor by enforcing
the read-back bound before intent and replacement.

[Iceberg's metadata spec](https://iceberg.apache.org/spec/) uses a
small atomic metadata-pointer transition over immutable metadata.
[Delta's V2 checkpoint](https://github.com/delta-io/delta/blob/master/PROTOCOL.md#v2-spec)
allows checkpoint sidecars. Both suggest an immutable authenticated
page design, not skipping ZeroS3's owner fencing or GC root proof.
A modeled 128-entry page update can leave other pages unchanged,
but a complete collection still has to see all live roots and now
has extra page pointers. Require page digest/length/min-max binding,
fail closed on any missing/replaced page, and preserve the previous
pointer until a conditional update plus read-back is confirmed. No
wire proposal or backend test yet; first use real retained-root counts
to decide if this outweighs all-live traversal and migration costs.
