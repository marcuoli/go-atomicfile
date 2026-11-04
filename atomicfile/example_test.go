package atomicfile_test

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/marcuoli/go-atomicfile/atomicfile"
)

func ExampleNewPublication() {
	directory, err := os.MkdirTemp("", "configuration-example-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(directory)
	path := filepath.Join(directory, "settings.json")
	publication, err := atomicfile.NewPublication(path, false)
	if err != nil {
		panic(err)
	}
	temporary, err := publication.CreateTemp("settings-*.tmp")
	if err != nil {
		panic(err)
	}
	defer os.Remove(temporary.Name())
	if _, err = temporary.WriteString(`{"enabled":true}`); err != nil {
		temporary.Close()
		panic(err)
	}
	if err = temporary.Close(); err != nil {
		panic(err)
	}
	installed, err := publication.Commit(temporary.Name())
	if err != nil {
		panic(err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	fmt.Println(installed, string(content))
	// Output: true {"enabled":true}
}
