package collector

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

const (
	defaultMaxHTMLBytes = 2 * 1024 * 1024 // 2 MB
	defaultMaxTextBytes = 12000
)

// FetchedPage encapsula o texto limpo priorizado, título e imagem demonstrativa opcional (og:image)
// extraídos em memória antes do descarte imediato do HTML bruto.
type FetchedPage struct {
	URL       string
	Title     string
	CleanText string
	ImageURL  string
}

// PageFetcher baixa páginas web com limite de tamanho/timeout e extrai texto limpo via goquery,
// descartando o HTML bruto imediatamente após a extração.
type PageFetcher struct {
	client       *http.Client
	maxHTMLBytes int64
	maxTextBytes int
}

// NewPageFetcher cria um PageFetcher configurado.
func NewPageFetcher(client *http.Client, maxTextBytes int) *PageFetcher {
	if client == nil {
		client = &http.Client{Timeout: 12 * time.Second}
	}
	if maxTextBytes <= 0 {
		maxTextBytes = defaultMaxTextBytes
	}
	return &PageFetcher{
		client:       client,
		maxHTMLBytes: defaultMaxHTMLBytes,
		maxTextBytes: maxTextBytes,
	}
}

// FetchPage baixa uma URL validando Content-Type HTML, captura título e og:image/twitter:image (https://),
// extrai texto limpo priorizando tabelas/seções técnicas e descarta a árvore DOM imediatamente.
func (f *PageFetcher) FetchPage(ctx context.Context, rawURL string) (*FetchedPage, error) {
	if f == nil || f.client == nil {
		return nil, fmt.Errorf("PageFetcher não inicializado")
	}
	cleanURL := strings.TrimSpace(rawURL)
	if cleanURL == "" {
		return nil, fmt.Errorf("URL vazia")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, cleanURL, nil)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar requisição para %s: %w", cleanURL, err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; TrainkiCollector/1.0)")

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("erro ao baixar %s: %w", cleanURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("status HTTP %d ao baixar %s", resp.StatusCode, cleanURL)
	}

	if ct := strings.ToLower(strings.TrimSpace(resp.Header.Get("Content-Type"))); ct != "" {
		if !strings.Contains(ct, "text/html") && !strings.Contains(ct, "application/xhtml+xml") {
			return nil, fmt.Errorf("Content-Type não suportado (%s) ao baixar %s", ct, cleanURL)
		}
	}

	limited := io.LimitReader(resp.Body, f.maxHTMLBytes)
	doc, err := goquery.NewDocumentFromReader(limited)
	if err != nil {
		return nil, fmt.Errorf("erro ao parsear HTML de %s: %w", cleanURL, err)
	}

	title := normalizeWhitespace(doc.Find("title").First().Text())
	imageURL := extractMetaImageHTTPS(doc)

	cleanText, err := ExtractCleanTextFromDoc(doc, f.maxTextBytes)
	if err != nil {
		return nil, err
	}

	return &FetchedPage{
		URL:       cleanURL,
		Title:     title,
		CleanText: cleanText,
		ImageURL:  imageURL,
	}, nil
}

// FetchCleanText baixa uma URL, remove tags não textuais e retorna apenas texto limpo limitado.
func (f *PageFetcher) FetchCleanText(ctx context.Context, rawURL string) (string, error) {
	page, err := f.FetchPage(ctx, rawURL)
	if err != nil {
		return "", err
	}
	return page.CleanText, nil
}

// ExtractCleanTextFromDoc remove scripts/estilos/navegação/ruído periférico, prioriza blocos de
// especificações técnicas quando o documento excede maxTextBytes e normaliza espaços.
func ExtractCleanTextFromDoc(doc *goquery.Document, maxTextBytes int) (string, error) {
	if doc == nil {
		return "", fmt.Errorf("documento HTML nulo")
	}

	doc.Find("script, style, noscript, svg, nav, footer, header, aside, form, iframe, [role='navigation'], [aria-hidden='true'], .cookie, .cookies, .newsletter, .related-products").Remove()

	var specParts []string
	doc.Find("table, dl, [class*='spec'], [class*='ficha'], [id*='spec'], [id*='ficha']").Each(func(_ int, s *goquery.Selection) {
		if chunk := normalizeWhitespace(s.Text()); chunk != "" {
			specParts = append(specParts, chunk)
		}
	})
	specText := strings.Join(specParts, " ")

	bodyText := ""
	if mainSel := doc.Find("main, article, [role='main']"); mainSel.Length() > 0 {
		bodyText = normalizeWhitespace(mainSel.Text())
	}
	if bodyText == "" {
		bodyText = normalizeWhitespace(doc.Text())
	}
	if bodyText == "" && specText != "" {
		bodyText = specText
	}
	if bodyText == "" {
		return "", fmt.Errorf("conteúdo textual vazio após limpeza")
	}

	text := bodyText
	if maxTextBytes > 0 && len(bodyText) > maxTextBytes && specText != "" && !strings.HasPrefix(bodyText, specText) {
		text = specText + " " + bodyText
	}

	if maxTextBytes > 0 && len(text) > maxTextBytes {
		text = text[:maxTextBytes]
	}
	return text, nil
}

func extractMetaImageHTTPS(doc *goquery.Document) string {
	if doc == nil {
		return ""
	}
	selectors := []string{
		`meta[property="og:image"]`,
		`meta[name="og:image"]`,
		`meta[name="twitter:image"]`,
		`meta[property="twitter:image"]`,
	}
	for _, sel := range selectors {
		raw, exists := doc.Find(sel).First().Attr("content")
		if !exists {
			continue
		}
		if valid := normalizeHTTPSURL(raw); valid != "" {
			return valid
		}
	}
	return ""
}

func normalizeHTTPSURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if strings.HasPrefix(trimmed, "//") {
		trimmed = "https:" + trimmed
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || !strings.EqualFold(parsed.Scheme, "https") || parsed.Host == "" {
		return ""
	}
	return parsed.String()
}

func normalizeWhitespace(s string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(s)), " ")
}
