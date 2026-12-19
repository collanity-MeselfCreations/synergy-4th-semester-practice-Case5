package pager

import (
	"bytes"
	"html/template"
	"strings"
	"testing"
)

func TestDefaultCompany(t *testing.T) {
	data := DefaultCompany()
	if data.Name != "ООО «БЕЗАМ»" || !data.IsDefaultCompany {
		t.Fatalf("стандартные данные повреждены: %+v", data)
	}
}

func TestFallbackHTML(t *testing.T) {
	contents, err := emergencyFiles.ReadFile("fallback/index.html")
	if err != nil {
		t.Fatal(err)
	}
	tmpl, err := template.New("index.html").Parse(string(contents))
	if err != nil {
		t.Fatal(err)
	}
	var result bytes.Buffer
	if err := tmpl.Execute(&result, DefaultCompany()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result.String(), "ООО «БЕЗАМ»") {
		t.Fatal("не произошло подстановки компании")
	}
}
