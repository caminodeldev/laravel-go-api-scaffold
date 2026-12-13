package main

import (
	"flag"
	"fmt"
	"github.com/caminodeldev/laravel-go-api-scaffold/internal/apigen"
	"io"
	"os"
	"strings"
)

func main() {
	input := flag.String("input", "-", "inspector JSON path, or - for stdin")
	module := flag.String("app-module", "", "target application module, e.g. example.com/app")
	routes := flag.Bool("route-hint", false, "output protected route example instead of Go handlers")
	mutations := flag.Bool("mutation-service", false, "output opt-in mutation service without routes")
	ormStore := flag.Bool("orm-store", false, "output opt-in ORM persistence adapter without routes")
	validatedBridge := flag.Bool("validated-bridge", false, "generate DTO-validated bridge to authorized mutation service")
	httpMutations := flag.Bool("http-mutations", false, "generate transport-neutral authenticated HTTP mutation controller")
	laravelHTTPAdapter := flag.Bool("laravel-http-adapter", false, "generate Laravel Go v0.2.0 opt-in HTTP adapter; no routes")
	resourceHandlers := flag.Bool("resource-handlers", false, "output GET handlers with explicit Resource projection")
	filterFields := flag.String("filter-fields", "", "comma-separated explicit filter allowlist; requires -resource-handlers")
	sortFields := flag.String("sort-fields", "", "comma-separated explicit sort allowlist; requires -resource-handlers")
	resourceFields := flag.String("resource-fields", "", "comma-separated explicit output allowlist")
	writable := flag.String("write-fields", "", "comma-separated explicit allowlist for mutation service")
	flag.Parse()
	if (*filterFields != "" || *sortFields != "") && !*resourceHandlers {
		fmt.Fprintln(os.Stderr, "-filter-fields and -sort-fields require -resource-handlers")
		os.Exit(2)
	}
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
	if (*laravelHTTPAdapter && (*httpMutations || *routes || *mutations || *ormStore || *validatedBridge || *resourceHandlers)) || (*httpMutations && (*routes || *mutations || *ormStore || *validatedBridge || *resourceHandlers)) || (*routes && *mutations) || (*routes && *ormStore) || (*mutations && *ormStore) || (*resourceHandlers && (*routes || *mutations || *ormStore || *validatedBridge)) || (*validatedBridge && (*routes || *mutations || *ormStore)) {
		fmt.Fprintln(os.Stderr, "-route-hint and -mutation-service are mutually exclusive")
		os.Exit(2)
	}
	if *routes {
		var hint string
		hint, err = apigen.RouteHint(raw)
		if err == nil {
			fmt.Print(hint)
		}
	} else if *resourceHandlers {
		var code []byte
		code, err = func() ([]byte, error) {
			var filters, sorts []string
			if *filterFields != "" {
				filters = strings.Split(*filterFields, ",")
			}
			if *sortFields != "" {
				sorts = strings.Split(*sortFields, ",")
			}
			return apigen.GenerateResourceHandlersWithSort(raw, apigen.Options{AppModule: *module}, strings.Split(*resourceFields, ","), filters, sorts)
		}()
		if err == nil {
			_, err = os.Stdout.Write(code)
		}
	} else if *laravelHTTPAdapter {
		var code []byte
		code, err = apigen.GenerateLaravelHTTPMutationAdapter(raw, *module, strings.Split(*writable, ","))
		if err == nil {
			_, err = os.Stdout.Write(code)
		}
	} else if *httpMutations {
		var code []byte
		code, err = apigen.GenerateHTTPMutationController(raw, *module, strings.Split(*writable, ","))
		if err == nil {
			_, err = os.Stdout.Write(code)
		}
	} else if *validatedBridge {
		var code []byte
		code, err = apigen.GenerateValidatedMutationBridge(raw, *module, strings.Split(*writable, ","))
		if err == nil {
			_, err = os.Stdout.Write(code)
		}
	} else if *ormStore {
		var code []byte
		code, err = apigen.GenerateORMStore(raw, strings.Split(*writable, ","), *module)
		if err == nil {
			_, err = os.Stdout.Write(code)
		}
	} else if *mutations {
		var code []byte
		code, err = apigen.GenerateMutationService(raw, strings.Split(*writable, ","))
		if err == nil {
			_, err = os.Stdout.Write(code)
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
