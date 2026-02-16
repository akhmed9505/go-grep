package grep

import (
	"bufio"
	"io"
)

// Config определяет параметры для операции grep.
type Config struct {
	After      int    // Количество строк контекста после совпадения
	Before     int    // Количество строк контекста до совпадения
	Context    int    // Симметричный контекст
	Count      bool   // Режим подсчета
	IgnoreCase bool   // Игнорировать регистр при поиске
	Invert     bool   // Инвертировать результат (вывести несовпадающие строки)
	Fixed      bool   // Использовать фиксированную строку вместо regex
	LineNum    bool   // Выводить номера строк
	Pattern    string // Шаблон для поиска
}

// Process считывает данные из ввода и выводит подходящие строки через printer, используя matcher.
func Process(input io.Reader, filename string, cfg Config, m Matcher, p Printer) error {
	// Приведение контекста к единому формату
	if cfg.Context > 0 {
		cfg.After = cfg.Context
		cfg.Before = cfg.Context
	}

	scanner := bufio.NewScanner(input)
	lineIdx := 0      // Текущий номер строки
	matchedCount := 0 // Счетчик совпадений для режима -c

	// Вспомогательная структура для хранения строк в буфере контекста
	type lineData struct {
		num  int    // Номер строки
		text string // Текст строки
	}
	beforeBuffer := make([]lineData, 0, cfg.Before) // Скользящее окно для контекста "до"
	afterCount := 0                                 // Счетчик оставшихся строк контекста "после"
	lastPrintedLine := -1                           // Номер последней выведенной строки (для избежания дублей)

	// Основной цикл построчного чтения
	for scanner.Scan() {
		lineIdx++
		text := scanner.Text()

		// Проверка совпадения с учетом инверсии
		isMatch := m.Match(text)
		if cfg.Invert {
			isMatch = !isMatch // Инвертируем результат для флага -v
		}

		if isMatch {
			matchedCount++
			if cfg.Count {
				continue // В режиме подсчета не выводим строки
			}

			// Расчет разделителя (--) между несмежными блоками контекста
			firstUnprinted := lineIdx
			for _, l := range beforeBuffer {
				if l.num > lastPrintedLine {
					firstUnprinted = l.num
					break
				}
			}

			// Если есть разрыв между блоками контекста, печатаем разделитель
			if (cfg.After > 0 || cfg.Before > 0) && lastPrintedLine != -1 && firstUnprinted > lastPrintedLine+1 {
				p.PrintSeparator()
			}

			// Вывод контекста "До"
			for _, l := range beforeBuffer {
				if l.num > lastPrintedLine {
					p.PrintLine(filename, l.text, l.num, false)
					lastPrintedLine = l.num
				}
			}
			beforeBuffer = beforeBuffer[:0] // Очищаем буфер после использования

			// Печать совпавшей строки
			p.PrintLine(filename, text, lineIdx, true)
			lastPrintedLine = lineIdx
			afterCount = cfg.After // Устанавливаем счетчик для контекста "после"

		} else {
			// Обработка несовпадающих строк
			if afterCount > 0 {
				// Выводим строку как контекст после предыдущего совпадения
				if lineIdx > lastPrintedLine {
					p.PrintLine(filename, text, lineIdx, false)
					lastPrintedLine = lineIdx
				}
				afterCount--
			} else if cfg.Before > 0 {
				// Добавляем строку в скользящее окно для контекста "до"
				if len(beforeBuffer) >= cfg.Before {
					beforeBuffer = beforeBuffer[1:] // Удаляем самую старую строку
				}
				beforeBuffer = append(beforeBuffer, lineData{num: lineIdx, text: text})
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	if cfg.Count {
		p.PrintCount(filename, matchedCount)
	}

	return nil
}
