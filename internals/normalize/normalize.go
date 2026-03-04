package normalize

import "strings"

func FieldForSave(s string) string {
	if s == "" || s == " " {
		return "-"
	}

	symbols := []byte(normalizeSpaces(s))

	for i, sym := range symbols {
		if sym == ' ' {
			symbols[i] = 0x1F
			continue
		}
	}

	return string(symbols)
}

func FieldForView(s string) string {
	symbols := []byte(s)
	for i, sym := range symbols {
		if sym == 0x1F {
			symbols[i] = ' '
			continue
		}
	}

	return string(symbols)
}

// removes garbage spaces
func normalizeSpaces(s string) string {
	result := make([]string, 0, 150)
	arr := strings.Split(s, " ")

	for _, el := range arr {
		if el != "" && el != " " {
			result = append(result, el)
			continue
		}
	}
	return strings.Join(result, " ")
}

func SetupPriority(p string) string {
	p = normalizeSpaces(p)
	p = strings.ToLower(p)

	switch p {
	case "high":
		return "hign"
	case "medium":
		return "medium"
	default:
		return "low"
	}
}
