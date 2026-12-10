package scaffold

import (
	"flag"
	"testing"
)

func TestGEN02D2EModelCommandSchemaPrefixFlag(t *testing.T) {
	cmd := &ModelCommand{}
	flags := flag.NewFlagSet("scaffold:model", flag.ContinueOnError)
	cmd.Flags(flags)
	for _, name := range []string{"dry-run", "output", "schema-prefix"} {
		if flags.Lookup(name) == nil {
			t.Fatalf("missing flag %s", name)
		}
	}
	if cmd.schemaPrefix {
		t.Fatal("schema-prefix must be off by default")
	}
	if err := flags.Parse([]string{"--schema-prefix", "--dry-run", "--output=models"}); err != nil {
		t.Fatal(err)
	}
	if !cmd.schemaPrefix || !cmd.dryRun || cmd.output != "models" {
		t.Fatalf("flags not applied: %+v", cmd)
	}
}
