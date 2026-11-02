// Package branding is the fixed site identity presentation mount.
package branding

import brandidentity "github.com/Wei-Shaw/sub2api/internal/custom/modules/brand-identity"

const DefaultSiteName = brandidentity.DefaultSiteName

func SiteName(value string) string {
	return brandidentity.SiteName(value)
}

func SettingValue(key, value string) string {
	return brandidentity.SettingValue(key, value)
}
