package textio

// StripUTF8BOM strips an initial UTF-8 BOM if present.
func StripUTF8BOM(b []byte) []byte {
	const bom = "ï»¿"
	if len(b) >= 3 && string(b[:3]) == bom {
		return b[3:]
	}
	return b
}
