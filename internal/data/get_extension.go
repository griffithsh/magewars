package data

import (
	"fmt"
	"strings"
)

func getExt(filename string) string {
	separated := strings.Split(filename, ".")
	encoding := separated[len(separated)-1]
	if len(separated) > 2 {
		return fmt.Sprintf(".%s.%s", separated[len(separated)-2], encoding)
	}
	return "." + encoding
}
