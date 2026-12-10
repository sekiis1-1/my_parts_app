package utils

import (
	"strconv"
	"strings"
	"time"

	"github.com/cockroachdb/errors"
)

// ==========================================
// 判定・ヘルパー部品（条件の定義）
// ==========================================

// 半角英数字（A-Z, a-z, 0-9）であるかを判定
func isHalfWidthAlphanumeric(r rune) bool {
	return (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
}

// 各種ハイフン・長音類（全角・半角ハイフン、長音など）であるかを判定
func isHyphenOrLongVowel(r rune) bool {
	return r == '－' || r == '―' || r == '‐' || r == 'ー'
}

func isKanaOrKanji(r rune) bool {
	return (r >= 0x3040 && r <= 0x309F) || // ひらがな
		(r >= 0x30A0 && r <= 0x30FF) || // カタカナ
		(r >= 0x4E00 && r <= 0x9FFF) // CJK統合漢字
}

func isAnyHyphenOrLongVowel(r rune) bool {
	return r == '-' || isHyphenOrLongVowel(r)
}

// ==========================================
// 汎用的な変換骨子（ボイラープレートの抽象化）
// ==========================================

// 1. 【骨子A：単純1文字変換】文字列の各文字を1文字ずつ変換して組み立てる汎用関数
func mapRunes(s string, transform func(r rune) rune) string {
	var result strings.Builder
	result.Grow(len(s))
	for _, r := range s {
		result.WriteRune(transform(r))
	}
	return result.String()
}

// 2. 【骨子B：文脈依存変換】直前の文字などのコンテキストを考慮して変換する汎用関数
func mapRunesWithContext(s string, shouldTransform func(current, prev rune) bool, replacement rune) string {
	var result strings.Builder
	result.Grow(len(s))

	runes := []rune(s)
	for i, r := range runes {
		// 文頭（i == 0）ではなく、変換条件に合致する場合
		if i > 0 && shouldTransform(r, runes[i-1]) {
			result.WriteRune(replacement)
		} else {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// --- 英数字の半角化（骨子Aを利用） ---
func ToHalfWidthAlphanumeric(s string) string {
	return mapRunes(s, func(r rune) rune {
		if r >= 0xFF10 && r <= 0xFF5A {
			return r - 0xFEE0
		}
		return r
	})
}

// --- 一般的なテキスト用ハイフン正規化（骨子Bを利用：条件なしで常に置換） ---
func NormalizeHyphens(s string) string {
	return mapRunesWithContext(s, func(current, prev rune) bool {
		return isHyphenOrLongVowel(current)
	}, '-')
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

// TrimStrings 複数の文字列ポインタを受け取り、前後の全角・半角スペースを一括で除去します
func TrimStrings(targets ...*string) {
	for _, s := range targets {
		if s != nil {
			*s = strings.Trim(*s, " \t\n\r\u3000")
		}
	}
}

// 記号標準化＋英数字半角化をまとめて行いたい場合の複合関数
func NormalizeText(s string) string {
	// 1. 記号・スペースの標準化
	cleaned := NormalizeSymbols(s)
	// 2. 英数字を半角化し、ハイフン・長音類も半角に統一
	return NormalizeHyphens(ToHalfWidthAlphanumeric(cleaned))
}

// 品名専用の正規化関数（英数字は半角化しつつ、直前が半角英数字の場合のみハイフンを半角化）
// 品名専用の正規化関数
// - 直前が半角英数字: ハイフン・長音類を '-' に統一
// - 直前がひらがな/カタカナ/漢字: ハイフン・長音類を 'ー' に統一
func NormalizeItemName(str string) string {
	cleaned := NormalizeSymbols(str)
	halfAlpha := ToHalfWidthAlphanumeric(cleaned)

	runes := []rune(halfAlpha)
	var result strings.Builder
	result.Grow(len(halfAlpha))

	for i, r := range runes {
		if i > 0 && isAnyHyphenOrLongVowel(r) {
			prev := runes[i-1]
			if isHalfWidthAlphanumeric(prev) {
				result.WriteRune('-')
				continue
			}
			if isKanaOrKanji(prev) {
				result.WriteRune('ー')
				continue
			}
		}
		result.WriteRune(r)
	}

	return result.String()
}

// 削除したいキーワードのスライスから、高速な strings.NewReplacer を動的に生成するヘルパー
func createEmptyReplacer(keywords []string) *strings.Replacer {
	args := make([]string, len(keywords)*2)
	for i, kw := range keywords {
		args[i*2] = kw   // 検索対象
		args[i*2+1] = "" // 置き換え文字（空文字）
	}
	return strings.NewReplacer(args...)
}

// 法人格表記の正規化
func NormalizeCompanyName(name string) string {
	companyKeywords := []string{
		"株式会社", "（株）", "(株)",
		"有限会社", "（有）", "(有)",
		"合同会社", "（合）", "(合)",
		"　", " ",
	}
	// Replacerを一発生成して適用
	r := createEmptyReplacer(companyKeywords)
	return strings.ToLower(r.Replace(name))
}

// 金額文字列のクレンジング
func ParseCurrencyString(val string) (float64, error) {
	currencyKeywords := []string{
		"¥", "￥", ",", "　", " ", "\t",
	}
	r := createEmptyReplacer(currencyKeywords)
	cleaned := strings.TrimSpace(r.Replace(val))

	if cleaned == "" {
		return 0, nil
	}

	return strconv.ParseFloat(cleaned, 64)
}

// DefaultIfEmpty 文字列が空（空白のみを含む）の場合にデフォルト値を返します
func DefaultIfEmpty(val, defaultVal string) string {
	if strings.TrimSpace(val) == "" {
		return defaultVal
	}
	return val
}

// ParsePositiveID 文字列から1以上の整数IDをパースして返します
func ParsePositiveID(raw string) (int, error) {
	id, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0, errors.Wrapf(err, "有効なIDを指定してください: %s", raw)
	}
	if id <= 0 {
		return 0, errors.Errorf("有効なIDを指定してください: %s", raw)
	}
	return id, nil
}

// ==========================================
// 日付関連の関数
// ==========================================

// 標準日付（西暦）/ 和暦（R8.9.1, H30.5.1等）/ スラッシュ区切り対応
func ParseFlexibleDate(rawDate string) (time.Time, error) {
	rawDate = strings.TrimSpace(rawDate)
	if rawDate == "" {
		return time.Time{}, nil
	}

	// 1. 標準西暦フォーマットの試行
	formats := []string{
		time.RFC3339Nano, // 例: 2026-11-25T07:05:15.557Z / 2026-11-25T16:05:15.557+09:00
		time.RFC3339,     // 例: 2026-11-25T07:05:15Z
		"2006-01-02T15:04:05.999999999",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02",
		"2006/01/02 15:04:05",
		"2006/01/02",
		"2006/1/2",
		"2006-1-2",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, rawDate); err == nil {
			if t.Year() <= 0 {
				return time.Time{}, errors.Errorf("無効な年が指定されました: %s", rawDate)
			}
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

	return time.Time{}, errors.Errorf("日付の解読に失敗しました: %s", rawDate)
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

// SanitizePhone 電話番号の全角・半角混在や余計な記号を正規化します
func SanitizePhone(phone string) string {
	cleaned := NormalizeSymbols(phone)
	half := ToHalfWidthAlphanumeric(cleaned)
	// ハイフン類を半角ハイフンに統一
	return NormalizeHyphens(half)
}

// SanitizeEmail メールアドレスの前後空白を除去し、小文字に正規化します
func SanitizeEmail(email string) string {
	cleaned := NormalizeSymbols(email)
	return strings.ToLower(strings.TrimSpace(cleaned))
}
