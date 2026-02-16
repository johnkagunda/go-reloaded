package piscine

import "os"

func WriteFile(filename, content string) error {
	return os.WriteFile(filename, []byte(content), 0644)
}
