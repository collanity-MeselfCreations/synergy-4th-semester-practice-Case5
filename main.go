// main — точка входа приложения BEZAM Page Generator.
// Здесь НЕТ HTML-разметки, CSS, проверки записанных байтов или логики шаблона.
// main только связывает отдельные компоненты программы.
package main

import (
	"bufio"   // Позволяет читать строку из терминала целиком, включая пробелы.
	"fmt"     // Печатает вопросы, сообщения и ошибки в терминал.
	"io"      // Нужен для распознавания конца входного потока io.EOF.
	"os"      // os.Stdin (ввод), os.Stderr (ошибки), os.Exit (завершение).
	"strings" // TrimSpace удаляет пробелы и перевод строки по краям.

	"BEZAM_Page_Generator/pager"     // Наш пакет: шаблоны, генерация HTML/CSS, отчёт.
	"BEZAM_Page_Generator/validator" // Наш пакет: разбор ввода и проверка результата.
)

func main() {
	// Константы здесь не нужны: просто сохраняем текст в переменных.
	softName := "BEZAM Page Generator"
	softVersion := "v0.4"
	fmt.Println(softName, softVersion)
	// fmt.Println("Привествие.")

	// ОДИН reader используется для всех вопросов: так удобнее при вводе с клавиатуры.
	reader := bufio.NewReader(os.Stdin)

	// Читаем название. askLine ничего не знает о правилах выбора названия.
	rawName, err := askLine(reader, "Название организации (Пустой ввод = значения по умолчанию): ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "Не удалось прочитать название:", err)
		os.Exit(1)
	}

	// Parser получает готовую строку, не читает клавиатуру сам.
	name, err := validator.Parser(rawName, validator.FieldName)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка в названии:", err)
		os.Exit(1)
	}

	// Подготовим данные для генератора. Это обычное значение типа pager.Company.
	var company pager.Company
	if name == "" {
		// Пустая строка — используется ПОЛНЫЙ комплект сведений о БЕЗАМ.
		company = pager.DefaultCompany()
	} else {
		// Иная организация: НЕ присваиваем ей адрес и ОКВЭД БЕЗАМ.
		company.Name = name
		company.IsDefaultCompany = false

		company.Activity = readOptional(reader, "Вид деятельности (Enter — пропустить): ", validator.FieldActivity)
		company.Registration = readOptional(reader, "Дата регистрации (Enter — пропустить): ", validator.FieldRegistration)
		company.Address = readOptional(reader, "Юридический адрес (Enter — пропустить): ", validator.FieldAddress)
	}

	// Повторяем запрос стиля, пока пользователь не введёт известный вариант.
	for {
		rawStyle, readErr := askLine(reader,
			"Стиль: 1=основная, 2=Verdana, 3=Georgia, 4=Trebuchet, 5=Times, 6=Courier, 7=Синергия (Enter=1): ")
		if readErr != nil {
			fmt.Fprintln(os.Stderr, "Ошибка чтения стиля:", readErr)
			os.Exit(1)
		}
		style, parseErr := validator.Parser(rawStyle, validator.FieldTheme)
		if parseErr != nil {
			fmt.Println("Непонятный вариант:", parseErr)
			continue
		}
		company.Theme = style
		break
	}

	// Временно отключён выбор внешнего или резервного шаблона.
	// Теперь ресурсы уже встроены в программу при компиляции (resources.go).
	/*
		// pager сам решает, пригоден ли внешний HTML+CSS-шаблон.
		// main получает только результат и НЕ лезет в синтаксис шаблона.
		source := pager.ExternalTemplate
		if checkErr := pager.InspectExternal(); checkErr != nil {
			fmt.Println("Внешний шаблон не прошёл проверку:", checkErr)
			rawAnswer, readErr := askLine(reader, "Использовать встроенный запасной шаблон? [д/н]: ")
			if readErr != nil {
				fmt.Fprintln(os.Stderr, "Ошибка чтения ответа:", readErr)
				os.Exit(1)
			}
			answer := strings.ToLower(strings.TrimSpace(rawAnswer))
			if answer != "д" && answer != "да" && answer != "y" && answer != "yes" {
				fmt.Println("Генерация отменена. Исходные файлы не изменены.")
				return
			}
			source = pager.FallbackTemplate
			// Если внешних файлов действительно НЕТ, создаём отсутствующие
			// из встроенного резерва. Имеющиеся файлы НЕ перезаписываем.
			if restoreErr := pager.RestoreMissing(); restoreErr != nil {
				fmt.Println("Запасной шаблон для этого запуска доступен, но восстановить файлы не удалось:", restoreErr)
			}
		}

	*/

	// Наконец вызываем генератор: ему передали ВСЕ нужные данные и выбор источника.
	// report, genErr := pager.Generate(company, source)
	// Вместо выбора источника передаём готовые байты встроенных ресурсов.
	report, genErr := pager.Generate(company, pageResources)
	if genErr != nil {
		fmt.Fprintln(os.Stderr, "Генератор сообщил об ошибке:", genErr)
		os.Exit(1)
	}

	// Отчёт генератора — НЕ доказательство, что данные прочитываются обратно.
	// пакет validator проверяет реальное состояние на диске.
	if checkErr := validator.FileCheck(report); checkErr != nil {
		fmt.Fprintln(os.Stderr, "Файловая проверка не пройдена:", checkErr)
		os.Exit(1)
	}

	fmt.Println("Готово! Список созданных и проверенных файлов:")
	for _, file := range report.Files {
		// %s — строка; %d — целое число в десятичной записи.
		fmt.Printf("  %s (%d байт)\n", file.Path, file.Size)
	}
	fmt.Println("Откройте output/index.html в браузере.")
}

// askLine — только чтение строки из терминала, БЕЗ анализа её смысла.
// Возвращает ДВА результата: (прочитанный текст, ошибка).
func askLine(reader *bufio.Reader, question string) (string, error) {
	fmt.Print(question)
	line, err := reader.ReadString('\n')
	if err == io.EOF {
		// Если ввода больше нет, вернуть всё, что успели прочитать.
		// При запуске через перенаправление ввода последняя строка
		// может не иметь завершающего перевода строки — это допустимо.
		return strings.TrimSpace(line), nil
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

// readOptional — реализация только для учебного примера: поле необязательно.
// В реальном продакшене программе ошибку чтения лучше возвращать вызывающему коду,
// а не завершать программу здесь. Этот участок  упорщен намеренно.
func readOptional(reader *bufio.Reader, question string, field validator.Field) string {
	for {
		text, err := askLine(reader, question)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Ошибка чтения:", err)
			os.Exit(1)
		}
		value, parseErr := validator.Parser(text, field)
		if parseErr == nil {
			return value
		}
		fmt.Println("Некорректное значение:", parseErr)
	}
}
