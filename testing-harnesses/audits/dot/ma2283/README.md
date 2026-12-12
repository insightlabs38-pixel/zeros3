# MA2283: Defer construction of unused independent DEFLATE writers
Integrated DF82/DF83; the compressor template and its workers instantiate
independent Go flate state even if native prepared-context coding does all
the work. Start that writer only on first actual independent DEFLATE use;
no change to codec choice, context selection, block proof or stream bytes.

Native stager (not only a writer-constructor benchmark), real nginx TAR
windows for large input and the upstream DF83 small JSON workload. Six
rotated triplets, two identical stock labels, newly empty worker pools
per arm. Every one of the 54 complete staged pack artifacts was exact.

| Shape | Writers per stage, stock → lazy | Allocated bytes vs stock A / B | CPU vs A / B |
|--|--:|--:|--:|
| Small DF83 context, 768 preset records | 3 → 0 | 0.699× / 0.706× | 0.982× / 0.962× |
| Large only, 192 DEFLATE records | 3 → 2 | 0.828× / 0.803× | 1.001× / 1.005× |
| Mixed, both outputs | 3 → 2 | 0.934× / 0.930× | 0.976× / 0.957× |

Every allocation pair improved, but CPU is mostly mixed. The large two
workers still need their writer; the template did not. This does not
measure steady-state retained pool memory. Test warm workers and serial
fallbacks before choosing a clean runtime patch.
