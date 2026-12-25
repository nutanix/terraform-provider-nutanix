package networking_test

import (
	"context"
	"errors"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	conns "github.com/terraform-providers/terraform-provider-nutanix/nutanix"
	v3 "github.com/terraform-providers/terraform-provider-nutanix/nutanix/sdks/v3/prism"
	"github.com/terraform-providers/terraform-provider-nutanix/nutanix/services/networking"
	"github.com/terraform-providers/terraform-provider-nutanix/utils"
)

// fakeSubnetService returns a fixed subnet and records the update request.
// UpdateSubnet fails so that the update stops before it polls for the task.
type fakeSubnetService struct {
	v3.Service
	ipConfig *v3.IPConfig
	update   *v3.SubnetIntentInput
}

func (f *fakeSubnetService) GetSubnet(string) (*v3.SubnetIntentResponse, error) {
	return &v3.SubnetIntentResponse{
		Metadata: &v3.Metadata{},
		Spec:     &v3.Subnet{Resources: &v3.SubnetResources{IPConfig: f.ipConfig}},
	}, nil
}

func (f *fakeSubnetService) UpdateSubnet(_ string, body *v3.SubnetIntentInput) (*v3.SubnetIntentResponse, error) {
	f.update = body
	return nil, errors.New("stop after recording the request")
}

func updateSubnetIPConfig(t *testing.T, existing *v3.IPConfig, changes map[string]interface{}) *v3.IPConfig {
	t.Helper()

	r := networking.ResourceNutanixSubnet()
	d := schema.TestResourceDataRaw(t, r.Schema, changes)
	d.SetId("subnet-uuid")

	fake := &fakeSubnetService{ipConfig: existing}
	r.UpdateContext(context.Background(), d, &conns.Client{API: &v3.Client{V3: fake}})

	if fake.update == nil {
		t.Fatal("UpdateSubnet was not called")
	}
	return fake.update.Spec.Resources.IPConfig
}

// Prism Central leaves out dhcp_options and dhcp_server_address when they are not set.
func ipConfigWithoutDHCP() *v3.IPConfig {
	return &v3.IPConfig{
		SubnetIP: utils.StringPtr("192.0.2.0"),
		PoolList: []*v3.IPPool{{Range: utils.StringPtr("192.0.2.16 192.0.2.20")}},
	}
}

func TestNutanixSubnetUpdate_addDNSServers(t *testing.T) {
	got := updateSubnetIPConfig(t, ipConfigWithoutDHCP(), map[string]interface{}{
		"dhcp_domain_name_server_list": []interface{}{"198.51.100.53", "198.51.100.54"},
	})

	servers := utils.StringValueSlice(got.DHCPOptions.DomainNameServerList)
	if len(servers) != 2 || servers[0] != "198.51.100.53" || servers[1] != "198.51.100.54" {
		t.Errorf("unexpected DNS servers: %v", servers)
	}
	if len(got.PoolList) != 1 {
		t.Errorf("existing IP pool was not kept: %v", got.PoolList)
	}
}

func TestNutanixSubnetUpdate_addDomainSearchList(t *testing.T) {
	got := updateSubnetIPConfig(t, ipConfigWithoutDHCP(), map[string]interface{}{
		"dhcp_domain_search_list": []interface{}{"example.com"},
	})

	if list := utils.StringValueSlice(got.DHCPOptions.DomainSearchList); len(list) != 1 || list[0] != "example.com" {
		t.Errorf("unexpected domain search list: %v", list)
	}
}

func TestNutanixSubnetUpdate_addDHCPOptions(t *testing.T) {
	got := updateSubnetIPConfig(t, ipConfigWithoutDHCP(), map[string]interface{}{
		"dhcp_options": map[string]interface{}{"domain_name": "example.com"},
	})

	if name := utils.StringValue(got.DHCPOptions.DomainName); name != "example.com" {
		t.Errorf("unexpected domain name: %q", name)
	}
}

func TestNutanixSubnetUpdate_addDHCPServerPort(t *testing.T) {
	got := updateSubnetIPConfig(t, ipConfigWithoutDHCP(), map[string]interface{}{
		"dhcp_server_address_port": 67,
	})

	if port := utils.Int64Value(got.DHCPServerAddress.Port); port != 67 {
		t.Errorf("unexpected DHCP server port: %d", port)
	}
}

func TestNutanixSubnetUpdate_keepsExistingDHCPOptions(t *testing.T) {
	existing := ipConfigWithoutDHCP()
	existing.DHCPOptions = &v3.DHCPOptions{DomainName: utils.StringPtr("example.com")}

	got := updateSubnetIPConfig(t, existing, map[string]interface{}{
		"dhcp_domain_name_server_list": []interface{}{"198.51.100.53"},
	})

	if name := utils.StringValue(got.DHCPOptions.DomainName); name != "example.com" {
		t.Errorf("existing domain name was not kept: %q", name)
	}
	if servers := got.DHCPOptions.DomainNameServerList; len(servers) != 1 {
		t.Errorf("unexpected DNS servers: %v", utils.StringValueSlice(servers))
	}
}

func TestNutanixSubnetUpdate_unrelatedChangeLeavesDHCPUnset(t *testing.T) {
	got := updateSubnetIPConfig(t, ipConfigWithoutDHCP(), map[string]interface{}{
		"description": "updated",
	})

	if got.DHCPOptions != nil {
		t.Errorf("DHCP options were added by an unrelated change: %+v", got.DHCPOptions)
	}
}
