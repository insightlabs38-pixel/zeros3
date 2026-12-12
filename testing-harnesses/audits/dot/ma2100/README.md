# MA2100: cold-worker semaphore versus single-piece offsets

Use one genuine CDC singleton cut from nginx release source and one full
release archive with 24 ordinary chunks. Four modes in one native binary:
0 stock, 1 omit the singleton offset slice, 2 allocate the prefetch
semaphore only before the first independent worker, 3 both. The test
verified all 4,096 timed signed responses byte for byte and warm shared-cache reuse.

Mode 2 saves about one allocation and 109–113 bytes per signed request
in both layouts. Mode 1 saves one allocation and only 17 bytes per
singleton request, while adding a reader helper branch. On wider objects
it changes no allocation. Timing is mixed across modes and layouts.
Do not advance singleton offset elision separately. Qualify the small
semaphore move independently (MA2105), including a genuinely cold read
and existing DF70/DF79 prefetch flight and accounting checks.
