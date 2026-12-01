package resdef

import (
	"fmt"
	"os"
)

type definitionFile struct {
	path string
	info os.FileInfo
}

// Reject an existing definition as a payload even when it is reached
// through a different directory entry or a symlink in the approved root.
func rejectDefinitionPayload(root *os.Root, name string, definitions []definitionFile) error {
	info, err := root.Stat(name)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, definition := range definitions {
		if os.SameFile(info, definition.info) {
			return fmt.Errorf("aliases resource definition %q", definition.path)
		}
	}
	return nil
}
