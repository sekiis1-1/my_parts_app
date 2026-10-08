package utils

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// 比較・照合用に法人格表記やスペースを除去・標準化
func NormalizeName(name string) string {
	r := strings.NewReplacer(
		"株式会社", "",
		"（株）", "",
		"(株)", "",
		"有限会社", "",
		"（有）", "",
		"(有)", "",
		"合同会社", "",
		"（合）", "",
		"(合)", "",
		"　", "",
		" ", "",
	)
	return strings.ToLower(r.Replace(name))
}

// 文字列内の全角記号、スペースを対応する半角記号に標準化
func NormalizeSymbols(symbol string) string {
	r := strings.NewReplacer(
		"　", " ",
		"（", "(",
		"）", ")",
		"、", ",",
		"・", "/",
		"／", "/",
		"。", ".",
		"．", ".",
	)
	return strings.TrimSpace(r.Replace(symbol))
}

// 全角英数字（０-９, Ａ-Ｚ, ａ-ｚ）および全角ハイフン・記号を半角に変換
func ToHalfWidth(s string) string {
	var result strings.Builder
	result.Grow(len(s))

	for _, r := range s {
		// 全角数字 (０-９) -> 半角数字 (0-9)
		// 全角大文字 (Ａ-Ｚ) -> 半角大文字 (A-Z)
		// 全角小文字 (ａ-ｚ) -> 半角小文字 (a-z)
		if r >= 0xFF10 && r <= 0xFF5A {
			result.WriteRune(r - 0xFEE0)
		} else if r == '－' || r == '―' || r == '‐' || r == 'ー' {
			// ハイフン類の半角化（型式などで頻出）
			result.WriteRune('-')
		} else {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// 記号標準化＋英数字半角化をまとめて行いたい場合の複合関数
func NormalizeText(s string) string {
	// 1. 記号・スペースの標準化
	cleaned := NormalizeSymbols(s)
	// 2. 全角英数字の半角化
	return ToHalfWidth(cleaned)
}

// 記号やカンマを含む金額文字列を float64 に変換
func ParseCurrencyString(val string) (float64, error) {
	r := strings.NewReplacer(
		"¥", "",
		"￥", "",
		",", "",
		" ", "",
		"　", "",
		"\t", "",
	)
	cleaned := strings.TrimSpace(r.Replace(val))

	if cleaned == "" {
		return 0, nil
	}

	return strconv.ParseFloat(cleaned, 64)
}

// 標準日付（西暦）/ 和暦（R8.9.1, H30.5.1等）/ スラッシュ区切り対応
func ParseFlexibleDate(rawDate string) (time.Time, error) {
	rawDate = strings.TrimSpace(rawDate)
	if rawDate == "" {
		return time.Time{}, nil
	}

	// 1. 標準西暦フォーマットの試行
	formats := []string{
		"2006-01-02 15:04:05",
		"2006-01-02",
		"2006/01/02",
		"2006/1/2",
		"2006-1-2",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, rawDate); err == nil {
			return t, nil
		}
	}

	// 2. 和暦 (R8.9.1, H30.5.1, S60.1.1 等) の自動変換
	upper := strings.ToUpper(rawDate)
	var gengo string
	var yearBase int

	if strings.HasPrefix(upper, "R") {
		gengo = "R"
		yearBase = 2018 // 令和元年 = 2019年 (2018 + 1)
	} else if strings.HasPrefix(upper, "H") {
		gengo = "H"
		yearBase = 1988 // 平成元年 = 1989年 (1988 + 1)
	} else if strings.HasPrefix(upper, "S") {
		gengo = "S"
		yearBase = 1925 // 昭和元年 = 1926年 (1925 + 1)
	}

	if gengo != "" {
		datePart := strings.TrimPrefix(upper, gengo)
		parts := strings.Split(datePart, ".")
		if len(parts) == 3 {
			y, err1 := strconv.Atoi(parts[0])
			m, err2 := strconv.Atoi(parts[1])
			d, err3 := strconv.Atoi(parts[2])
			if err1 == nil && err2 == nil && err3 == nil {
				year := yearBase + y
				return time.Date(year, time.Month(m), d, 0, 0, 0, 0, time.Local), nil
			}
		}
	}

	return time.Time{}, fmt.Errorf("日付の解読に失敗しました: %s", rawDate)
}

// time.Time 型、文字列（YYYY-MM-DD / RFC3339）、その他の型を受け取り、
// 時分秒を切り落とした time.Time (00:00:00) に整形して返します。
func ParseToDate(val interface{}) time.Time {
	switch v := val.(type) {
	case time.Time:
		return time.Date(v.Year(), v.Month(), v.Day(), 0, 0, 0, 0, time.Local)
	case string:
		if t, err := ParseFlexibleDate(v); err == nil && !t.IsZero() {
			return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
		}
	}
	// 解釈できない場合や空文字の場合は現在日付の0:00を返す
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
}
