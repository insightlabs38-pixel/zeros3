package main

import (
	"errors"
	"fmt"
	"strings"
)

func (c remoteSidecar) stockValidate2407() error {
	switch {
	case c.Version != remoteSidecarVersion:
		return fmt.Errorf("unsupported sidecar version %d", c.Version)
	case !isPackFileName(c.ID + packFileSuffix):
		return fmt.Errorf("invalid pack id %q", c.ID)
	case !remoteObjectKeyOK(c.Key):
		return fmt.Errorf("invalid object key %q", c.Key)
	case c.Offset < 0 || c.Size < packHeaderSize+packFooterSize || c.Offset > c.ObjectSize-c.Size:
		return errors.New("pack extent lies outside its object")
	case c.IndexOffset < packHeaderSize || c.IndexOffset > c.Size-packFooterSize:
		return errors.New("index offset out of range")
	case c.ReadIndexBytes < 0 || c.ReadIndexBytes > c.IndexOffset-packHeaderSize:
		return errors.New("read index does not fit the stub")
	case c.ReadIndexBytes > 0 && (len(c.ReadIndexSHA256) != 64 || strings.Trim(c.ReadIndexSHA256, "0123456789abcdef") != ""):
		return errors.New("read index digest is malformed")
	}
	return nil
}
