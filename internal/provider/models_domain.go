// Package provider implements the Terraform provider for OpenProvider.
package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// DomainModel represents the Terraform state model for a domain.
// This is separate from the API model and uses Terraform framework types.
type DomainModel struct {
	ID                    types.String `tfsdk:"id"`
	Domain                types.String `tfsdk:"domain"`
	AuthCode              types.String `tfsdk:"auth_code"`
	AuthCodeWO            types.String `tfsdk:"auth_code_wo"`
	AuthCodeVersion       types.Int64  `tfsdk:"auth_code_wo_version"`
	Status                types.String `tfsdk:"status"`
	Autorenew             types.Bool   `tfsdk:"autorenew"`
	OnDestroy             types.String `tfsdk:"on_destroy"`
	OwnerHandle           types.String `tfsdk:"owner_handle"`
	AdminHandle           types.String `tfsdk:"admin_handle"`
	TechHandle            types.String `tfsdk:"tech_handle"`
	BillingHandle         types.String `tfsdk:"billing_handle"`
	Period                types.Int64  `tfsdk:"period"`
	MaxCost               types.Int64  `tfsdk:"max_cost"`
	Currency              types.String `tfsdk:"currency"`
	Cost                  types.Int64  `tfsdk:"cost"`
	NSGroup               types.String `tfsdk:"ns_group"`
	DnssecKeys            types.List   `tfsdk:"dnssec_keys"`
	IsDnssecEnabled       types.Bool   `tfsdk:"is_dnssec_enabled"`
	IsLocked              types.Bool   `tfsdk:"is_locked"`
	IsPrivateWhoisEnabled types.Bool   `tfsdk:"is_private_whois_enabled"`
	IsPrivateWhoisAllowed types.Bool   `tfsdk:"is_private_whois_allowed"`
	Comments              types.String `tfsdk:"comments"`
	Nameservers           types.List   `tfsdk:"nameservers"`
	AdditionalData        types.Map    `tfsdk:"additional_data"`
	ExpirationDate        types.String `tfsdk:"expiration_date"`
}

// DomainDataSourceModel is the state of the domain data source. It is apart
// from DomainModel because a struct must hold a field for every attribute of
// the schema it is decoded against, and no other field.
type DomainDataSourceModel struct {
	ID            types.String `tfsdk:"id"`
	Domain        types.String `tfsdk:"domain"`
	Status        types.String `tfsdk:"status"`
	Autorenew     types.Bool   `tfsdk:"autorenew"`
	OwnerHandle   types.String `tfsdk:"owner_handle"`
	AdminHandle   types.String `tfsdk:"admin_handle"`
	TechHandle    types.String `tfsdk:"tech_handle"`
	BillingHandle types.String `tfsdk:"billing_handle"`
	Period        types.Int64  `tfsdk:"period"`
}

// NameserverModel represents a nameserver of a domain in Terraform state.
type NameserverModel struct {
	Name types.String `tfsdk:"name"`
	IP   types.String `tfsdk:"ip"`
	IP6  types.String `tfsdk:"ip6"`
}

// DnssecKeyModel represents a DNSSEC key in Terraform state.
type DnssecKeyModel struct {
	Algorithm types.Int64  `tfsdk:"algorithm"`
	Flags     types.Int64  `tfsdk:"flags"`
	Protocol  types.Int64  `tfsdk:"protocol"`
	PublicKey types.String `tfsdk:"public_key"`
}

// DomainCheckModel describes the data source data model for a domain
// availability check.
type DomainCheckModel struct {
	ID        types.String `tfsdk:"id"`
	Domain    types.String `tfsdk:"domain"`
	Status    types.String `tfsdk:"status"`
	Available types.Bool   `tfsdk:"available"`
	IsPremium types.Bool   `tfsdk:"is_premium"`
	Reason    types.String `tfsdk:"reason"`
}

// DomainsModel describes the data source data model for a domain listing.
type DomainsModel struct {
	ID       types.String        `tfsdk:"id"`
	FullName types.String        `tfsdk:"full_name"`
	Domains  []DomainsEntryModel `tfsdk:"domains"`
}

// DomainsEntryModel is one domain in a listing.
type DomainsEntryModel struct {
	ID             types.Int64  `tfsdk:"id"`
	Domain         types.String `tfsdk:"domain"`
	Status         types.String `tfsdk:"status"`
	OwnerHandle    types.String `tfsdk:"owner_handle"`
	NSGroup        types.String `tfsdk:"ns_group"`
	Autorenew      types.Bool   `tfsdk:"autorenew"`
	ExpirationDate types.String `tfsdk:"expiration_date"`
	CanRenew       types.Bool   `tfsdk:"can_renew"`
}
