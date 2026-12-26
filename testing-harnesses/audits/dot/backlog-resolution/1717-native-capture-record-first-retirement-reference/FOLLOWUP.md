## Durability clarification

1717's orderly reopen reference used writeFileDurable, which fsyncs the staged file but does not itself fsync the destination directory. Thus it establishes idempotent logical order and normal reopen, not durable intent publication across a power cut. The production design already requires explicit parent directory fsync. Supplemental1735 calls syncDir immediately after intent publication and uses abrupt child exits without Store.Close at three boundaries; tmpfs process-cut testing is still not physical power-cut qualification.
