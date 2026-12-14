# MA3098 · Older-reader fence for compact grouped journal trials

MA3094 showed that current J2 replay reads its existing compact root
payloads when the compact2 fence is set. Check historical J2 readers
with exact previously authenticated executables. Use an ordinary
J2 compatibility fixture without newer optional manifest/segment
layout changes. Require the same older readers to verify ordinary
J2 before the feature, then reject the compact fenced store without
modifying its format or journal. A current shared reader must still
reconstruct the exact head and history. Do not enable the codec
automatically or change a store feature policy in this stage.
