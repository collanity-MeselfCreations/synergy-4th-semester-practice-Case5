package validator

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"BEZAM_Page_Generator/pager"
)

func TestParserStyle(t *testing.T) {
	tests := []struct{ input, want string }{
		{"", "default"}, {"7", "synergy"}, {"  Синергия  ", "synergy"},
		{"2", "verdana"}, {"6", "courier"},
	}
	for _, test := range tests {
		got, err := Parser(test.input, FieldTheme)
		if err != nil || got != test.want {
			t.Fatalf("Parser(%q) = %q, %v; want %q", test.input, got, err, test.want)
		}
	}
}

func TestParserRejectsUnknownStyle(t *testing.T) {
	if _, err := Parser("картофельный интерфейс 3000", FieldTheme); err == nil {
		t.Fatal("неизвестную тему нельзя принимать")
	}
}

func TestParserAcceptsPlainText(t *testing.T) {
	got, err := Parser("  ООО «Ёжик»  ", FieldName)
	if err != nil || got != "ООО «Ёжик»" {
		t.Fatalf("получили %q, %v", got, err)
	}
	if _, err := Parser(strings.Repeat("a", 251), FieldName); err == nil {
		t.Fatal("слишком длинный ввод нельзя принимать")
	}
}

func TestFileCheckDetectsTampering(t *testing.T) {
	file := filepath.Join(t.TempDir(), "check.txt")
	initial := []byte("correct content")
	if err := os.WriteFile(file, initial, 0o644); err != nil {
		t.Fatal(err)
	}
	report := pager.Report{Files: []pager.FileRecord{{
		Path: file, Size: int64(len(initial)), SHA256: sha256.Sum256(initial),
	}}}
	if err := FileCheck(report); err != nil {
		t.Fatalf("файл должен пройти: %v", err)
	}
	// Тот же размер, но другое содержимое: одна только проверка размера НЕ спасла бы.
	if err := os.WriteFile(file, []byte("wrong!! content"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := FileCheck(report); err == nil {
		t.Fatal("контрольная сумма заметит замену содержимого")
	}
}
