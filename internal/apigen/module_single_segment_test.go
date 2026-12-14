package apigen

import "testing"

func TestValidModuleSingleSegmentAndUnsafeInputs(t *testing.T) {
	allowed := []string{"app", "example.com/app", "github.com/caminodeldev/demo"}
	for _, m := range allowed {
		if !validModule(m) {
			t.Errorf("valid module rejected: %q", m)
		}
	}
	rejected := []string{"", ".", "..", "../app", "app/../other", "app//other", "app\\\\other", "app other", "app\\nother", "app\\\"other", "app`other", "/app", "app/"}
	for _, m := range rejected {
		if validModule(m) {
			t.Errorf("unsafe module accepted: %q", m)
		}
	}
}
