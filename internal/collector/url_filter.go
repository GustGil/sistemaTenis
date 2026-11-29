package collector

import (
	"net/url"
	"sistemaTenis/internal/crawler"
	"sistemaTenis/internal/models"
	"sistemaTenis/internal/search"
	"sort"
	"strings"
)

var (
	blockedExtensions = []string{
		".pdf", ".jpg", ".jpeg", ".png", ".webp", ".gif", ".svg",
		".mp4", ".mp3", ".zip", ".rar", ".xml", ".json", ".csv",
	}

	blockedDomains = []string{
		"youtube.com", "youtu.be",
		"instagram.com",
		"tiktok.com",
		"pinterest.com",
		"facebook.com", "fb.com",
		"twitter.com", "x.com",
		"linkedin.com",
		"reddit.com",
	}

	blockedPathSegments = []string{
		"/search", "/busca",
		"/categoria/", "/categorias/",
		"/category/", "/categories/",
		"/collection/", "/collections/", "/colecao/",
		"/cart", "/carrinho", "/checkout",
		"/login", "/signin", "/account", "/wishlist",
	}

	tier1ReviewDomains = []string{
		"runrepeat.com",
		"solereview.com",
		"doctorsofrunning.com",
		"believeintherun.com",
		"roadtrailrun.com",
		"weartesters.com",
		"runnersworld.com",
		"runningwarehouse.com",
		"fleetfeet.com",
		"teniscerto.com",
	}

	tier2BrandDomains = []string{
		"nike.com", "nike.com.br",
		"adidas.com", "adidas.com.br",
		"asics.com", "asics.com.br",
		"newbalance.com", "newbalance.com.br",
		"puma.com", "puma.com.br",
		"saucony.com", "sauconybrasil.com.br",
		"hoka.com", "hoka.com.br",
		"mizuno.com", "mizuno.com.br",
		"olympikus.com.br",
		"fila.com", "fila.com.br",
		"brooksrunning.com", "brooksrunning.com.br",
		"on.com",
		"underarmour.com", "underarmour.com.br",
	}

	tier3RetailDomains = []string{
		"centauro.com.br",
		"netshoes.com.br",
		"velocita.com.br",
		"decathlon.com.br",
		"authenticfeet.com.br",
	}

	technicalSpecKeywords = []string{
		"review", "specs", "ficha", "stack", "drop",
		"midsole", "entressola", "amortecimento", "cushion",
		"outsole", "solado", "upper", "cabedal", "mm",
	}
)

// RankedURL associa uma URL canônica ao seu score determinístico de autoridade e relevância.
type RankedURL struct {
	URL   string
	Title string
	Score int
}

// IsBlockedCollectorURL verifica se uma URL deve ser descartada antes do download HTTP
// por apontar para arquivo binário/PDF, rede social ou rota de listagem/busca/carrinho/login.
func IsBlockedCollectorURL(rawURL string) bool {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed.Host == "" {
		return true
	}
	if !strings.EqualFold(parsed.Scheme, "http") && !strings.EqualFold(parsed.Scheme, "https") {
		return true
	}

	host := strings.ToLower(parsed.Hostname())
	for _, blocked := range blockedDomains {
		if host == blocked || strings.HasSuffix(host, "."+blocked) {
			return true
		}
	}

	lowerPath := strings.ToLower(parsed.Path)
	for _, ext := range blockedExtensions {
		if strings.HasSuffix(lowerPath, ext) {
			return true
		}
	}

	pathWithTrailing := lowerPath
	if !strings.HasSuffix(pathWithTrailing, "/") {
		pathWithTrailing += "/"
	}
	for _, seg := range blockedPathSegments {
		if strings.Contains(lowerPath, seg) || strings.Contains(pathWithTrailing, seg) {
			return true
		}
	}

	q := parsed.Query()
	for _, param := range []string{"q", "s", "search", "termo", "query"} {
		if strings.TrimSpace(q.Get(param)) != "" {
			return true
		}
	}

	return false
}

// ScoreCollectorURL calcula a pontuação de autoridade de domínio e aderência técnica ao modelo do tênis.
func ScoreCollectorURL(res search.SearchResult, canonicalURL string, sneaker models.Tenis) int {
	parsed, err := url.Parse(canonicalURL)
	if err != nil {
		return 0
	}
	host := strings.ToLower(parsed.Hostname())
	score := 10 // pontuação base para páginas válidas

	switch {
	case matchesAnyDomain(host, tier1ReviewDomains):
		score += 100
	case matchesAnyDomain(host, tier2BrandDomains):
		score += 70
	case matchesAnyDomain(host, tier3RetailDomains):
		score += 40
	}

	if sneakerCanon := crawler.NormalizeURL(sneaker.Url); sneakerCanon != "" && sneakerCanon == canonicalURL {
		score += 35
	}

	combinedText := strings.ToLower(res.Title + " " + res.Snippet + " " + parsed.Path)
	tokens := extractModelTokens(sneaker.Name)
	if len(tokens) > 0 {
		matched := 0
		for _, tok := range tokens {
			if strings.Contains(combinedText, tok) {
				matched++
			}
		}
		if matched*2 >= len(tokens) {
			score += 20
		}
	}

	for _, kw := range technicalSpecKeywords {
		if strings.Contains(combinedText, kw) {
			score += 10
			break
		}
	}

	return score
}

// FilterAndRankURLs deduplica, remove ruído, exclui sneaker.TriedURLs e ordena as URLs por autoridade técnica,
// retornando até maxSources URLs canônicas.
func FilterAndRankURLs(results []search.SearchResult, sneaker models.Tenis, maxSources int) []string {
	if maxSources <= 0 {
		maxSources = 6
	}

	triedSet := make(map[string]struct{}, len(sneaker.TriedURLs)*2)
	for _, u := range sneaker.TriedURLs {
		trimmed := strings.TrimSpace(u)
		if trimmed == "" {
			continue
		}
		triedSet[trimmed] = struct{}{}
		if norm := crawler.NormalizeURL(trimmed); norm != "" {
			triedSet[norm] = struct{}{}
		}
	}

	seen := make(map[string]struct{}, len(results))
	ranked := make([]RankedURL, 0, len(results))

	for _, res := range results {
		canonical := crawler.NormalizeURL(res.URL)
		if canonical == "" {
			continue
		}
		if _, alreadySeen := seen[canonical]; alreadySeen {
			continue
		}
		if _, alreadyTried := triedSet[canonical]; alreadyTried {
			continue
		}
		if _, alreadyTriedRaw := triedSet[strings.TrimSpace(res.URL)]; alreadyTriedRaw {
			continue
		}
		if IsBlockedCollectorURL(canonical) {
			continue
		}

		seen[canonical] = struct{}{}
		ranked = append(ranked, RankedURL{
			URL:   canonical,
			Title: strings.TrimSpace(res.Title),
			Score: ScoreCollectorURL(res, canonical, sneaker),
		})
	}

	sort.SliceStable(ranked, func(i, j int) bool {
		return ranked[i].Score > ranked[j].Score
	})

	if len(ranked) > maxSources {
		ranked = ranked[:maxSources]
	}

	urls := make([]string, 0, len(ranked))
	for _, item := range ranked {
		urls = append(urls, item.URL)
	}
	return urls
}

func matchesAnyDomain(host string, domains []string) bool {
	for _, d := range domains {
		if host == d || strings.HasSuffix(host, "."+d) {
			return true
		}
	}
	return false
}

func extractModelTokens(name string) []string {
	raw := strings.Fields(strings.ToLower(name))
	tokens := make([]string, 0, len(raw))
	for _, tok := range raw {
		cleaned := strings.Trim(tok, ".,;:!?()[]{}\"'/-")
		if len(cleaned) >= 2 && cleaned != "tenis" && cleaned != "tênis" && cleaned != "shoe" && cleaned != "shoes" {
			tokens = append(tokens, cleaned)
		}
	}
	return tokens
}
