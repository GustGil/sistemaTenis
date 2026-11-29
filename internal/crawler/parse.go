package crawler

import (
	"net/url"
	"strings"
)

// NormalizeURL converte uma URL bruta em sua forma canônica:
// remove espaços, normaliza scheme/host em minúsculas, remove #fragment e barra final redundante.
func NormalizeURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}

	u, err := url.Parse(trimmed)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}

	u.Scheme = strings.ToLower(u.Scheme)
	u.Host = strings.ToLower(u.Host)
	u.Fragment = ""

	if len(u.Path) > 1 {
		u.Path = strings.TrimRight(u.Path, "/")
	}

	return u.String()
}

// DefaultIsProduct identifica URLs de produtos padrão (Nike).
func DefaultIsProduct(link string) bool {
	lower := strings.ToLower(link)
	return strings.Contains(lower, "/t/") && strings.Contains(lower, "shoe")
}

// DefaultIsNavLink identifica URLs de navegação padrão (Nike).
func DefaultIsNavLink(link string) bool {
	lower := strings.ToLower(link)
	return strings.Contains(lower, "/w/")
}

// IsProduct mantém compatibilidade com chamadas existentes.
func IsProduct(link string) bool {
	return DefaultIsProduct(link)
}

// IsNavLink mantém compatibilidade com chamadas existentes.
func IsNavLink(link string) bool {
	return DefaultIsNavLink(link)
}
