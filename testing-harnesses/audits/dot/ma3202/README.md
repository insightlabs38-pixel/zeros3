# MA3202 · Disposable pack, staged observation and exact restart

Offline fixture export of the 49 small optimizer cache frames.
The whole replacement must fit while old files remain. The
no-spare-budget arm kept the old files untouched. At the first
injected cut (temporary synced, not renamed), originals were
still exact. At the second cut (group renamed, originals not
removed), both old files and the complete checked group were
present. These are explicit logical stops, not power-loss claims.

Completed export cut measured file allocation from 1,028,096
to 835,584 bytes with an 8,192-byte replacement. A fresh Store
handle reopened the group and got exact warm graphs in all
three scopes. Dropping this disposable group made the ordinary
optimizer regenerate the same graphs and preserved every live
object's bytes. Focus and race each passed.

This is sequential offline test code. It is not a production
writer, cross-process publication scheme, cache-format default
or new journal. Per-entry expiry and pressure with live concurrent
optimizers still require a separate design.
