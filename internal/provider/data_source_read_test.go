package provider_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// readDataSource reads a data source through the plugin protocol, as
// Terraform does, and gives the attributes of the result.
func (h *harness) readDataSource(typeName string, config object) map[string]tftypes.Value {
	h.t.Helper()
	ctx := context.Background()
	schemas, err := h.server.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		h.t.Fatal(err)
	}
	typ := schemas.DataSourceSchemas[typeName].ValueType()
	resp, err := h.server.ReadDataSource(ctx, &tfprotov6.ReadDataSourceRequest{
		TypeName: typeName, Config: h.dynamic(typ, toValue(h.t, typ, config)),
	})
	if err != nil {
		h.t.Fatal(err)
	}
	h.check("read "+typeName, resp.Diagnostics)
	return attributesOf(h.t, h.value(typ, resp.State))
}

func wantValues(t *testing.T, got map[string]tftypes.Value, want object) {
	t.Helper()
	for name, data := range want {
		value, ok := got[name]
		if !ok {
			t.Errorf("no attribute %q", name)
			continue
		}
		if expected := toValue(t, value.Type(), data); !value.Equal(expected) {
			t.Errorf("%s: got %s, want %s", name, value, expected)
		}
	}
}

func TestDomainDataSourceRead(t *testing.T) {
	// `status` tells a configuration whether a transfer has completed, so it
	// must be the value of the API.
	for _, status := range []string{"ACT", "REQ"} {
		t.Run(status, func(t *testing.T) {
			h := newHarness(t, &fakeAPI{objects: map[string]object{"/v1/domains/1": {
				"id":             1,
				"domain":         object{"name": "example", "extension": "nl"},
				"status":         status,
				"autorenew":      "on",
				"owner_handle":   "OW000001-NL",
				"admin_handle":   "AD000001-NL",
				"tech_handle":    "TE000001-NL",
				"billing_handle": "BI000001-NL",
			}}})

			got := h.readDataSource("openprovider_domain", object{"domain": "example.nl"})

			wantValues(t, got, object{
				"id":             "example.nl",
				"domain":         "example.nl",
				"status":         status,
				"autorenew":      true,
				"owner_handle":   "OW000001-NL",
				"admin_handle":   "AD000001-NL",
				"tech_handle":    "TE000001-NL",
				"billing_handle": "BI000001-NL",
				"period":         nil,
			})
		})
	}
}

// The tests below read the other data sources that have no test of their read,
// so that a model that does not fit its schema fails the test suite.

func TestCustomerDataSourceRead(t *testing.T) {
	h := newHarness(t, &fakeAPI{objects: map[string]object{"/v1/customers/XX000001-NL": {
		"handle": "XX000001-NL",
		"email":  "test@example.com",
	}}})

	got := h.readDataSource("openprovider_customer", object{"handle": "XX000001-NL"})

	wantValues(t, got, object{"id": "XX000001-NL", "email": "test@example.com"})
}

func TestDNSZoneDataSourceRead(t *testing.T) {
	h := newHarness(t, &fakeAPI{objects: map[string]object{"/v1/dns/zones/example.nl": {
		"name":      "example",
		"extension": "nl",
		"type":      "master",
	}}})

	got := h.readDataSource("openprovider_dns_zone", object{"zone_name": "example.nl"})

	wantValues(t, got, object{"id": "example.nl", "type": "master"})
}

func TestSSLProductDataSourceRead(t *testing.T) {
	h := newHarness(t, &fakeAPI{objects: map[string]object{"/v1/ssl/products/5": {
		"id":   5,
		"name": "Example DV",
	}}})

	got := h.readDataSource("openprovider_ssl_product", object{"product_id": 5})

	wantValues(t, got, object{"id": "5", "name": "Example DV"})
}
