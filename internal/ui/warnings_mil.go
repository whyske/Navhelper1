// Раздел «ИМ УНиО» — российские извещения с сайта Минобороны (mil.ru).
//
// ═══════════════════════════════════════════════════════════════════════════
//  КАК РАБОТАЕТ
// ═══════════════════════════════════════════════════════════════════════════
// Кнопка «ИМ РФ (mil.ru)» в разделе ИМ УНиО открывает список PDF-выпусков,
// найденных на сайте structure.mil.ru. Нажатие на выпуск скачивает
// ОРИГИНАЛЬНЫЙ PDF (тот же файл, что на сайте), сохраняет его в папку
// приложения и предлагает открыть.
//
// Текст выпусков — на русском: это официальные российские извещения УНиО.
//
// ═══════════════════════════════════════════════════════════════════════════
//  ПРО СЕРТИФИКАТ
// ═══════════════════════════════════════════════════════════════════════════
// Сертификат Минцифры в систему НЕ устанавливается. Для запросов к mil.ru
// используется отдельный HTTP-клиент с отключённой проверкой цепочки
// (см. navwarn/milsite.go) — доверие ограничено одним доменом.
//
// ═══════════════════════════════════════════════════════════════════════════
//  НЕ УДАЛЯТЬ. Вызывается из warnings.go (кнопка в шапке раздела).
// ═══════════════════════════════════════════════════════════════════════════
package ui

import (
	"fmt"
	"path"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"ru.navhelper/internal/navwarn"
)

// openMilDocs открывает диалог со списком PDF-выпусков с mil.ru.
func (t *warningsTab) openMilDocs() {
	status := wrapLabel("Загрузка списка с structure.mil.ru…")
	box := container.NewVBox(status)
	scroll := container.NewVScroll(box)
	scroll.SetMinSize(fyne.NewSize(380, 420))

	d := dialog.NewCustom("ИМ УН и О — mil.ru", "Закрыть", scroll, t.a.Win)
	d.Resize(fyne.NewSize(420, 520))
	d.Show()

	go func() {
		c, cancel := ctx(60 * time.Second)
		defer cancel()
		docs, err := navwarn.NewClient().FetchMilDocs(c)
		fyne.Do(func() {
			box.Objects = nil
			if err != nil {
				box.Add(wrapLabel("Не удалось получить список: " + err.Error()))
				box.Refresh()
				return
			}
			box.Add(bold(fmt.Sprintf("Найдено выпусков: %d", len(docs))))
			for _, doc := range docs {
				doc := doc
				b := widget.NewButton(doc.Title, func() { t.downloadMilDoc(doc) })
				b.Alignment = widget.ButtonAlignLeading
				box.Add(b)
			}
			box.Refresh()
		})
	}()
}

// downloadMilDoc скачивает оригинальный PDF и сохраняет его.
func (t *warningsTab) downloadMilDoc(doc navwarn.MilDoc) {
	d := dialog.NewCustomWithoutButtons("Скачивание",
		wrapLabel("Скачиваю: "+doc.Title+"…"), t.a.Win)
	d.Show()

	go func() {
		c, cancel := ctx(120 * time.Second)
		defer cancel()
		data, err := navwarn.NewClient().DownloadMil(c, doc.URL)
		fyne.Do(func() {
			d.Hide()
			if err != nil {
				dialog.ShowError(fmt.Errorf("не удалось скачать: %w", err), t.a.Win)
				return
			}
			name := path.Base(doc.URL)
			if !strings.HasSuffix(strings.ToLower(name), ".pdf") {
				name += ".pdf"
			}
			name = "IM_RF_" + name
			t.writePDF(name, data)
		})
	}()
}
