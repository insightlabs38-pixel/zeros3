package main
import "bytes"
func (s *Store) UploadPart(bucket, key, uploadID string, partNumber int, body []byte) (string, error) {
	defer s.beginOp()()
	if err := s.requireUpload(bucket, key, uploadID); err != nil {
		return "", err
	}
	ing, err := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body))})
	if err != nil {
		return "", err
	}
	return s.commitPart(bucket, key, uploadID, partNumber, ing)
}

