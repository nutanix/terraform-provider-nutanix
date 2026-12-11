package vmmv2

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

const (
	ngtCapabilitiesKey = "capabilities"
	// ngtCapabilitiesDeprecatedKey is the misspelled attribute name kept for backward compatibility.
	// TODO: remove in the next major release.
	ngtCapabilitiesDeprecatedKey  = "capablities"
	ngtCapabilitiesDeprecationMsg = "`capablities` is deprecated due to a typo and will be removed in a future major release, use `capabilities` instead."
)

// ngtCapabilitiesConfigKey returns the capabilities attribute name used in the configuration:
// the deprecated misspelled one when the user still sets it, otherwise the correct one.
func ngtCapabilitiesConfigKey(d *schema.ResourceData) string {
	raw := d.GetRawConfig()
	if !raw.IsNull() && raw.IsKnown() && !raw.GetAttr(ngtCapabilitiesDeprecatedKey).IsNull() {
		return ngtCapabilitiesDeprecatedKey
	}
	return ngtCapabilitiesKey
}

// setNgtCapabilities sets both the capabilities attribute and its deprecated misspelled alias.
func setNgtCapabilities(d *schema.ResourceData, capabilities []string) error {
	if err := d.Set(ngtCapabilitiesKey, capabilities); err != nil {
		return err
	}
	return d.Set(ngtCapabilitiesDeprecatedKey, capabilities)
}
