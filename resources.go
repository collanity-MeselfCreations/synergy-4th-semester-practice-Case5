package main

import (
	_ "embed" // Директивы go:embed встраивают содержимое файлов при компиляции.

	"BEZAM_Page_Generator/pager"
)

// Исходные HTML, CSS и изображения остаются в HTML_Resources без изменений.
// Во время сборки Go помещает их байты в переменные, а при запуске
// программа не читает эти файлы с диска и не зависит от их наличия рядом с exe.

//go:embed HTML_Resources/index.html
var embeddedHTML []byte

//go:embed HTML_Resources/style.css
var embeddedCSS []byte

//go:embed HTML_Resources/assets/synergy-logo.png
var embeddedLogo []byte

//go:embed HTML_Resources/assets/synergy-mascot.png
var embeddedMascot []byte

// Собираем готовые ресурсы для передачи в pager.Generate.
var pageResources = pager.Resources{
	HTML:   embeddedHTML,
	CSS:    embeddedCSS,
	Logo:   embeddedLogo,
	Mascot: embeddedMascot,
}
