package utils

import (
	"strconv"
	"strings"
)

func NormalizeName(name string) string {
	// 比較・照合用に法人格表記やスペースを除去・標準化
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

func NormalizeSymbols(symbol string) string {
	// 文字列内の全角記号、スペースを対応する半角記号に標準化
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

func ParseCurrencyString(val string) (float64, error) {
	// 記号やカンマを含む金額文字列を float64 に変換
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
