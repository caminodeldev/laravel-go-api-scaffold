package main

import (
	"flag"
	"fmt"
	"github.com/caminodeldev/laravel-go-api-scaffold/internal/apigen"
	"io"
	"os"
)

func main() {
	input := flag.String("input", "-", "inspector JSON path, or - for stdin")
	module := flag.String("app-module", "", "target application module, e.g. example.com/app")
	routes := flag.Bool("route-hint", false, "output protected route example instead of Go handlers")
	flag.Parse()
	var raw []byte
	var err error
	if *input == "-" {
		raw, err = io.ReadAll(io.LimitReader(os.Stdin, 2<<20))
	} else {
		raw, err = os.ReadFile(*input)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "read input:", err)
		os.Exit(1)
	}
	if len(raw) > (2 << 20) {
		fmt.Fprintln(os.Stderr, "input too large")
		os.Exit(1)
	}
	if *routes {
		var hint string
		hint, err = apigen.RouteHint(raw)
		if err == nil {
			fmt.Print(hint)
		}
	} else {
		var code []byte
		code, err = apigen.Generate(raw, apigen.Options{AppModule: *module})
		if err == nil {
			_, err = os.Stdout.Write(code)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "generate:", err)
		os.Exit(1)
	}
}
