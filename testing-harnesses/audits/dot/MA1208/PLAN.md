# MA1208: qualify independent stack-framed persistent cache writes

Remove the screening toggle. At stock page size write the exact
slot (data, existing magic, CRC) from a fixed local frame in one
WriteAt; wider configured test geometry uses the old heap path.
No admission, accounting, fsync or reader policy changes. Gate
with signed cold/warm/disabled paths, complete slot identity including
short tails and alternate page size, DF22/23 lifecycle and read recovery,
producer identity, race and Linux amd64/arm64 build.
