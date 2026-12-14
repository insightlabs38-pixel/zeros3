# MA3090 · Retain only the manifest fields a root commit reads

A queued DF94 request carries an entire manifest value, but the
journal and visible root read only size, ETag, content type and
version ID. Extract those scalars at both existing construction
points and leave digests, callbacks, prepared segment data, and
the publication/durability boundary unchanged. This should shrink
every queued request, including DELETE and serial records.

Pair exact stock and narrow binaries on signed PUT/DELETE, physical
history, and missing-key bulk allocation, using literal old/new
layout sizes in the corresponding builds. Keep test identities,
payload checks, producer validation, both Linux builds and targeted
transaction/publication races. Measure heap separately from wall
time; do not change the persisted manifest or journal format.
