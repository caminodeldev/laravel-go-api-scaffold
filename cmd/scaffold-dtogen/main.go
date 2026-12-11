package main

import (
	"flag"
	"fmt"
	"github.com/caminodeldev/laravel-go-api-scaffold/internal/dtogen"
	"os"
	"strings"
)

func main() {
	input := flag.String("model-file", "", "Go source file with model struct")
	name := flag.String("model", "", "Exported model name")
	fields := flag.String("fields", "", "Comma-separated explicit API field allowlist")
	pkg := flag.String("package", "resources", "Generated Go package")
	flag.Parse()
	if *input == "" || *name == "" || *fields == "" {
		fmt.Fprintln(os.Stderr, "required: -model-file -model -fields")
		os.Exit(2)
	}
	raw, err := os.ReadFile(*input)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	out, err := dtogen.Generate(raw, dtogen.Options{Model: *name, Package: *pkg, Fields: strings.Split(*fields, ",")})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if _, err = os.Stdout.Write(out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
