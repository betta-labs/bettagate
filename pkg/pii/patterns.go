package pii

import (
	"regexp"
	"strings"
	"unicode"
)

type EntityType string

const (
	EntityPhone      EntityType = "PHONE"
	EntityEmail      EntityType = "EMAIL"
	EntityIDCard     EntityType = "IDCARD"
	EntityBankCard   EntityType = "BANKCARD"
	EntityUSCC       EntityType = "USCC"
	EntitySSN        EntityType = "SSN"
	EntityPassport   EntityType = "PASSPORT"
	EntityIP         EntityType = "IP"
	EntityAPIKey     EntityType = "APIKEY"
	EntityJWT        EntityType = "JWT"
	EntityPrivateKey EntityType = "PRIVATEKEY"
)

type Rule struct {
	Type      EntityType
	Pattern   *regexp.Regexp
	Validator func(matched string) bool
}

// ValidateIDCard18 validates Chinese 18-digit ID card checksum using ISO 7064:1983.MOD 11-2.
func ValidateIDCard18(id string) bool {
	id = strings.TrimSpace(id)
	if len(id) != 18 {
		return false
	}
	weights := [17]int{7, 9, 10, 5, 8, 4, 2, 1, 6, 3, 7, 9, 10, 5, 8, 4, 2}
	checkMap := [11]byte{'1', '0', 'X', '9', '8', '7', '6', '5', '4', '3', '2'}

	sum := 0
	for i := 0; i < 17; i++ {
		if id[i] < '0' || id[i] > '9' {
			return false
		}
		sum += int(id[i]-'0') * weights[i]
	}
	mod := sum % 11
	expectedCheck := checkMap[mod]
	actualCheck := id[17]
	if actualCheck >= 'a' && actualCheck <= 'z' {
		actualCheck -= 32
	}
	return actualCheck == expectedCheck
}

// ValidateLuhn validates credit / debit card numbers using the Luhn mod 10 algorithm.
func ValidateLuhn(number string) bool {
	var digits []int
	for _, ch := range number {
		if unicode.IsDigit(ch) {
			digits = append(digits, int(ch-'0'))
		} else if ch != ' ' && ch != '-' {
			return false
		}
	}
	if len(digits) < 13 || len(digits) > 19 {
		return false
	}

	sum := 0
	alt := false
	for i := len(digits) - 1; i >= 0; i-- {
		n := digits[i]
		if alt {
			n *= 2
			if n > 9 {
				n -= 9
			}
		}
		sum += n
		alt = !alt
	}
	return sum%10 == 0
}

// ValidateUSCC validates Chinese Unified Social Credit Code (GB 32100-2015).
func ValidateUSCC(code string) bool {
	code = strings.TrimSpace(strings.ToUpper(code))
	if len(code) != 18 {
		return false
	}
	const chars = "0123456789ABCDEFGHJKLMNPQRTUWXY"
	charMap := make(map[rune]int, len(chars))
	for idx, r := range chars {
		charMap[r] = idx
	}

	weights := [17]int{1, 3, 9, 27, 19, 26, 16, 17, 20, 29, 25, 13, 8, 24, 10, 30, 28}
	sum := 0
	for i := 0; i < 17; i++ {
		r := rune(code[i])
		val, ok := charMap[r]
		if !ok {
			return false
		}
		sum += val * weights[i]
	}
	checkVal := (31 - (sum % 31)) % 31
	expectedChar := rune(chars[checkVal])
	return rune(code[17]) == expectedChar
}

// ValidateSSN validates US Social Security Number rules.
func ValidateSSN(ssn string) bool {
	ssn = strings.TrimSpace(ssn)
	parts := strings.Split(ssn, "-")
	if len(parts) != 3 {
		return false
	}
	area, group, serial := parts[0], parts[1], parts[2]
	if len(area) != 3 || len(group) != 2 || len(serial) != 4 {
		return false
	}
	if area == "000" || area == "666" || (area[0] == '9') {
		return false
	}
	if group == "00" || serial == "0000" {
		return false
	}
	return true
}

var DefaultRules = []Rule{
	// 1. Private Keys header
	{
		Type:    EntityPrivateKey,
		Pattern: regexp.MustCompile(`-----BEGIN (?:RSA |EC |DSA |OPENSSH )?PRIVATE KEY-----[\s\S]*?-----END (?:RSA |EC |DSA |OPENSSH )?PRIVATE KEY-----`),
	},
	// 2. JWT Tokens (header.payload.signature)
	{
		Type:    EntityJWT,
		Pattern: regexp.MustCompile(`\beyJ[a-zA-Z0-9_-]{10,}\.eyJ[a-zA-Z0-9_-]{10,}\.[a-zA-Z0-9_-]{10,}\b`),
	},
	// 3. Cloud & Provider API Keys (OpenAI, Anthropic, AWS, GitHub, Generic sk-)
	{
		Type:    EntityAPIKey,
		Pattern: regexp.MustCompile(`(?i)\b(?:sk-[a-zA-Z0-9_-]{20,}|sk-ant-[a-zA-Z0-9_-]{20,}|AKIA[0-9A-Z]{16}|ghp_[a-zA-Z0-9]{36}|github_pat_[a-zA-Z0-9_]{50,})\b`),
	},
	// 4. Chinese 18-digit ID card numbers with ISO 7064 validation
	{
		Type:      EntityIDCard,
		Pattern:   regexp.MustCompile(`\b[1-9]\d{5}(?:18|19|20)\d{2}(?:0[1-9]|1[0-2])(?:0[1-9]|[12]\d|3[01])\d{3}[\dXx]\b`),
		Validator: ValidateIDCard18,
	},
	// 5. Chinese Unified Social Credit Code (USCC)
	{
		Type:      EntityUSCC,
		Pattern:   regexp.MustCompile(`\b[1-9ANY][1-9]\d{6}[0-9A-HJ-NP-RT-UW-Y]{10}\b`),
		Validator: ValidateUSCC,
	},
	// 6. Bank & Credit card numbers (Luhn checked)
	{
		Type:      EntityBankCard,
		Pattern:   regexp.MustCompile(`\b(?:4[0-9]{12}(?:[0-9]{3})?|5[1-5][0-9]{14}|6(?:011|5[0-9][0-9])[0-9]{12}|3[47][0-9]{13}|62\d{14,17})\b`),
		Validator: ValidateLuhn,
	},
	// 7. Chinese Mobile Phones & International E.164
	{
		Type:    EntityPhone,
		Pattern: regexp.MustCompile(`(?:\+?86)?1[3-9]\d{9}\b|\b\+[1-9]\d{1,14}\b`),
	},
	// 8. RFC 5322 Email
	{
		Type:    EntityEmail,
		Pattern: regexp.MustCompile(`(?i)\b[A-Z0-9._%+-]+@[A-Z0-9.-]+\.[A-Z]{2,}\b`),
	},
	// 9. US Social Security Numbers (SSN)
	{
		Type:      EntitySSN,
		Pattern:   regexp.MustCompile(`\b\d{3}-\d{2}-\d{4}\b`),
		Validator: ValidateSSN,
	},
	// 10. Passports (Standard alphanumeric format)
	{
		Type:    EntityPassport,
		Pattern: regexp.MustCompile(`\b[A-Z][0-9]{7,8}\b|\bE[0-9]{8}\b|\bG[0-9]{8}\b`),
	},
	// 11. IPv4 and IPv6 addresses
	{
		Type:    EntityIP,
		Pattern: regexp.MustCompile(`\b(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\b|\b(?:[0-9a-fA-F]{1,4}:){7}[0-9a-fA-F]{1,4}\b`),
	},
}
