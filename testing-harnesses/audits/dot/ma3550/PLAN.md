# Actual automatic expiry with bounded detached age ranking
Keep the 128 cap, strict bucket/prefix/UTC scope and existing
abort/barrier path. In the experimental arm, only when the
entire active registry has at most 4,096 uploads, copy eligible
immutable pointers under Store.mu and sort that detached copy
outside it before taking 128. At higher counts preserve the
incumbent bounded map scan. No cache, counter or group-expiry
patch stacked. Compare time held separately from physical space.

Use exact release-byte loose-CAS multipart parts with known
initiation times and let real online maintenance choose and
expire records. Compare against the actual incumbent selector
rather than seeded random scheduling. Verify protected part bytes
after restart, exact cap, guard and actual extent release against
last-reference accounting. Do not infer a requirement to prefer
oldest or a default from one duplicate-burst workload.
