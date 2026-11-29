package collector

import (
	"sistemaTenis/internal/models"
	"sistemaTenis/internal/search"
	"testing"
)

func TestFilterAndRankURLs_BlocksNoisePrioritizesTiersAndExcludesTriedURLs(t *testing.T) {
	sneaker := models.Tenis{
		Name:     "Nike Pegasus 41",
		Brand:    "Nike",
		Category: "Running",
		Url:      "https://www.nike.com.br/tenis-nike-pegasus-41-028915.html",
		TriedURLs: []string{
			"https://www.solereview.com/nike-pegasus-41-review/",
		},
	}

	candidates := []search.SearchResult{
		// Ruído que deve ser descartado antes do download:
		{Title: "Catálogo PDF", URL: "https://www.nike.com/catalog/pegasus-41.pdf"},
		{Title: "Vídeo Review", URL: "https://www.youtube.com/watch?v=123456"},
		{Title: "Post Instagram", URL: "https://www.instagram.com/p/abc123/"},
		{Title: "Listagem de Categoria", URL: "https://loja.test/categoria/corrida"},
		{Title: "Busca Interna", URL: "https://loja.test/search?q=pegasus+41"},
		{Title: "Carrinho", URL: "https://loja.test/cart/add"},
		{Title: "Login", URL: "https://loja.test/login"},

		// URL já tentada em tentativa anterior (deve ser excluída via TriedURLs):
		{Title: "Solereview Pegasus 41", URL: "https://www.solereview.com/nike-pegasus-41-review/#specs"},

		// URLs válidas de diferentes Tiers:
		{Title: "Loja Genérica", URL: "https://www.varejoesportivo.com.br/produto/tenis-corrida", Snippet: "Tênis para corrida diária"},
		{Title: "Nike Oficial Pegasus 41", URL: "https://www.nike.com/t/pegasus-41-road-running-shoes", Snippet: "ReactX foam midsole and engineered mesh upper"},
		{Title: "RunRepeat Lab Review Nike Pegasus 41", URL: "https://runrepeat.com/nike-pegasus-41", Snippet: "Lab test stack height 37mm midsole ReactX"},
	}

	ranked := FilterAndRankURLs(candidates, sneaker, 6)
	if len(ranked) != 3 {
		t.Fatalf("expected exactly 3 valid non-tried URLs after filtering noise, got %d: %v", len(ranked), ranked)
	}

	// Ordem esperada: Tier 1 (RunRepeat) > Tier 2 (Nike Oficial) > Tier 3/Geral (Varejo)
	if ranked[0] != "https://runrepeat.com/nike-pegasus-41" {
		t.Fatalf("expected Tier 1 RunRepeat first, got %s", ranked[0])
	}
	if ranked[1] != "https://www.nike.com/t/pegasus-41-road-running-shoes" {
		t.Fatalf("expected Tier 2 Nike official second, got %s", ranked[1])
	}
	if ranked[2] != "https://www.varejoesportivo.com.br/produto/tenis-corrida" {
		t.Fatalf("expected generic retail PDP third, got %s", ranked[2])
	}
}
