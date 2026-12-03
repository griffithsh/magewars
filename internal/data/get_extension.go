package data

import (
	"fmt"
	"path"
	"strings"
)

func getExt(filename string) string {
	base := path.Base(filename)
	if base == "." || base == ".." {
		return ""
	}
	separated := strings.Split(base, ".")
	if len(separated) < 2 {
		return ""
	}
	encoding := separated[len(separated)-1]
	if len(separated) > 2 {
		return fmt.Sprintf(".%s.%s", separated[len(separated)-2], encoding)
	}
	return "." + encoding
}
