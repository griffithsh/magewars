//go:build js && wasm

package main

import (
	"fmt"
	"io"
	"net/http"
)

func openGameData() (io.ReadCloser, error) {
	resp, err := http.Get("magewars.data")
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("fetch magewars.data: %s", resp.Status)
	}
	return resp.Body, nil
}
