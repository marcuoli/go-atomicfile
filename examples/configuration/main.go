package main

import (
	"fmt"
	"github.com/marcuoli/go-atomicfile/atomicfile"
	"os"
	"path/filepath"
)

func main() {
	directory, err := os.MkdirTemp("", "configuration-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(directory)
	publication, err := atomicfile.NewPublication(filepath.Join(directory, "settings.json"), false)
	if err != nil {
		panic(err)
	}
	temporary, err := publication.CreateTemp("settings-*.tmp")
	if err != nil {
		panic(err)
	}
	defer os.Remove(temporary.Name())
	if _, err := temporary.WriteString(`{"enabled":true}`); err != nil {
		panic(err)
	}
	if err := temporary.Close(); err != nil {
		panic(err)
	}
	installed, err := publication.Commit(temporary.Name())
	if err != nil {
		panic(err)
	}
	fmt.Println(installed)
}
