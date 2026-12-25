package repofs

import (
	"errors"
	"os"
)

// CreateFile exclusively creates a file in a checked directory. Under the
// same stable layout assumption as CheckDir, a failed write or close leaves
// only our own file to remove.
func CreateFile(filename, body string) error {
	file, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = file.WriteString(body)
	if err := errors.Join(err, file.Close()); err != nil {
		return errors.Join(err, os.Remove(filename))
	}
	return nil
}
