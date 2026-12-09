// scaffold-modelgen renders a model from a scaffold-inspect JSON file or stdin.
package main

import (
	"flag"
	"fmt"
	"github.com/caminodeldev/laravel-go-api-scaffold/internal/modelgen"
	"io"
	"os"
)

func main() {
	input := flag.String("input", "-", "inspector JSON path, or - for stdin")
	flag.Parse()
	var data []byte
	var err error
	if *input == "-" {
		data, err = io.ReadAll(os.Stdin)
	} else {
		data, err = os.ReadFile(*input)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "read:", err)
		os.Exit(1)
	}
	out, err := modelgen.Generate(data)
	if err != nil {
		fmt.Fprintln(os.Stderr, "generate:", err)
		os.Exit(1)
	}
	if _, err = os.Stdout.Write(out); err != nil {
		fmt.Fprintln(os.Stderr, "write:", err)
		os.Exit(1)
	}
}
