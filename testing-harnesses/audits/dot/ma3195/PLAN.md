# MA3195 · Clean warm plan-cache DEFLATE reader reuse

MA3191 measured 35–37% fewer allocated bytes on warm real curl and
libarchive graphs, with identical cache-hit counts and option graphs.
Seal the reader-only change if the current exact owner preserves
stable cache bytes, full-decoded bound, corruption and recovery
behavior, and concurrent use. Don't change rank/admission, producer
write bytes or on-disk format. Confirm focus/race, exact forward and
inverse, both Linux builds. The candidate should never hold the
compressed input slice after returning the reader to the pool.
