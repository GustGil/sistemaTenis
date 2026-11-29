package crawler

import (
	"log"
	"sort"
)

func (cr *Crawler) saveProduct(link string) {
	cr.mu.Lock()
	defer cr.mu.Unlock()

	if _, exists := cr.knownURLs[link]; exists {
		return
	}
	if cr.products[link] {
		return
	}

	cr.products[link] = true
	log.Printf("[CRAWLER][PRODUCT] %s", link)
}

func (cr *Crawler) sortedProducts() []string {
	cr.mu.Lock()
	defer cr.mu.Unlock()

	out := make([]string, 0, len(cr.products))
	for link := range cr.products {
		out = append(out, link)
	}
	sort.Strings(out)
	return out
}
