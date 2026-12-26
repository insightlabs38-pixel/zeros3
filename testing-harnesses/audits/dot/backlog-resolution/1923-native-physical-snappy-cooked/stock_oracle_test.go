package main

import "bytes"

func stockPQExplicit1923(c *repPQCompressor, rec repPQCompRec, body []byte) ([]byte, error) {
	cmds, err := repSNUnmarshal(rec.Cmds, int64(len(body)), repSNLimits{MaxDecoded: c.lim.MaxPage})
	if err != nil {
		return nil, repPQrecipeErr("snappy commands: %v", err)
	}
	var out bytes.Buffer
	if err = repSNReplay(&out, body, cmds); err != nil {
		return nil, repPQrecipeErr("snappy replay: %v", err)
	}
	return out.Bytes(), nil
}
