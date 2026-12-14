# MA3075 · Qualified LIST pinned first seek outside the write lock

Stand-alone `sealed-df94-list-first-seek-outside-lock.patch` targets
DF94-close `2cb714ae5c9124f409be5d433bbe2ff805f057f5`. Candidate
Git blob `285dc444713df9d432c387fe7fecea13dc3deabb`. Do not stack
it with MA3067 or MA3070. No cache policy or output format change.

LIST pins the generation reference and immutable overlays under
Store.mu, then opens the existing iterator outside it. Other callers
still build their views under the same lock as before. One test read
the exact old view after a real generation swap; another blocked a
real first namespace page and demonstrated Store.mu was accessible
during that wait. Seventeen normal and race groups each passed,
including signed pagination/DF68 and producer identity; both Linux
builds and exact patch reapplication passed.

MA3069/MA3072 separately measured the critical section and signed
PUT/LIST mixes. MA3077 is a cold same-page fanout holdout: this
qualified patch is not yet the broad performance default.
