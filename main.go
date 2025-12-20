package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func main() {
	flag.Parse()
	paths := os.Getenv("INCLUDE")
	found := false
	errored := false
	for _, name := range flag.Args() {
		for _, path := range filepath.SplitList(paths) {
			target := filepath.Join(path, name)
			_, err := os.Stat(target)
			if err != nil {
				if !os.IsNotExist(err) {
					log.Printf("error on %s: %s", target, err)
					errored = true
				}
				continue
			}
			fmt.Printf("found: %s\n", target)
			found = true
		}
	}
	status := 0
	if errored {
		status = 2
	} else if !found {
		status = 1
	}
	os.Exit(status)
}
