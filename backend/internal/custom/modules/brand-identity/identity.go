// Package brandidentity owns downstream site presentation defaults.
// Protocol names, plugin compatibility identifiers and upstream attribution are
// deliberately not rewritten.
package brandidentity

import "strings"

const DefaultSiteName = "DaiGua"
const DefaultSiteLogo = "/custom/brand-identity/logo.svg"

func SiteName(value string) string {
	name := strings.TrimSpace(value)
	if name == "" || strings.EqualFold(name, "Sub2API") {
		return DefaultSiteName
	}
	return name
}

// SettingValue is a narrow display-configuration adapter, not a settings store.
func SettingValue(key, value string) string {
	if key == "site_name" {
		return SiteName(value)
	}
	if key == "site_logo" {
		logo := strings.TrimSpace(value)
		if logo == "" || logo == "/logo.svg" {
			return DefaultSiteLogo
		}
		return logo
	}
	return value
}
