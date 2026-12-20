package registry

import (
	"strings"
	"testing"
)

func TestSelection(t *testing.T) {
	ids := []ID{"TESTO018", "TESTO019"}
	only, err := Select(true, []string{"TESTO019"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !only.Any(ids) || only["TESTO018"] || !only["TESTO019"] {
		t.Fatal("selecting a checker enabled its sibling ID")
	}
	none, err := Select(false, nil, []string{"TESTO018", "TESTO019"})
	if err != nil {
		t.Fatal(err)
	}
	if none.Any(ids) || !only.Any(ids) {
		t.Fatal("selections are not independent")
	}
}

func TestConflictOrder(t *testing.T) {
	_, err := Select(false, []string{"TESTO019", "TESTO018"}, []string{"TESTO018", "TESTO019"})
	if err == nil || !strings.Contains(err.Error(), "TESTO019") {
		t.Fatalf("expected the first conflict in enable order, got %v", err)
	}
}
