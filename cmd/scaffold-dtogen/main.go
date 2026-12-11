package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/caminodeldev/laravel-go-api-scaffold/internal/dtogen"
)

func main() {
	input := flag.String("model-file", "", "Go source file with model struct")
	name := flag.String("model", "", "Exported model name")
	fields := flag.String("fields", "", "Comma-separated explicit API field allowlist")
	pkg := flag.String("package", "resources", "Generated Go package")
	rules := flag.String("rules", "", "Optional validation rules JSON; opts in to strict tri-state inputs")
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
	opt := dtogen.Options{Model: *name, Package: *pkg, Fields: strings.Split(*fields, ",")}
	var output []byte
	if *rules == "" {
		output, err = dtogen.Generate(raw, opt)
	} else {
		var config []byte
		config, err = os.ReadFile(*rules)
		if err == nil {
			output, err = dtogen.GenerateValidated(raw, opt, config)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if _, err = os.Stdout.Write(output); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
