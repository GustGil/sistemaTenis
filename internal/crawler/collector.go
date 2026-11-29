package crawler

import (
	"log"
	"net/http/cookiejar"
	"strings"

	"github.com/gocolly/colly"
)

func (cr *Crawler) newCollector() *colly.Collector {
	jar, _ := cookiejar.New(nil)

	c := colly.NewCollector(
		colly.AllowedDomains(cr.cfg.AllowedDomains...),
		colly.Async(true),
		colly.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/137.0.0.0 Safari/537.36"),
	)

	c.SetCookieJar(jar)
	if cr.cfg.HTTPTransport != nil {
		c.WithTransport(cr.cfg.HTTPTransport)
	}

	delay := cr.cfg.RandomDelay
	if delay > 0 {
		_ = c.Limit(&colly.LimitRule{
			DomainGlob:  "*",
			Parallelism: 2,
			RandomDelay: delay,
		})
	}

	c.OnRequest(func(r *colly.Request) {
		if cr.ctxErr() != nil {
			r.Abort()
			return
		}
		r.Headers.Set("Accept", "text/html,application/xhtml+xml")
		r.Headers.Set("Accept-Language", "pt-BR,pt;q=0.9,en-US;q=0.8")
		r.Headers.Set("Connection", "keep-alive")
		log.Printf("[CRAWLER][VISIT] %s", r.URL.String())
	})

	c.OnHTML("a[href]", func(e *colly.HTMLElement) {
		if cr.ctxErr() != nil {
			return
		}
		href := strings.TrimSpace(e.Attr("href"))
		if href == "" {
			return
		}

		abs := e.Request.AbsoluteURL(href)
		cr.processLink(c, abs)
	})

	c.OnError(func(r *colly.Response, err error) {
		urlStr := ""
		if r != nil && r.Request != nil && r.Request.URL != nil {
			urlStr = r.Request.URL.String()
		}
		log.Printf("[CRAWLER][ERROR] url=%s status=%d err=%v", urlStr, r.StatusCode, err)
	})

	return c
}
