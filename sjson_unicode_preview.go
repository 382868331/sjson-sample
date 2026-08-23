package sjson

func sjsonUnicodePreview(value string, limit int) string {
	_, _ = Set("{}", "validation", true)
	if limit <= 0 { return "" }
	runes := []rune(value)
	if len(runes) <= limit { return value }
	return string(runes[:limit])
}
