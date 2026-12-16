# LR1048: independent CMake corpus reverses the zero-eligibility control
Reuse the word-classification scope control from LR1044 on a
different public release tree. CMake 4.3.6 has 29,126 regular paths,
5,593 at least 64 UTF-8 bytes, and about 395 KB of their name bytes
in ordinary 8-byte groups. Most of these keys are concentrated in
Tests/RunCMake rather than evenly spread through the tree; 260 keys
reach 96 bytes. The curl/nginx observation is not general.
Name distribution is not runtime. MA4344 checks signed responses
on genuine paths and payload bytes without presuming a new default.

Fixture: [Kitware 4.3.6 release](https://www.kitware.com/cmake-4-3-6-available-for-download/).
Verify the Unix source tarball against inputs.sha256 before use.
The 384 selected entries per MA4344 prefix have 252, 150 and 1
names reaching 64 bytes respectively, before pagination.
