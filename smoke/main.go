// SPDX-License-Identifier: Artistic-2.0
// Local transfer regression test, with no external download.
package main

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
)

func must(e error) {
	if e != nil {
		panic(e)
	}
}
func run(p string, args ...string) {
	c := exec.Command(p, args...)
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	must(c.Run())
}
func read(p string) []byte { b, e := os.ReadFile(p); must(e); return b }
func main() {
	client, e := filepath.Abs(os.Args[1])
	must(e)
	maker, e := filepath.Abs(os.Args[2])
	must(e)
	archive := read("dist/zsync-source.tar.gz")
	tmp, e := os.MkdirTemp("", "zsync smoke ")
	must(e)
	old, e := os.Getwd()
	must(e)
	defer os.RemoveAll(tmp)
	defer os.Chdir(old)
	must(os.Chdir(tmp))
	run(client, "-V")
	run(client, "-source")
	if !bytes.Equal(archive, read("zsync-source.tar.gz")) {
		panic("source mismatch")
	}
	data := make([]byte, 4*1024*1024+123)
	_, e = rand.Read(data)
	must(e)
	must(os.WriteFile("target.bin", data, 0600))
	s := httptest.NewServer(http.FileServer(http.Dir(".")))
	defer s.Close()
	run(maker, "-u", s.URL+"/target.bin", "-o", "file.zsync", "target.bin")
	must(os.WriteFile("seed.bin", data[1048576:2097152], 0600))
	must(os.WriteFile("out.bin.part", data[:1048576], 0600))
	must(os.WriteFile("out.bin", []byte("previous file"), 0600))
	run(client, "-q", "-i", "seed.bin", "-k", "saved.zsync", "-o", "out.bin", s.URL+"/file.zsync")
	if !bytes.Equal(data, read("out.bin")) || !bytes.Equal(read("saved.zsync"), read("file.zsync")) {
		panic("transfer mismatch")
	}
	fmt.Println("Partial download, seed, output replacement, exact length, content and metadata verified.")
}
