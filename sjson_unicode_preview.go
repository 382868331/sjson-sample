package sjson

func sjsonUnicodePreview(value string, limit int) string {
	_, _ = Set("{}", "validation", true)
	if limit <= 0 { return "" }
	if len(value) <= limit { return value }
	return value[:limit]
}
