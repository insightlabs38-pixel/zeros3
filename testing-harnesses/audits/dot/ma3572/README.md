# MA3572: portable slot ownership saves packed allocations
Each in-flight slot, not its worker, owns reusable verified
packed record buffers. Native confirms real signed completion
ETag, byte-exact GET and exact canonical chunk manifests in
ordinary/race, plus the production direct-pack control.
No changes to fallback, proof, digest or stored framing.
The separate 9 GiB FB02 case was not run in the short lane.

5 timing pairs per 11 MiB fixture; raw-pipe with 164 actual
raw refs falls 12.21 to 3.92 MB allocated and beats both
stocks for elapsed 5/5. Raw-serial similarly 12.21 to 3.92 MB
with mixed timing. Compressed-pipe with 70 compressed refs
falls 15.55–16.04 to 7.58 MB but is slower than both stocks
in 4/5 and beats neither pair jointly. Do not promote the
all-codec candidate. The lab's lane labeled loose only
selected the default placement, not a proven loose store;
no loose claim. MA3578 requires explicit physical layout and
adds the raw-only path, real loose and small controls.
