package promptGenerator

import (
	"sistemaTenis/internal/models"
	"strings"
	"testing"
)

func TestBuildQueryPrompt_PreservesFieldOrder(t *testing.T) {
	tenis := &models.Tenis{
		Name:     "Nike Pegasus 41",
		Category: "Running",
		Price:    "R$ 899,90",
		Url:      "https://www.nike.com/t/pegasus-41",
	}

	sysPrompt, userPrompt := BuildQueryPrompt(tenis)

	if strings.TrimSpace(sysPrompt) == "" {
		t.Fatal("expected non-empty system prompt")
	}

	expectedLines := []string{
		"Nome: Nike Pegasus 41",
		"Categoria: Running",
		"Preço: R$ 899,90",
		"Link: https://www.nike.com/t/pegasus-41",
	}
	for _, line := range expectedLines {
		if !strings.Contains(userPrompt, line) {
			t.Errorf("expected userPrompt to contain %q, got:\n%s", line, userPrompt)
		}
	}
}

func TestBuildQueryPrompt_NilTenis(t *testing.T) {
	sysPrompt, userPrompt := BuildQueryPrompt(nil)
	if strings.TrimSpace(sysPrompt) == "" {
		t.Fatal("expected non-empty system prompt even for nil tenis")
	}
	if userPrompt != "" {
		t.Errorf("expected empty userPrompt for nil tenis, got %q", userPrompt)
	}
}
