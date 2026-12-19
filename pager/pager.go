// Package pager — из готовых данных и HTML/CSS-шаблона
// upd: функционал чтения данных из внешнего шалона отключен до лучших времен.
// создаёт итоговые файлы. Он НЕ спрашивает пользователя и НЕ парсит ввод.
package pager

import (
	"bytes"         // Буфер байтов: сначала готовим HTML в памяти.
	"crypto/sha256" // Считаем SHA-256 записываемого содержимого.
	"embed"         // Встраиваем аварийный запасной шаблон при компиляции.
	"fmt"           // Тексты ошибок с пояснением.
	"html/template" // Обработка HTML-шаблона и безопасная подстановка строк.

	// "io"            // io.Discard для пробного выполнения шаблона.
	"os"            // Чтение/запись файлов, создание каталогов.
	"path/filepath" // Переносимый способ построения файловых путей.
	// "strings"       // Простейшая проверка наличия ключевых полей шаблона.
)

// Company — данные, поступающие от main. Имена с заглавной буквы,
// потому что html/template обращается к экспортируемым полям структуры.
type Company struct {
	Name             string
	Activity         string
	Registration     string
	Address          string
	Theme            string
	IsDefaultCompany bool // Нужен шаблону для показа данных только о БЕЗАМ.
}

// DefaultCompany возвращает готовое ЗНАЧЕНИЕ с реквизитами БЕЗАМ.
// Не изменяемая глобальная переменная: каждый вызов получает собственную копию.
func DefaultCompany() Company {
	return Company{
		Name:             "ООО «БЕЗАМ»",
		Activity:         "Разработка компьютерного программного обеспечения (ОКВЭД 62.01)",
		Registration:     "23 июня 2008 года",
		Address:          "г. Москва, Тетеринский переулок, дом 16, офис 1 (юридический адрес)",
		Theme:            "default",
		IsDefaultCompany: true,
	}
}

// TemplateSource описывает источник HTML и CSS.
type TemplateSource string

const (
	ExternalTemplate TemplateSource = "external" // Отдельные редактируемые файлы.
	FallbackTemplate TemplateSource = "fallback" // Резерв из пакета pager.
)

// FileRecord — одна строка отчёта о результате работы генератора.
type FileRecord struct {
	Path   string
	Size   int64
	SHA256 [32]byte // Фиксированный массив из 32 байтов, не текст и не срез.
}

// Report содержит список ожидаемых результатов для независимой проверки.
type Report struct{ Files []FileRecord }

//go:embed fallback/index.html fallback/style.css
var emergencyFiles embed.FS

// Временно отключены чтение, проверка и восстановление внешних шаблонов.
// Код оставлен для дальнейшей разработки.
/*
const externalHTML = "HTML_Resources/index.html"
const externalCSS = "HTML_Resources/style.css"

// InspectExternal задаёт «инженерный контракт» для внешнего шаблона:
//  1. файл существует и доступен для чтения;
//  2. HTML имеет базовые структурные теги и поле имени;
//  3. присутствует параметр темы;
//  4. синтаксис html/template корректен и пробное выполнение успешно;
//  5. CSS и упомянутые в шаблоне картинки доступны.
//
// Это НЕ проверка стандартов HTML/CSS, а тест пригодности к генератору.
func InspectExternal() error {
	html, err := os.ReadFile(externalHTML)
	if err != nil {
		return fmt.Errorf("не открыть HTML %s: %w", externalHTML, err)
	}
	css, err := os.ReadFile(externalCSS)
	if err != nil {
		return fmt.Errorf("не открыть CSS %s: %w", externalCSS, err)
	}
	if len(css) == 0 {
		return fmt.Errorf("CSS-файл пуст")
	}

	if err := checkHTMLTemplate(html); err != nil {
		return err
	}

	for _, asset := range []string{"synergy-logo.png", "synergy-mascot.png"} {
		src := "assets/" + asset
		if strings.Contains(string(html), src) {
			path := filepath.Join("HTML_Resources", "assets", asset)
			if _, err := os.Stat(path); err != nil {
				return fmt.Errorf("в HTML указан ресурс %s, но файла нет: %w", path, err)
			}
		}
	}
	return nil
}

// checkHTMLTemplate — внутренняя проверка, принадлежащая самому pager.
func checkHTMLTemplate(html []byte) error {
	page := string(html)
	for _, required := range []string{"<!DOCTYPE html>", "<html", "</html>", "{{.Name}}", ".Theme"} {
		if !strings.Contains(page, required) {
			return fmt.Errorf("шаблон не содержит обязательный фрагмент %q", required)
		}
	}
	// Разбор структуры шаблона выявляет, например, незакрытое {{if}}.
	tmpl, err := template.New("index.html").Parse(page)
	if err != nil {
		return fmt.Errorf("ошибка синтаксиса HTML-шаблона: %w", err)
	}

	// Пробный запуск позволяет поймать ошибочные имена полей (например .Adress).
	// io.Discard означает «никуда не сохраняй результат пробного выполнения».
	if err := tmpl.Execute(io.Discard, DefaultCompany()); err != nil {
		return fmt.Errorf("не удалось выполнить HTML-шаблон: %w", err)
	}
	return nil
}

// RestoreMissing создаёт отсутствующие файлы заготовки, НЕ перезаписывая
// уже существующие. Содержимое запасного шаблона встроено в скомпилированный Go.
func RestoreMissing() error {
	if err := os.MkdirAll("HTML_Resources", 0o755); err != nil {
		return err
	}
	replacements := []struct{ target, source string }{
		{externalHTML, "fallback/index.html"},
		{externalCSS, "fallback/style.css"},
	}
	for _, item := range replacements {
		if _, err := os.Stat(item.target); err == nil {
			continue // Не трогаем уже существующий дизайн пользователя.
		} else if !os.IsNotExist(err) {
			return err
		}
		content, err := emergencyFiles.ReadFile(item.source)
		if err != nil {
			return err
		}
		// O_EXCL требует, чтобы файл ещё не существовал: защита от затирания.
		file, err := os.OpenFile(item.target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err != nil {
			return err
		}
		if _, err := file.Write(content); err != nil {
			file.Close()
			return err
		}
		if err := file.Close(); err != nil {
			return err
		}
	}
	return nil
}

*/

// Resources — исходные байты HTML, CSS и изображений.
// main передаёт их из встроенных ресурсов; обращаться к внешним файлам не нужно.
type Resources struct {
	HTML, CSS    []byte
	Logo, Mascot []byte
}

// Generate готовит файлы и возвращает (отчёт, ошибка).
// Временно отключён прежний выбор источника и чтение шаблона.
/*
// Параметр source определяет: читать внешний прототип или взять резерв.
func Generate(company Company, source TemplateSource) (Report, error) {
	var report Report
	var html, css []byte
	var err error

	switch source {
	case ExternalTemplate:
		// Отдельные файлы: можно менять HTML и CSS без пересборки Go.
		if err = InspectExternal(); err != nil {
			return report, err
		}
		html, err = os.ReadFile(externalHTML)
		if err != nil {
			return report, err
		}
		css, err = os.ReadFile(externalCSS)
		if err != nil {
			return report, err
		}
	case FallbackTemplate:
		// Запасной вариант сохранён ВНУТРИ скомпилированной программы.
		html, err = emergencyFiles.ReadFile("fallback/index.html")
		if err != nil {
			return report, err
		}
		css, err = emergencyFiles.ReadFile("fallback/style.css")
		if err != nil {
			return report, err
		}
	default:
		return report, fmt.Errorf("неизвестный источник шаблона %q", source)
	}

*/

func Generate(company Company, resources Resources) (Report, error) {
	var report Report
	// HTML и CSS уже находятся в памяти. Сохраняем исходную разметку и стили.
	html, css := resources.HTML, resources.CSS

	// Сперва формируем HTML полностью в ОПЕРАТИВНОЙ памяти.
	// Так ошибки шаблона не оставят незаписанную половину index.html.
	tmpl, err := template.New("index.html").Parse(string(html))
	if err != nil {
		return report, fmt.Errorf("ошибка разбора шаблона: %w", err)
	}
	var buffer bytes.Buffer
	if err := tmpl.Execute(&buffer, company); err != nil {
		return report, fmt.Errorf("ошибка подстановки: %w", err)
	}

	if err := os.MkdirAll("output", 0o755); err != nil {
		return report, err
	}
	// Сохраняем страницу и стили через общую вспомогательную функцию.
	for _, item := range []struct {
		name string
		data []byte
	}{
		{"index.html", buffer.Bytes()}, {"style.css", css},
	} {
		path := filepath.Join("output", item.name)
		record, err := saveFile(path, item.data)
		if err != nil {
			return report, err
		}
		report.Files = append(report.Files, record)
	}

	// Временно отключено чтение изображений из внешнего каталога.
	/*
		// Копируем только два известных изображения для пасхальной темы.
		// Другие картинки можно добавить позднее, если будут нужны.
		if source == ExternalTemplate {
			for _, name := range []string{"synergy-logo.png", "synergy-mascot.png"} {
				from := filepath.Join("HTML_Resources", "assets", name)
				if _, err := os.Stat(from); os.IsNotExist(err) {
					continue // Если в шаблоне нет ссылки, отсутствие картинки допустимо.
				} else if err != nil {
					return report, err
				}
				data, err := os.ReadFile(from)
				if err != nil {
					return report, err
				}
				to := filepath.Join("output", "assets", name)
				record, err := saveFile(to, data)
				if err != nil {
					return report, err
				}
				report.Files = append(report.Files, record)
			}
		}
	*/

	// Те же изображения уже встроены в программу. Записываем их в output/assets,
	// чтобы ссылки в исходном HTML оставались рабочими, в том числе в теме «Синергия».
	for _, item := range []struct {
		name string
		data []byte
	}{
		{"synergy-logo.png", resources.Logo},
		{"synergy-mascot.png", resources.Mascot},
	} {
		to := filepath.Join("output", "assets", item.name)
		record, err := saveFile(to, item.data)
		if err != nil {
			return report, err
		}
		report.Files = append(report.Files, record)
	}
	return report, nil
}

// saveFile записывает байты и формирует ожидаемую запись для контролёра.
func saveFile(path string, data []byte) (FileRecord, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return FileRecord{}, err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return FileRecord{}, err
	}
	return FileRecord{Path: path, Size: int64(len(data)), SHA256: sha256.Sum256(data)}, nil
}
