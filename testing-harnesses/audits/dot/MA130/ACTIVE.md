# MA130 active: shrink page-fill and remote retry workspace
Pinned to MA129 selected SHA-256 657bec275910942b54ea49148aac449b32fd328610b626f10263adcb4ad03ebe on closed DF44 f59a37a6a703ecfe893fb522540d822336de658b. LR80 changed no selected source. The target is the existing remote transport and cache hot path, not a new scheduling or authentication policy.

Separate controls: replace the duplicate pointer-run list with a view of the already reserved contiguous page list; give typical short fills an inline destination-vector backing; reuse one byte buffer for comparing already-published pages after ordinary transport interruption; read the single post-body byte directly to avoid whole-copy plumbing. Maintain the existing response geometry, streamed first-page publication, same bytes on retries, partial-page sizes, ownership settlement and bounds.

Run native cached/uncached, short, wide, cold, warm, and interrupted controls. Separate synthetic transport measurements (with exact data and counters) from emulator acceptance tests. Check races with early page publication, scope policy not to change signing or application proof, and preserve alternatives that fail adoption.
