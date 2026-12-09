package scaffold

import "testing"

func TestCommandMetadata(t *testing.T) {
	c := &InspectCommand{}
	if c.Name() != "scaffold:inspect" {
		t.Fatalf("unexpected command: %s", c.Name())
	}
	if c.Description() == "" {
		t.Fatal("missing description")
	}
}
