from pathlib import Path
s=Path("ma889/src/ma889_native_test.go").read_text().replace("ma889","ma893").replace("MA889","MA893")
s=s.replace("TestMA893NativeSSTPredictorScratch","TestMA893NativeSSTPredictedEarlyAbort")
s=s.replace("ma893NoCopyCalls","ma893GoEarly").replace("ma893ScratchCalls","ma893CPPEarly")
assert "ma893GoEarly" in s and "ma893CPPEarly" in s
Path("ma893/src/ma893_native_test.go").write_text(s)
