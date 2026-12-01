// WASI reference for the example setter package.
package main

import (
	"io"
	"os"
	"strconv"
	"strings"
)

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		panic(err)
	}
	os.Stdout.WriteString(strconv.Itoa(n*(n+1)/2) + "\n")
}
