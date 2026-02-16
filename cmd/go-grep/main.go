package main

import (
	"fmt"
	"io"
	"os"

	"github.com/akhmed9505/go-grep/internal/grep"

	"github.com/spf13/pflag"
)

func main() {
	f := grep.InitFlags()
	pflag.Parse()

	args := pflag.Args()
	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "Использование: go-grep [флаги] шаблон [файл...]\n")
		os.Exit(1)
	}

	pattern := args[0]
	cfg := f.ExportToConfig(pattern)

	files := args[1:]
	if len(files) == 0 {
		files = append(files, "") // Пустая строка означает чтение из stdin
	}

	// Создаем matcher на основе конфигурации
	m, err := grep.NewMatcher(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка компиляции шаблона: %v\n", err)
		os.Exit(1)
	}

	// Показывать имя файла, если поиск идет по более чем одному файлу
	showFilenames := len(files) > 1
	p := grep.NewPrinter(os.Stdout, cfg.LineNum, showFilenames)

	// Обрабатываем каждый файл (или stdin)
	for _, filePath := range files {
		var input io.ReadCloser = os.Stdin
		var currentFilename string

		if filePath != "" {
			file, err := os.Open(filePath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Ошибка открытия файла %s: %v\n", filePath, err)
				continue // Переходим к следующему файлу
			}
			defer file.Close()
			input = file
			currentFilename = filePath
		}

		// Запускаем основную обработку
		if err := grep.Process(input, currentFilename, cfg, m, p); err != nil {
			fmt.Fprintf(os.Stderr, "Ошибка при обработке %s: %v\n", filePath, err)
		}
	}
}
