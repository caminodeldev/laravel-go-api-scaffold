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
	schemaPrefix := flag.Bool("schema-prefix", false, "prefix generated model and relation names with schema")
	catalog := flag.String("catalog", "", "optional JSON array of inspector table metadata for inverse/pivot relations")
	softDelete := flag.Bool("soft-delete", false, "generate explicit soft-delete helpers (requires nullable deleted_at timestamp)")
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
	out, err := modelgen.GenerateWithOptions(data, modelgen.Options{SchemaPrefix: *schemaPrefix})
	if *catalog != "" || *softDelete {
		var catalogData []byte
		if *catalog != "" {
			catalogData, err = os.ReadFile(*catalog)
			if err != nil {
				fmt.Fprintln(os.Stderr, "read catalog:", err)
				os.Exit(1)
			}
		}
		out, err = modelgen.GenerateEnhanced(data, catalogData, modelgen.AdvancedOptions{SchemaPrefix: *schemaPrefix, SoftDelete: *softDelete})
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "generate:", err)
		os.Exit(1)
	}
	if _, err = os.Stdout.Write(out); err != nil {
		fmt.Fprintln(os.Stderr, "write:", err)
		os.Exit(1)
	}
}
