// WASI brute-force oracle for the example setter package.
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
	sum := 0
	for i := 1; i <= n; i++ {
		sum += i
	}
	os.Stdout.WriteString(strconv.Itoa(sum) + "\n")
}
