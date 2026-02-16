package grep

import (
	"fmt"
	"io"
)

// Printer отвечает за вывод результатов grep.
type Printer interface {
	PrintLine(filename string, line string, num int, isMatch bool)
	PrintSeparator()
	PrintCount(filename string, count int)
}

// consolePrinter реализует вывод в консоль с поддержкой форматирования
type consolePrinter struct {
	out           io.Writer // Поток вывода
	showLineNum   bool      // Флаг вывода номеров строк
	showFilenames bool      // Флаг вывода имен файлов
}

// NewPrinter возвращает новый консольный принтер.
// out - куда писать результаты.
// showLineNum - включать ли номера строк.
// showFilenames - выводить ли префиксы имен файлов.
func NewPrinter(out io.Writer, showLineNum bool, showFilenames bool) Printer {
	return &consolePrinter{
		out:           out,
		showLineNum:   showLineNum,
		showFilenames: showFilenames,
	}
}

// PrintLine выводит одну строку с учетом настроек форматирования.
// isMatch определяет, является ли строка совпадением (true) или контекстом (false).
func (p *consolePrinter) PrintLine(filename string, line string, num int, isMatch bool) {
	// Выбираем разделитель: ":" для совпадений, "-" для контекста
	sep := "-"
	if isMatch {
		sep = ":"
	}

	// Выводим имя файла, если требуется (многофайловый режим)
	if p.showFilenames && filename != "" {
		fmt.Fprintf(p.out, "%s%s", filename, sep)
	}

	// Выводим номер строки, если требуется (флаг -n)
	if p.showLineNum {
		fmt.Fprintf(p.out, "%d%s%s\n", num, sep, line)
	} else {
		fmt.Fprintln(p.out, line)
	}
}

// PrintSeparator выводит разделитель между несмежными блоками контекста
func (p *consolePrinter) PrintSeparator() {
	fmt.Fprintln(p.out, "--")
}

// PrintCount выводит количество совпадений (для режима -c)
func (p *consolePrinter) PrintCount(filename string, count int) {
	if p.showFilenames && filename != "" {
		fmt.Fprintf(p.out, "%s:", filename) // Префикс имени файла
	}
	fmt.Fprintln(p.out, count)
}
