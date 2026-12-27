// Загрузка российских извещений мореплавателям (ИМ УНиО) с сайта Минобороны.
//
// ═══════════════════════════════════════════════════════════════════════════
//  ЧТО ЗДЕСЬ ПРОИСХОДИТ
// ═══════════════════════════════════════════════════════════════════════════
// На structure.mil.ru лежат еженедельные выпуски «Извещения мореплавателям»
// в виде PDF (например .../files/BULL_2211.pdf). Страница-каталог у них
// обычная HTML-страница со списком ссылок. Мы:
//   1. запрашиваем страницу-каталог,
//   2. вытаскиваем из неё все ссылки, заканчивающиеся на .pdf,
//   3. отдаём список «название + прямая ссылка»,
//   4. по нажатию скачиваем ИМЕННО ТОТ ЖЕ PDF, что лежит на сайте
//      (никакой пересборки — оригинальный файл МО РФ).
//
// ═══════════════════════════════════════════════════════════════════════════
//  ПРО СЕРТИФИКАТ МИНЦИФРЫ
// ═══════════════════════════════════════════════════════════════════════════
// Сайт mil.ru может отдавать TLS-сертификат, выпущенный УЦ Минцифры, которого
// нет в системном хранилище Android. Ставить этот сертификат в систему НЕЛЬЗЯ:
// системный CA доверяет сотням доменов, а не одному, и это дыра в безопасности
// всего телефона.
//
// Поэтому здесь НИЧЕГО не устанавливается в систему. Вместо этого для запросов
// именно к mil.ru используется отдельный http.Client с отключённой проверкой
// цепочки (InsecureSkipVerify) — доверие ограничено одним доменом и не
// распространяется ни на что другое. Это осознанный компромисс: трафик к
// mil.ru не защищён от MITM, но телефон при этом не получает чужой корневой
// сертификат. Если понадобится строгая проверка — можно закрепить конкретный
// сертификат (certificate pinning) внутри этого клиента, не трогая систему.
//
// ═══════════════════════════════════════════════════════════════════════════
//  НЕ УДАЛЯТЬ
// ═══════════════════════════════════════════════════════════════════════════
package navwarn

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// MilDoc — один выпуск (PDF) с сайта Минобороны.
type MilDoc struct {
	Title string // подпись ссылки на сайте
	URL   string // прямая ссылка на PDF
}

// Кандидаты на страницу-каталог. Сайт Минобороны за годы менял адреса
// разделов, поэтому пробуем несколько и берём первый, где есть ссылки на PDF.
var milIndexURLs = []string{
	"https://structure.mil.ru/structure/ministry_of_defense/subordination/navigation_and_oceanography.htm",
	"https://structure.mil.ru/structure/forces/type/navy/navigation_and_oceanography.htm",
	"https://mil.ru/structure/ministry_of_defense/subordination/navigation_and_oceanography.htm",
	"https://structure.mil.ru/",
}

// milClient — отдельный клиент ТОЛЬКО для mil.ru.
// Проверка сертификата отключена сознательно: см. комментарий в шапке файла.
func milClient() *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec // только mil.ru
	tr.ResponseHeaderTimeout = 25 * time.Second
	return &http.Client{Timeout: 45 * time.Second, Transport: tr}
}

var (
	reHref = regexp.MustCompile(`(?is)<a[^>]+href\s*=\s*["']([^"']+\.pdf[^"']*)["'][^>]*>(.*?)</a>`)
	reTags = regexp.MustCompile(`(?s)<[^>]+>`)
)

// FetchMilDocs загружает список PDF-выпусков с сайта Минобороны.
func (c *Client) FetchMilDocs(ctx context.Context) ([]MilDoc, error) {
	hc := milClient()
	var lastErr error
	for _, idx := range milIndexURLs {
		body, err := milGet(ctx, hc, idx)
		if err != nil {
			lastErr = err
			continue
		}
		docs := parseMilDocs(string(body), idx)
		if len(docs) > 0 {
			return docs, nil
		}
		lastErr = fmt.Errorf("на %s нет ссылок на PDF", idx)
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("страница не найдена")
	}
	return nil, lastErr
}

// DownloadMil скачивает оригинальный PDF с сайта.
func (c *Client) DownloadMil(ctx context.Context, u string) ([]byte, error) {
	return milGet(ctx, milClient(), u)
}

func milGet(ctx context.Context, hc *http.Client, u string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Android) NavHelper/4.4")
	req.Header.Set("Accept", "text/html,application/pdf,*/*")
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 64<<20))
}

// parseMilDocs вытаскивает ссылки на PDF и подписи к ним.
func parseMilDocs(html, base string) []MilDoc {
	seen := map[string]bool{}
	var out []MilDoc
	for _, m := range reHref.FindAllStringSubmatch(html, -1) {
		href := strings.TrimSpace(m[1])
		title := strings.TrimSpace(reTags.ReplaceAllString(m[2], " "))
		title = strings.Join(strings.Fields(title), " ")
		if href == "" {
			continue
		}
		u := href
		if !strings.HasPrefix(u, "http") {
			// относительная ссылка: считаем от корня домена
			if strings.HasPrefix(u, "/") {
				u = "https://structure.mil.ru" + u
			} else {
				u = "https://structure.mil.ru/" + u
			}
		}
		if seen[u] {
			continue
		}
		seen[u] = true
		if title == "" {
			title = u[strings.LastIndex(u, "/")+1:]
		}
		out = append(out, MilDoc{Title: title, URL: u})
	}
	return out
}
