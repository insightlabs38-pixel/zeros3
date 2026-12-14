# MA3110 · Pin the persisted history generation for a point read

If MA3108's checked point projection passes, test releasing the
namespace mutex after the store captures a previously committed
base view. Pin its file/generation reference until the lookup
finishes. Leave mutable overlays on their current path and never
associate an old-generation parse error with a healthy successor.

Use a real blocked lookup before the page read, do an unrelated
write plus ordinary generation consolidation while it waits, then
prove exact archived bytes through the retained old handle and
the visible successor. Bound the wait, check damage routing with
internal sentinel errors, and race the same lifecycle.
