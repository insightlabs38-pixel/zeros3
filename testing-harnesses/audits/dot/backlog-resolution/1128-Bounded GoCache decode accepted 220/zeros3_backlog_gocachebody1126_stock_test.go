package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"
)

func runGocacheProtocolStock1126(cfg gocacheConfig, in io.Reader, out io.Writer) (stats GocacheStats, err error) {
	if cfg.Gen != 0 {
		cfg.ReadOnly = true
	}
	c, err := newGocacheClient(cfg)
	if err != nil {
		return stats, err
	}
	var wmu sync.Mutex
	enc := json.NewEncoder(out)
	reply := func(r gocacheResponse) {
		wmu.Lock()
		defer wmu.Unlock()
		enc.Encode(r)
	}
	reply(gocacheResponse{KnownCommands: []string{"get", "put", "close"}})
	var busy sync.WaitGroup
	defer func() {
		busy.Wait()
		c.cancel()
	}()
	room := newByteBudget(256 << 20)
	br := bufio.NewReaderSize(in, 256<<10)
	for {
		line, rerr := br.ReadBytes('\n')
		if line = bytes.TrimSpace(line); len(line) == 0 {
			if rerr == nil {
				continue
			}
			busy.Wait()
			stats, _ = c.close(false)
			if rerr == io.EOF {
				rerr = nil // the go command was interrupted
			}
			return stats, rerr
		}
		var req gocacheRequest
		if err := json.Unmarshal(line, &req); err != nil {
			busy.Wait()
			stats, _ = c.close(false)
			return stats, fmt.Errorf("malformed request: %w", err)
		}
		ids := len(req.ActionID) == 32 && (req.Command == "get" || len(req.OutputID) == 32)
		switch req.Command {
		case "get":
			if !ids {
				reply(gocacheResponse{ID: req.ID, Err: "malformed get"})
				continue
			}
			busy.Go(func() {
				a, path, ok := c.get([32]byte(req.ActionID))
				if !ok {
					reply(gocacheResponse{ID: req.ID, Miss: true})
					return
				}
				at := time.Unix(0, a.time)
				reply(gocacheResponse{ID: req.ID, OutputID: a.out[:], Size: a.size, Time: &at, DiskPath: path})
			})
		case "put":
			var release func()
			var body []byte
			if req.BodySize < 0 || req.BodySize > buildMaxBody {
				err = fmt.Errorf("a result of %d bytes is too large", req.BodySize)
			} else if release, err = room.acquire(c.ctx, req.BodySize); err == nil && req.BodySize > 0 {
				body, err = readGocacheBodyStock1126(br, req.BodySize)
			}
			if err != nil { // the stream cannot be followed any further
				busy.Wait()
				stats, _ = c.close(false)
				return stats, err
			}
			busy.Go(func() {
				defer release()
				data := make([]byte, base64.StdEncoding.DecodedLen(len(body)))
				n, err := base64.StdEncoding.Decode(data, body)
				if err == nil && (int64(n) != req.BodySize || !ids) {
					err = errors.New("malformed put")
				}
				path := ""
				if err == nil {
					path, err = c.put([32]byte(req.ActionID), [32]byte(req.OutputID), data[:n])
				}
				if err != nil {
					reply(gocacheResponse{ID: req.ID, Err: err.Error()})
					return
				}
				reply(gocacheResponse{ID: req.ID, DiskPath: path})
			})
		case "close":
			busy.Wait()
			if stats, err = c.close(true); err != nil {
				stats.Status = "offline" // the build is good, and the next one with this directory brings its results
				c.warn("results were not published: %v", err)
			}
			reply(gocacheResponse{ID: req.ID})
			return stats, nil
		default:
			reply(gocacheResponse{ID: req.ID, Err: "unknown command"})
		}
	}
}

func readGocacheBodyStock1126(br *bufio.Reader, size int64) ([]byte, error) {
	for {
		b, err := br.ReadByte()
		if err != nil {
			return nil, err
		}
		if b == '"' {
			break
		} else if b != '\n' && b != '\r' && b != ' ' {
			return nil, errors.New("malformed request: no body after a put")
		}
	}
	body := make([]byte, base64.StdEncoding.EncodedLen(int(size))+1)
	if _, err := io.ReadFull(br, body); err != nil {
		return nil, err
	}
	if body[len(body)-1] != '"' {
		return nil, errors.New("malformed request: a body of another size")
	}
	return body[:len(body)-1], nil
}
