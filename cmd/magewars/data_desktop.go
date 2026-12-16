//go:build !js

package main

import (
	"io"
	"os"
)

func openGameData() (io.ReadCloser, error) {
	return os.Open("./magewars.data")
}
