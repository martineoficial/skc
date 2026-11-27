package cli

import "os"

func MkdirAllAndWrite(dir, name, content string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return os.WriteFile(dir+"/"+name, []byte(content), 0o600)
}
