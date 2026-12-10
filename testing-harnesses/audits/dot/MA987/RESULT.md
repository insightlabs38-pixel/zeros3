# MA987: the narrow file-backed SQLite path exists in two real nested constructors

Pinned integrated DF65/DF66. Both a verified explicit TAR file and standard manifest-backed gzip→TAR construction pass a true file/section-file to their nested SQLite reader. Enabling a file-only small-page 64 KiB window cut inner page-source calls from 5,214 to 82 in both. All four outer native representations retained exact root IDs and full reconstructed archive bytes.

This is an actual reachability and call-count proof, not a throughput result. The ordinary top-level SQLite manifest route still stays on its old reader. Full independent constructor timing is in MA988; no new persistent layout or broad default in this test.
