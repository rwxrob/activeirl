// Package settings makes the daemon and the command line tool share one
// settings file. Import it for its side effect: it points the bonzai vars
// store at <state dir>/activeirl/vars.properties, which is also where
// "activeirl var" already reads and writes.
package settings

import (
	"log"
	"path/filepath"

	"github.com/rwxrob/bonzai/futil"
	"github.com/rwxrob/bonzai/vars"
)

// Path returns the shared settings file.
func Path() (string, error) {
	dir, err := futil.UserStateDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "activeirl", vars.DefaultFileName), nil
}

func init() {
	path, err := Path()
	if err != nil {
		log.Print(err)
		return
	}
	m, err := vars.NewMapFromInit(path)
	if err != nil {
		log.Print(err)
		return
	}
	vars.Data = m
}
