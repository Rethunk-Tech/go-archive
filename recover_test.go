package archive

import (
	"bytes"
	"errors"
	"io"
	"os"
	"testing"
)

// failAfter serves the first n bytes of r, then fails as a broken disk would.
type failAfter struct {
	r   io.ReaderAt
	n   int64
	err error
}

func (f failAfter) ReadAt(p []byte, off int64) (int, error) {
	if off+int64(len(p)) > f.n {
		return 0, f.err
	}
	return f.r.ReadAt(p, off)
}

func TestSevenZipRefusalIsMalformedUnlessTheSourceFailed(t *testing.T) {
	b, err := os.ReadFile("testdata/absolute.7z")
	if err != nil {
		t.Fatal(err)
	}
	// The start header's checksum no longer matches.
	broken := bytes.Clone(b)
	broken[8] ^= 0xFF
	if _, err := openSevenZip(bytes.NewReader(broken), int64(len(broken))); !errors.Is(err, ErrMalformed) {
		t.Fatalf("err = %v, want ErrMalformed", err)
	}
	disk := errors.New("disk gone")
	_, err = openSevenZip(failAfter{r: bytes.NewReader(b), n: 32, err: disk}, int64(len(b)))
	if errors.Is(err, ErrMalformed) || !errors.Is(err, disk) {
		t.Fatalf("err = %v, want the source's own error", err)
	}
}
