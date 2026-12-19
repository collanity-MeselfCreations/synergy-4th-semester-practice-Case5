// validator занимается контролем входных значений и независимо проверяет
// созданные файлы. Сам он не спрашивает пользователя и ничего не генерирует.
package validator

import (
	"crypto/sha256" // Контрольная сумма содержимого файла.
	"fmt"           // Создание сообщения об ошибке.
	"os"            // Чтение результата с диска.
	"strings"       // Нормализация строк.
	"unicode/utf8"  // Подсчёт символов Unicode, а не только байтов UTF-8.

	"BEZAM_Page_Generator/pager" // Тип отчёта, который возвращает генератор.
)

// Field — тип категории вводимого значения. Это не просто любая строка:
// компилятор подскажет, что Parser ожидает именно Field.
type Field string

const (
	FieldName         Field = "name"
	FieldActivity     Field = "activity"
	FieldRegistration Field = "registration"
	FieldAddress      Field = "address"
	FieldTheme        Field = "theme"
)

// Parser получает СЫРОЙ текст и категорию поля, а возвращает
// НОРМАЛИЗОВАННЫЙ текст и возможную ошибку: (data string, err error).
// Вопросы в консоль, значения по умолчанию для БЕЗАМ и запись HTML
// принципиально НЕ относятся к обязанностям парсера.
func Parser(raw string, field Field) (string, error) {
	clean := strings.TrimSpace(raw)

	if field == FieldTheme {
		// Для выбора темы допустимы только заранее объявленные варианты.
		switch strings.ToLower(clean) {
		case "", "1", "default", "основная":
			return "default", nil
		case "2", "verdana", "вердана":
			return "verdana", nil
		case "3", "georgia", "джорджия":
			return "georgia", nil
		case "4", "trebuchet", "требуше":
			return "trebuchet", nil
		case "5", "times", "times new roman", "классическая":
			return "times", nil
		case "6", "courier", "courier new", "терминал":
			return "courier", nil
		case "7", "synergy", "синергия":
			return "synergy", nil
		default:
			return "", fmt.Errorf("неизвестный стиль %q", raw)
		}
	}

	// Все обычные поля — пользовательский текст, а не код HTML.
	switch field {
	case FieldName, FieldActivity, FieldRegistration, FieldAddress:
		// Не принимаем управляющий NUL, который может ломать обмен данными.
		if strings.ContainsRune(clean, '\x00') {
			return "", fmt.Errorf("поле %s содержит недопустимый нулевой байт", field)
		}
		if utf8.RuneCountInString(clean) > 250 {
			return "", fmt.Errorf("поле %s длиннее 250 символов", field)
		}
		return clean, nil // Пустые значения не запрещены: решение принимает main.
	default:
		return "", fmt.Errorf("неизвестное поле парсера: %q", field)
	}
}

// FileCheck НЕ создаёт файлов. Он читает уже записанное на диск и сверяет
// с отчётом pager. Это более надёжно, чем сравнение времени создания.
func FileCheck(report pager.Report) error {
	if len(report.Files) == 0 {
		return fmt.Errorf("генератор вернул пустой список файлов")
	}
	for _, expected := range report.Files {
		data, err := os.ReadFile(expected.Path)
		if err != nil {
			return fmt.Errorf("не удалось прочитать %q: %w", expected.Path, err)
		}
		if int64(len(data)) != expected.Size {
			return fmt.Errorf("неверный размер %q: ожидали %d, прочитали %d",
				expected.Path, expected.Size, len(data))
		}
		actualHash := sha256.Sum256(data)
		if actualHash != expected.SHA256 {
			return fmt.Errorf("контрольная сумма файла %q не совпадает с отчётом", expected.Path)
		}
	}
	return nil
}
