package text

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Блок text закрепляет работу со строками:
// string, byte, rune, immutable string, Unicode,
// пакет strings и простые операции над текстом.

// ByteLen возвращает длину строки в байтах.
//
// TODO: верните размер s в байтах. Для Unicode-строк количество байт может быть больше количества символов.
func ByteLen(s string) int {
	return len(s)
}

// RuneLen возвращает количество кодовых точек Unicode в строке.
//
// TODO: верните количество Unicode code points в s. Составной emoji или буква с комбинируемым знаком могут содержать несколько rune.
func RuneLen(s string) int {
	return utf8.RuneCountInString(s)
}

// FirstRune возвращает первую кодовую точку Unicode строки.
//
// TODO: верните первую кодовую точку Unicode s как строку. Для пустой строки верните "".
func FirstRune(s string) string {
	runes := []rune(s)

	if len(runes) == 0 {
		return ""
	}

	return string(runes[0])
}

// LastRune возвращает последнюю кодовую точку Unicode строки.
//
// TODO: верните последнюю кодовую точку Unicode s как строку. Для пустой строки верните "".
func LastRune(s string) string {
	runes := []rune(s)

	if len(runes) == 0 {
		return ""
	}

	return string(runes[len(runes)-1])
}

// Trim убирает пробелы по краям строки.
//
// TODO: верните s без пробельных символов по краям. Внутреннее содержимое строки не изменяйте.
func Trim(s string) string {
	return strings.TrimSpace(s)
}

// ToLower переводит строку в нижний регистр.
//
// TODO: верните s в нижнем регистре с корректной обработкой латиницы и кириллицы.
func ToLower(s string) string {
	return strings.ToLower(s)
}

// ToUpper переводит строку в верхний регистр.
//
// TODO: верните s в верхнем регистре с корректной обработкой латиницы и кириллицы.
func ToUpper(s string) string {
	return strings.ToUpper(s)
}

// NormalizeEmail нормализует email.
//
// TODO: удалите пробельные символы по краям email и приведите всю строку к нижнему регистру.
func NormalizeEmail(email string) string {
	email = strings.TrimSpace(email)
	return strings.ToLower(email)
}

// ContainsWord проверяет, содержит ли text подстроку word.
//
// TODO: верните true, если word встречается внутри text. Поиск чувствителен к регистру; пустая строка word считается найденной.
func ContainsWord(text, word string) bool {
	return strings.Contains(text, word)
}

// ReplaceFirstRune заменяет первую кодовую точку Unicode строки.
//
// TODO: верните новую строку, заменив первую кодовую точку Unicode s на r. Для пустой строки верните "".
func ReplaceFirstRune(s string, r rune) string {
	runes := []rune(s)

	if len(runes) == 0 {
		return ""
	}

	runes[0] = r

	return string(runes)
}

// ReverseRunes разворачивает строку по кодовым точкам Unicode.
//
// TODO: верните s в обратном порядке по кодовым точкам Unicode. Кириллица и emoji не должны повреждаться.
func ReverseRunes(s string) string {
	runes := []rune(s)

	for i := 0; i < len(runes)/2; i++ {
		temp := runes[i]
		runes[i] = runes[len(runes)-1-i]
		runes[len(runes)-1-i] = temp
	}

	return string(runes)
}

// Initials возвращает инициалы имени и фамилии.
//
// TODO: очистите имя и фамилию по краям, возьмите первые Unicode-символы непустых частей, переведите их в верхний регистр и соедините без разделителя.
func Initials(firstName, lastName string) string {
	firstName = strings.TrimSpace(firstName)
	lastName = strings.TrimSpace(lastName)

	result := ""

	if firstName != "" {
		firstRune := []rune(firstName)[0]
		result = result + string(unicode.ToUpper(firstRune))
	}

	if lastName != "" {
		lastRune := []rune(lastName)[0]
		result = result + string(unicode.ToUpper(lastRune))
	}

	return result
}

// RepeatWord повторяет слово count раз.
//
// TODO: верните word, повторённое count раз без разделителя. При count <= 0 верните "".
func RepeatWord(word string, count int) string {
	if count <= 0 {
		return ""
	}

	return strings.Repeat(word, count)
}

// JoinWithComma объединяет строки через запятую.
//
// TODO: соедините элементы values через запятую без дополнительных пробелов. Для пустого или nil-среза верните "".
func JoinWithComma(values []string) string {
	return strings.Join(values, ",")
}

// IsPalindrome проверяет, является ли строка палиндромом.
//
// TODO: верните true, если s читается одинаково в обоих направлениях после удаления пробелов и приведения к одному регистру. Поддержите Unicode.
func IsPalindrome(s string) bool {
	runes := []rune(s)
	newRunes := []rune{}

	for _, r := range runes {
		if unicode.IsSpace(r) {
			continue
		}

		newRunes = append(newRunes, unicode.ToLower(r))
	}

	for i := 0; i < len(newRunes)/2; i++ {
		if newRunes[i] != newRunes[len(newRunes)-1-i] {
			return false
		}
	}

	return true
}
