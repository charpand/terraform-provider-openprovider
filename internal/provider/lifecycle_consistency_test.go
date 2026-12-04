package provider_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	domainType   = "openprovider_domain"
	nsGroupType  = "openprovider_nsgroup"
	customerType = "openprovider_customer"
	contactType  = "openprovider_contact"
	rcpType      = "openprovider_rcp_ip_whitelist"
)

func domainAPI(extra object) *fakeAPI {
	d := object{
		"id": 1, "status": "ACT", "autorenew": "off", "owner_handle": "XX000001-NL",
		"admin_handle": "XX000001-NL", "tech_handle": "XX000001-NL", "billing_handle": "XX000001-NL",
		"expiration_date": "2027-01-01 00:00:00",
		"domain":          object{"name": "example", "extension": "com"},
	}
	for k, v := range extra {
		d[k] = v
	}
	return &fakeAPI{objects: map[string]object{"/v1/domains/1": d}}
}

func domainConfig(extra object) object {
	c := object{"domain": "example.com", "owner_handle": "XX000001-NL"}
	for k, v := range extra {
		c[k] = v
	}
	return c
}

// updateImported imports the domain, then plans and applies config.
func updateImported(h *harness, config object) tftypes.Value {
	h.t.Helper()
	return h.apply(h.plan(domainType, h.importState(domainType, "example.com"), config))
}

func nameserverList(names ...string) []any {
	out := []any{}
	for _, n := range names {
		out = append(out, object{"name": n})
	}
	return out
}

func apiNameservers(ip string, names ...string) []any {
	out := []any{}
	for i, n := range names {
		ns := object{"name": n, "seq_nr": i}
		if ip != "" {
			ns["ip"] = ip
		}
		out = append(out, ns)
	}
	return out
}

func TestDomainImportMatchesPlan(t *testing.T) {
	h := newHarness(t, domainAPI(nil))
	state := h.importState(domainType, "example.com")
	h.noChanges(h.plan(domainType, state, domainConfig(nil)))
}

func TestDomainUpdateAddsNameservers(t *testing.T) {
	h := newHarness(t, domainAPI(nil))
	config := domainConfig(object{"nameservers": nameserverList("ns1.example.net", "ns2.example.net")})
	state := updateImported(h, config)
	h.noChanges(h.plan(domainType, h.refresh(domainType, state), config))
}

func TestDomainUpdateRemovesNameservers(t *testing.T) {
	h := newHarness(t, domainAPI(object{"name_servers": apiNameservers("", "ns1.example.net")}))
	prior := h.state(domainType, object{
		"id": "example.com", "domain": "example.com", "owner_handle": "XX000001-NL",
		"on_destroy": "retain", "autorenew": false, "nameservers": nameserverList("ns1.example.net"),
	})
	h.apply(h.plan(domainType, h.refresh(domainType, prior), domainConfig(nil)))
}

func TestDomainNameserversWithAddressesFromTheAPI(t *testing.T) {
	api := domainAPI(object{"name_servers": apiNameservers("192.0.2.1", "ns1.example.net")})
	h := newHarness(t, api)
	prior := h.state(domainType, object{
		"id": "example.com", "domain": "example.com", "owner_handle": "XX000001-NL",
		"on_destroy": "retain", "autorenew": false, "nameservers": nameserverList("ns1.example.net"),
	})
	config := domainConfig(object{"nameservers": nameserverList("ns1.example.net")})
	state := h.refresh(domainType, prior)
	h.noChanges(h.plan(domainType, state, config))
}

func TestDomainImportWithNSGroupThatTheConfigurationLeavesOut(t *testing.T) {
	api := domainAPI(object{"ns_group": "dns-openprovider"})
	h := newHarness(t, api)
	state := h.importState(domainType, "example.com")
	h.noChanges(h.plan(domainType, state, domainConfig(nil)))
	h.apply(h.plan(domainType, state, domainConfig(object{"autorenew": true})))
	if got := api.objects["/v1/domains/1"]["ns_group"]; got != "dns-openprovider" {
		t.Errorf("ns_group at the API: got %v, want it unchanged", got)
	}
}

func TestDomainEmptyNSGroup(t *testing.T) {
	h := newHarness(t, domainAPI(nil))
	config := domainConfig(object{"ns_group": ""})
	state := updateImported(h, config)
	h.noChanges(h.plan(domainType, h.refresh(domainType, state), config))
}

func TestDomainChangesFromNSGroupToNameservers(t *testing.T) {
	api := domainAPI(object{"ns_group": "dns-openprovider"})
	api.onPut = func(d object) {
		if d["name_servers"] != nil {
			delete(d, "ns_group")
		}
	}
	h := newHarness(t, api)
	updateImported(h, domainConfig(object{"nameservers": nameserverList("ns1.example.net")}))
}

func TestDomainUpdateOfDnssecKeysWhileTransferIsInFlight(t *testing.T) {
	h := newHarness(t, domainAPI(object{"status": "REQ"}))
	key := func(public string) []any {
		return []any{object{"algorithm": 13, "flags": 257, "protocol": 3, "public_key": public}}
	}
	prior := h.state(domainType, object{
		"id": "example.com", "domain": "example.com", "owner_handle": "XX000001-NL",
		"on_destroy": "retain", "autorenew": false, "dnssec_keys": key("old"), "is_dnssec_enabled": true,
	})
	h.apply(h.plan(domainType, h.refresh(domainType, prior), domainConfig(object{"dnssec_keys": key("new")})))
}

func TestDomainStatusChangesDuringUpdate(t *testing.T) {
	api := domainAPI(object{"status": "REQ"})
	h := newHarness(t, api)
	p := h.plan(domainType, h.importState(domainType, "example.com"), domainConfig(object{"autorenew": true}))
	// The transfer completes between the plan and the apply.
	api.objects["/v1/domains/1"]["status"] = "ACT"
	api.objects["/v1/domains/1"]["expiration_date"] = "2028-01-01 00:00:00"
	h.apply(p)
}

// A state from before `is_locked`, `comments` and the WHOIS attributes holds
// null for them, and `terraform apply -refresh=false` plans from that state.
func TestDomainUpdateOfOldStateWithoutRefresh(t *testing.T) {
	h := newHarness(t, domainAPI(object{"is_locked": true, "comments": "kept", "is_private_whois_allowed": true}))
	prior := h.state(domainType, object{
		"id": "example.com", "domain": "example.com", "owner_handle": "XX000001-NL",
		"autorenew": false, "status": "ACT",
	})
	h.apply(h.plan(domainType, prior, domainConfig(object{"autorenew": true})))
}

func TestDomainRegistrationWithDnssecKeysDoesNotDisableDnssec(t *testing.T) {
	api := &fakeAPI{objects: map[string]object{}}
	api.onPost = func(_ string, body object) object {
		enabled, sent := body["is_dnssec_enabled"].(bool)
		d := domainAPI(object{
			"dnssec_keys": body["dnssec_keys"], "is_dnssec_enabled": !sent || enabled,
		}).objects["/v1/domains/1"]
		api.objects["/v1/domains/1"] = d
		return d
	}
	h := newHarness(t, api)
	h.apply(h.plan(domainType, h.null(domainType), domainConfig(object{
		"dnssec_keys": []any{object{"algorithm": 13, "flags": 257, "protocol": 3, "public_key": "key"}},
	})))
	if value, sent := api.sent[0]["is_dnssec_enabled"]; sent {
		t.Errorf("is_dnssec_enabled: the configuration leaves it out, but the registration sent %v", value)
	}
}

func nsGroupAPI() *fakeAPI {
	return &fakeAPI{objects: map[string]object{"/v1/dns/nameservers/groups/old-name": {
		"ns_group": "old-name", "name_servers": []any{object{"name": "ns1.example.com", "ip": "192.0.2.1"}},
	}}}
}

func nsGroupConfig(name string) object {
	return object{"name": name, "nameservers": nameserverList("ns1.example.com")}
}

func TestNSGroupImportMatchesPlan(t *testing.T) {
	h := newHarness(t, nsGroupAPI())
	h.noChanges(h.plan(nsGroupType, h.importState(nsGroupType, "old-name"), nsGroupConfig("old-name")))
}

func TestNSGroupRename(t *testing.T) {
	h := newHarness(t, nsGroupAPI())
	state := h.importState(nsGroupType, "old-name")
	h.apply(h.plan(nsGroupType, state, nsGroupConfig("new-name")))
}

func TestNSGroupUpdateOfStateWithoutAllowDeletion(t *testing.T) {
	h := newHarness(t, nsGroupAPI())
	prior := h.state(nsGroupType, object{"id": "old-name", "name": "old-name", "nameservers": nameserverList("ns1.example.com")})
	h.apply(h.plan(nsGroupType, h.refresh(nsGroupType, prior), nsGroupConfig("old-name")))
}

func customerAPI(extra object) *fakeAPI {
	c := object{
		"handle": "XX000001-NL", "email": "a@example.com",
		"phone":   object{"country_code": "+31", "area_code": "20", "subscriber_number": "1234567"},
		"address": object{"street": "Main", "city": "Amsterdam", "country": "NL"},
		"name":    object{"first_name": "A", "last_name": "B"},
	}
	for k, v := range extra {
		c[k] = v
	}
	// `PUT /v1/customers/{handle}` has no `name` and no `company_name`.
	return &fakeAPI{
		objects: map[string]object{"/v1/customers/XX000001-NL": c},
		ignored: map[string]bool{"name": true, "company_name": true},
	}
}

func customerConfig(extra object) object {
	c := object{
		"email":   "a@example.com",
		"phone":   object{"country_code": "+31", "area_code": "20", "number": "1234567"},
		"address": object{"street": "Main", "city": "Amsterdam", "country": "NL"},
		"name":    object{"first_name": "A", "last_name": "B"},
	}
	for k, v := range extra {
		c[k] = v
	}
	return c
}

func TestCustomerImportMatchesPlan(t *testing.T) {
	h := newHarness(t, customerAPI(nil))
	h.noChanges(h.plan(customerType, h.importState(customerType, "XX000001-NL"), customerConfig(nil)))
}

func TestCustomerImportWithLocaleThatTheConfigurationLeavesOut(t *testing.T) {
	h := newHarness(t, customerAPI(object{"locale": "en_GB"}))
	state := h.importState(customerType, "XX000001-NL")
	h.noChanges(h.plan(customerType, state, customerConfig(nil)))
	h.apply(h.plan(customerType, state, customerConfig(object{"email": "b@example.com"})))
}

func TestCustomerRemovesComments(t *testing.T) {
	h := newHarness(t, customerAPI(object{"comments": "old"}))
	state := h.importState(customerType, "XX000001-NL")
	state = h.apply(h.plan(customerType, state, customerConfig(nil)))
	h.noChanges(h.plan(customerType, h.refresh(customerType, state), customerConfig(nil)))
}

func TestCustomerEmptyStrings(t *testing.T) {
	api := customerAPI(nil)
	h := newHarness(t, api)
	config := customerConfig(object{"comments": "", "company_name": "", "locale": ""})
	state := h.apply(h.plan(customerType, h.importState(customerType, "XX000001-NL"), config))
	h.noChanges(h.plan(customerType, h.refresh(customerType, state), config))
}

func contactAPI() *fakeAPI {
	return &fakeAPI{objects: map[string]object{"/v1/contacts/7": {
		"id": 7, "username": "user", "email": "a@example.com", "role": "tech",
		"comments": "old", "company_name": "Old", "vat": "NL1",
		"name":               object{"first_name": "A", "last_name": "B"},
		"is_active":          true,
		"rcp_client_ip_list": object{"allow": []any{"192.0.2.1"}},
	}}}
}

func TestContactImportMatchesPlan(t *testing.T) {
	h := newHarness(t, contactAPI())
	h.noChanges(h.plan(contactType, h.importState(contactType, "7"), object{"username": "user"}))
}

func TestContactEmptyStringsRemoveValues(t *testing.T) {
	h := newHarness(t, contactAPI())
	config := object{"username": "user", "comments": "", "company_name": "", "vat": ""}
	state := h.apply(h.plan(contactType, h.importState(contactType, "7"), config))
	h.noChanges(h.plan(contactType, h.refresh(contactType, state), config))
}

func TestRCPIPWhitelistImportAndUpdateMatchPlan(t *testing.T) {
	h := newHarness(t, contactAPI())
	state := h.importState(rcpType, "7")
	h.noChanges(h.plan(rcpType, state, object{"contact_id": 7, "allow": []any{"192.0.2.1"}}))
	h.apply(h.plan(rcpType, state, object{"contact_id": 7, "allow": []any{"192.0.2.2"}}))
}

func TestDomainEmptyNSGroupRemovesTheGroup(t *testing.T) {
	api := domainAPI(object{"ns_group": "dns-openprovider"})
	h := newHarness(t, api)
	updateImported(h, domainConfig(object{"ns_group": ""}))
	if got := api.objects["/v1/domains/1"]["ns_group"]; got != "" {
		t.Errorf("ns_group at the API: got %v, want it removed", got)
	}
}

func TestCustomerChangesCompanyName(t *testing.T) {
	t.Skip("open: PUT /v1/customers/{handle} has no company_name or name in the API spec; the fix needs a decision")
	h := newHarness(t, customerAPI(object{"company_name": "Old"}))
	state := h.importState(customerType, "XX000001-NL")
	h.apply(h.plan(customerType, state, customerConfig(object{"company_name": "New"})))
}
