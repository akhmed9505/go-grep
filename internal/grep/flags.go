package grep

import (
	"github.com/spf13/pflag"
)

// Flags хранит указатели на значения флагов, которые возвращает pflag.
type Flags struct {
	After   *int  // Контекст после совпадения
	Before  *int  // Контекст до совпадения
	Context *int  // Контекст вокруг совпадения (симметричный)
	Count   *bool // Режим подсчета
	Ignore  *bool // Игнорирование регистра
	Invert  *bool // Инверсия результата
	Fixed   *bool // Фиксированная строка
	LineNum *bool // Вывод номеров строк
}

// InitFlags инициализирует и возвращает структуру Flags с флагами командной строки.
func InitFlags() Flags {
	return Flags{
		After:   pflag.IntP("after", "A", 0, "Вывести N строк после совпадения (контекст)"),
		Before:  pflag.IntP("before", "B", 0, "Вывести N строк до совпадения (контекст)"),
		Context: pflag.IntP("around", "C", 0, "Вывести N строк до и после совпадения"),
		Count:   pflag.BoolP("count", "c", false, "Вывести только количество подходящих строк"),
		Ignore:  pflag.BoolP("ignore-case", "i", false, "Игнорировать регистр"),
		Invert:  pflag.BoolP("invert-match", "v", false, "Выводить строки, которые НЕ подходят под шаблон"),
		Fixed:   pflag.BoolP("fixed-strings", "F", false, "Использовать обычное строковое сравнение вместо регулярных выражений"),
		LineNum: pflag.BoolP("line-number", "n", false, "Выводить номера строк"),
	}
}

// ExportToConfig преобразует указатели из Flags в структуру Config со значениями.
func (f Flags) ExportToConfig(pattern string) Config {
	return Config{
		After:      *f.After,
		Before:     *f.Before,
		Context:    *f.Context,
		Count:      *f.Count,
		IgnoreCase: *f.Ignore,
		Invert:     *f.Invert,
		Fixed:      *f.Fixed,
		LineNum:    *f.LineNum,
		Pattern:    pattern,
	}
}
