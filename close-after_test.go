package pathx

import (
	"errors"
	"io/fs"
	"os"
	"testing"
)

// closeAfter closes every file, and gives the error as it was unless closing
// fails too.
func TestCloseAfter(t *testing.T) {
	broken := errors.New("broken")
	open := func() *os.File {
		file, err := os.Open(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		return file
	}
	for _, err := range []error{nil, broken} {
		first, second := open(), open()
		if got := closeAfter(err, first, second); got != err {
			t.Errorf("closeAfter(%v) = %v; want it as it was", err, got)
		}
		// They are closed now, so closing them fails.
		got := closeAfter(err, first, open())
		if !errors.Is(got, fs.ErrClosed) || err != nil && !errors.Is(got, err) {
			t.Errorf("closeAfter(%v) of a closed file = %v; want both errors", err, got)
		}
		if err := second.Close(); !errors.Is(err, fs.ErrClosed) {
			t.Errorf("the second file was left open: %v", err)
		}
	}
}
