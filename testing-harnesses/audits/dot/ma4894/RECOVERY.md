# Capacity recovery

Ordinary and race groups, the five focused retire-all cases, and the
amd64 build already passed. At 09:51:37 UTC ext4 reported zero
available capacity during the arm64 build. The attempt exited 1 before
a complete arm64 receipt; its partial log is empty. Do not infer an
engine failure or claim an arm64 pass from it.

After the active controller released native locks, the next queued
read-side experiment recovered dedicated Go cache capacity. The
launcher now checks room between architecture phases and reclaims
only rebuildable cache under the serial locks. Reuse the checked
earlier phases and retry only the missing build/inverse. No
production storage admission threshold changed.
