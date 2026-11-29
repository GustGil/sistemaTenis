package crawler

import (
	"log"
	"net/url"
	"strings"

	"github.com/gocolly/colly"
)

func (cr *Crawler) canVisit() bool {
	if cr.cfg.MaxPages <= 0 {
		return true
	}
	if cr.navCount >= cr.cfg.MaxPages {
		return false
	}
	cr.navCount++
	return true
}

func (cr *Crawler) visitOnce(c *colly.Collector, link string) {
	if cr.ctxErr() != nil {
		return
	}

	cr.mu.Lock()
	if cr.visitedNav[link] || !cr.canVisit() {
		cr.mu.Unlock()
		return
	}
	cr.visitedNav[link] = true
	cr.mu.Unlock()

	if err := c.Visit(link); err != nil {
		if !strings.Contains(err.Error(), "already visited") {
			log.Printf("[CRAWLER][WARN] falha ao visitar %s: %v", link, err)
		}
	}
}

func (cr *Crawler) processLink(c *colly.Collector, rawLink string) {
	link := NormalizeURL(rawLink)
	if link == "" || !cr.isAllowedDomain(link) {
		return
	}

	if cr.cfg.IsNavLink(link) {
		cr.visitOnce(c, link)
		return
	}

	if cr.cfg.IsProductLink(link) {
		cr.saveProduct(link)
	}
}

func (cr *Crawler) isAllowedDomain(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return false
	}
	host := strings.ToLower(u.Host)
	hostname := strings.ToLower(u.Hostname())
	for _, allowed := range cr.cfg.AllowedDomains {
		a := strings.ToLower(allowed)
		if host == a || hostname == a {
			return true
		}
	}
	return false
}
