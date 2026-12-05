#!/bin/bash
set -euo pipefail
mkdir -p raw/{cursor,cursor-exact}
for ((i=0;i<200;i++));do
 if grep -qx PASS raw/screen/combined.3.combined.log 2>/dev/null;then break;fi
 if grep -qE 'Traceback|FAIL|Error' raw/screen.log;then exit 3;fi
 sleep 2
done
grep -qx PASS raw/screen/combined.3.combined.log
mkdir -p variants/cursor
cp variants/stock/go.mod variants/cursor/
python3 code/piece-cursor.py variants/stock/zeros3.go variants/cursor/zeros3.go
gofmt -w variants/cursor/zeros3.go
for v in stock cursor;do
 cp code/piece_cursor_test.go "variants/$v/"
 (cd "variants/$v";go test -c -o "cursor.test")
 "variants/$v/cursor.test" -test.run '^TestMA44PieceCursor$' -test.v -test.timeout=5m >"raw/cursor-exact/$v.log" 2>&1
done
diff -u <(grep -oE 'MA44PIECE .*' raw/cursor-exact/stock.log) <(grep -oE 'MA44PIECE .*' raw/cursor-exact/cursor.log)
for i in 1 2 3;do
 order=(stock cursor);if ((i==2));then order=(cursor stock);fi
 for v in "${order[@]}";do
  "variants/$v/cursor.test" -test.run '^$' -test.bench '^BenchmarkMA44PieceCursor$' -test.benchmem -test.benchtime=100x -test.cpu=3 >"raw/cursor/cursor.$i.$v.log" 2>&1
 done
done
