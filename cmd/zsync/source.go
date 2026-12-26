// SPDX-License-Identifier: Artistic-2.0
package main

import (
	_ "embed"
	"fmt"
	"os"
)

//go:embed source.tar.gz
var sourceArchive []byte

func exportSource() {
	f, err := os.OpenFile("zsync-source.tar.gz", os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0644)
	if err == nil {
		_, err = f.Write(sourceArchive)
		if e := f.Close(); err == nil {
			err = e
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
