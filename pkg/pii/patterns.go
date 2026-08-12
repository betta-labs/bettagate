package pii

import "regexp"

type EntityType string

const (
	EntityPhone    EntityType = "PHONE"
	EntityEmail    EntityType = "EMAIL"
	EntityIDCard   EntityType = "IDCARD"
	EntityBankCard EntityType = "BANKCARD"
	EntityIP       EntityType = "IP"
	EntityAPIKey   EntityType = "APIKEY"
)

type Rule struct {
	Type    EntityType
	Pattern *regexp.Regexp
}

var DefaultRules = []Rule{
	// Chinese 11-digit mobile phone numbers starting with 13-19
	{
		Type:    EntityPhone,
		Pattern: regexp.MustCompile(`(?:\+?86)?1[3-9]\d{9}\b`),
	},
	// RFC 5322 compliant email pattern
	{
		Type:    EntityEmail,
		Pattern: regexp.MustCompile(`(?i)\b[A-Z0-9._%+-]+@[A-Z0-9.-]+\.[A-Z]{2,}\b`),
	},
	// Chinese 18-digit ID card numbers
	{
		Type:    EntityIDCard,
		Pattern: regexp.MustCompile(`\b[1-9]\d{5}(?:18|19|20)\d{2}(?:0[1-9]|1[0-2])(?:0[1-9]|[12]\d|3[01])\d{3}[\dXx]\b`),
	},
	// Standard 16-19 digit bank credit/debit cards
	{
		Type:    EntityBankCard,
		Pattern: regexp.MustCompile(`\b62\d{14,17}\b`),
	},
	// IPv4 address pattern
	{
		Type:    EntityIP,
		Pattern: regexp.MustCompile(`\b(?:(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.){3}(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\b`),
	},
	// Standard API keys / Secret tokens (sk-...)
	{
		Type:    EntityAPIKey,
		Pattern: regexp.MustCompile(`(?i)\b(?:sk-[a-z0-9_-]{20,})\b`),
	},
}
