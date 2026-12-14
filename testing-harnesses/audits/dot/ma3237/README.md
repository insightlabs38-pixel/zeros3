# MA3237: Current-owner one-stamp wire and authority portfolio

Exact owner e2a62797, original f116e8fe; stamped engine
857c0f8bfeeb40e0ba89e9372f9247cb3d0085d5. Use **instead of**
stacking the independent MA3217, MA3228, and MA3233 stamps.

- MA3217 supplies the four snapshot/cache-reader improvements, the
  point-only authority closure, and bounded multipart selectors.
- MA3228 reuses the freshly proved root and directly checks small
  binary pin pieces. A pin-to-delta switch still walks the full closure.
- MA3233 emits multipart XML directly from captured rows using the same
  schema, ordering, escaping, and timestamp spelling.

39 selected normal and 39 race groups passed. They included the signed
wire oracle, 129- and 257-part real wide rosters across journal reopen,
both authority layouts' forced shape transition and errors, the
original snapshot/cache/producer checks and focused fuzz seeds.
Both Linux builds and exact forward/inverse reapplication passed.

Do not add isolated method and signed latency improvements together.
The detached roster, flat first-page experimental selector, J2 expiry
grouping, packed caches and Stats prototypes are not in this patch.
