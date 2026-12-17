package site

import (
	"strings"
	"testing"
)

func TestCheckZone(t *testing.T) {
	if err := checkZone("catvi.it", []string{"catvi.it", "www.catvi.it"}); err != nil {
		t.Fatal(err)
	}
	err := checkZone("example.com", []string{"catvi.it"})
	if err == nil || !strings.Contains(err.Error(), "not inside the hosted zone") {
		t.Fatalf("got %v", err)
	}
	if err := checkZone("catvishop.it", []string{"catvi.it"}); err == nil {
		t.Fatal("a suffix without a dot must not match")
	}
}

func TestSPARouterKeepsFiles(t *testing.T) {
	if !strings.Contains(spaRouter, "indexOf('.') === -1") {
		t.Fatal("router must rewrite only paths without an extension")
	}
}
