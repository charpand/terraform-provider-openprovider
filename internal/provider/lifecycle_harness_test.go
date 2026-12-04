package provider_test

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/charpand/terraform-provider-openprovider/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// The harness in this file drives the provider through the plugin protocol,
// as Terraform does, and holds the result of an apply against the plan, as
// Terraform does. The API behind it is an `httptest` server in this process,
// so no test reaches OpenProvider.

type object = map[string]any

// fakeAPI is an API that holds one JSON object for each path. A GET reads it,
// and a PUT merges the fields of the request into it, except the fields that
// `ignored` names.
type fakeAPI struct {
	mu      sync.Mutex
	objects map[string]object
	ignored map[string]bool
	sent    []object
	// onPut changes an object after a PUT, as the registry or the API does.
	onPut func(object)
	// onPost makes the object of a POST, and gives the data of the answer.
	onPost func(path string, body object) object
}

func (f *fakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	answer := func(data any) {
		_ = json.NewEncoder(w).Encode(object{"code": 0, "data": data})
	}

	var body object
	if r.Method == http.MethodPost || r.Method == http.MethodPut {
		_ = json.NewDecoder(r.Body).Decode(&body)
	}

	switch {
	case r.URL.Path == "/v1/auth/login":
		answer(object{"token": "test"})
	case r.Method == http.MethodGet && r.URL.Path == "/v1/domains":
		results := []object{}
		if d, ok := f.objects["/v1/domains/1"]; ok && r.URL.Query().Get("is_deleted") != "true" {
			results = append(results, d)
		}
		answer(object{"results": results, "total": len(results)})
	case r.Method == http.MethodPost:
		f.sent = append(f.sent, body)
		answer(f.onPost(r.URL.Path, body))
	case r.Method == http.MethodGet && f.objects[r.URL.Path] != nil:
		answer(f.objects[r.URL.Path])
	case r.Method == http.MethodPut && f.objects[r.URL.Path] != nil:
		f.sent = append(f.sent, body)
		stored := f.objects[r.URL.Path]
		for k, v := range body {
			if !f.ignored[k] {
				stored[k] = v
			}
		}
		if f.onPut != nil {
			f.onPut(stored)
		}
		// A renamed nameserver group answers at its new name.
		if name, ok := stored["ns_group"].(string); ok && strings.Contains(r.URL.Path, "/groups/") {
			delete(f.objects, r.URL.Path)
			f.objects["/v1/dns/nameservers/groups/"+name] = stored
		}
		answer(stored)
	default:
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"code":404,"desc":"not found"}`))
	}
}

type harness struct {
	t       *testing.T
	server  tfprotov6.ProviderServer
	schemas map[string]*tfprotov6.Schema
}

func newHarness(t *testing.T, api *fakeAPI) *harness {
	t.Helper()
	ctx := context.Background()
	httpServer := httptest.NewServer(api)
	t.Cleanup(httpServer.Close)

	server, err := providerserver.NewProtocol6WithError(provider.New("test")())()
	if err != nil {
		t.Fatal(err)
	}
	schemas, err := server.GetProviderSchema(ctx, &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	h := &harness{t: t, server: server, schemas: schemas.ResourceSchemas}

	providerType := schemas.Provider.ValueType()
	resp, err := server.ConfigureProvider(ctx, &tfprotov6.ConfigureProviderRequest{
		Config: h.dynamic(providerType, toValue(t, providerType, object{
			"username": "test", "password": "test", "base_url": httpServer.URL,
		})),
	})
	if err != nil {
		t.Fatal(err)
	}
	h.check("configure", resp.Diagnostics)
	return h
}

func (h *harness) check(step string, diags []*tfprotov6.Diagnostic) {
	h.t.Helper()
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			h.t.Fatalf("%s: %s: %s", step, d.Summary, d.Detail)
		}
	}
}

func (h *harness) dynamic(typ tftypes.Type, v tftypes.Value) *tfprotov6.DynamicValue {
	h.t.Helper()
	d, err := tfprotov6.NewDynamicValue(typ, v)
	if err != nil {
		h.t.Fatal(err)
	}
	return &d
}

func (h *harness) value(typ tftypes.Type, d *tfprotov6.DynamicValue) tftypes.Value {
	h.t.Helper()
	v, err := d.Unmarshal(typ)
	if err != nil {
		h.t.Fatal(err)
	}
	return v
}

// state gives the state of a resource with the attributes in attrs, and null
// for every other attribute.
func (h *harness) state(resourceType string, attrs object) tftypes.Value {
	h.t.Helper()
	return toValue(h.t, h.schemas[resourceType].ValueType(), attrs)
}

func (h *harness) null(resourceType string) tftypes.Value {
	return tftypes.NewValue(h.schemas[resourceType].ValueType(), nil)
}

// refresh reads the resource, as the refresh before a plan does.
func (h *harness) refresh(resourceType string, state tftypes.Value) tftypes.Value {
	h.t.Helper()
	typ := h.schemas[resourceType].ValueType()
	resp, err := h.server.ReadResource(context.Background(), &tfprotov6.ReadResourceRequest{
		TypeName: resourceType, CurrentState: h.dynamic(typ, state),
	})
	if err != nil {
		h.t.Fatal(err)
	}
	h.check("read", resp.Diagnostics)
	return h.value(typ, resp.NewState)
}

// importState imports a resource and reads it, as `terraform import` does.
func (h *harness) importState(resourceType, id string) tftypes.Value {
	h.t.Helper()
	typ := h.schemas[resourceType].ValueType()
	resp, err := h.server.ImportResourceState(context.Background(), &tfprotov6.ImportResourceStateRequest{
		TypeName: resourceType, ID: id,
	})
	if err != nil {
		h.t.Fatal(err)
	}
	h.check("import", resp.Diagnostics)
	return h.refresh(resourceType, h.value(typ, resp.ImportedResources[0].State))
}

type plan struct {
	resourceType           string
	prior, config, planned tftypes.Value
	replace                []*tftypes.AttributePath
}

func (h *harness) plan(resourceType string, prior tftypes.Value, config object) plan {
	h.t.Helper()
	schema := h.schemas[resourceType]
	typ := schema.ValueType()
	configValue := h.state(resourceType, config)
	proposed := proposedBlock(h.t, schema.Block, prior, configValue)
	resp, err := h.server.PlanResourceChange(context.Background(), &tfprotov6.PlanResourceChangeRequest{
		TypeName:         resourceType,
		PriorState:       h.dynamic(typ, prior),
		ProposedNewState: h.dynamic(typ, proposed),
		Config:           h.dynamic(typ, configValue),
	})
	if err != nil {
		h.t.Fatal(err)
	}
	h.check("plan", resp.Diagnostics)
	return plan{resourceType, prior, configValue, h.value(typ, resp.PlannedState), resp.RequiresReplace}
}

// noChanges fails the test if the plan changes the resource.
func (h *harness) noChanges(p plan) {
	h.t.Helper()
	if !p.planned.Equal(p.prior) {
		diffs, _ := p.prior.Diff(p.planned)
		h.t.Errorf("%s: expected no changes, got %v", p.resourceType, diffs)
	}
}

// apply applies a plan, and fails the test if Terraform would refuse the
// result.
func (h *harness) apply(p plan) tftypes.Value {
	h.t.Helper()
	typ := h.schemas[p.resourceType].ValueType()
	resp, err := h.server.ApplyResourceChange(context.Background(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName:     p.resourceType,
		PriorState:   h.dynamic(typ, p.prior),
		PlannedState: h.dynamic(typ, p.planned),
		Config:       h.dynamic(typ, p.config),
	})
	if err != nil {
		h.t.Fatal(err)
	}
	h.check("apply", resp.Diagnostics)
	result := h.value(typ, resp.NewState)
	if !result.IsFullyKnown() {
		h.t.Fatalf("Provider returned invalid result object after apply: %s", result)
	}
	if problems := inconsistencies("", p.planned, result); len(problems) > 0 {
		h.t.Fatalf("Provider produced inconsistent result after apply:\n  %s", strings.Join(problems, "\n  "))
	}
	return result
}

// inconsistencies lists where a result differs from a known planned value.
func inconsistencies(at string, planned, result tftypes.Value) []string {
	if !planned.IsKnown() || planned.Equal(result) {
		return nil
	}
	differ := []string{fmt.Sprintf("%s: was %s, but now %s", at, planned, result)}
	if planned.IsNull() || result.IsNull() {
		return differ
	}
	var p, r map[string]tftypes.Value
	if planned.As(&p) == nil && result.As(&r) == nil {
		var out []string
		for k := range p {
			out = append(out, inconsistencies(at+"."+k, p[k], r[k])...)
		}
		return out
	}
	var pl, rl []tftypes.Value
	if planned.As(&pl) == nil && result.As(&rl) == nil && len(pl) == len(rl) {
		var out []string
		for i := range pl {
			out = append(out, inconsistencies(fmt.Sprintf("%s[%d]", at, i), pl[i], rl[i])...)
		}
		return out
	}
	return differ
}

// proposedBlock gives the proposed new state that Terraform sends with a plan
// request: the configuration, with the prior value for each computed
// attribute that the configuration leaves out.
func proposedBlock(t *testing.T, block *tfprotov6.SchemaBlock, prior, config tftypes.Value) tftypes.Value {
	t.Helper()
	if config.IsNull() || !config.IsKnown() {
		return config
	}
	configAttrs := attributesOf(t, config)
	priorAttrs := attributesOf(t, prior)
	out := map[string]tftypes.Value{}
	for k, v := range configAttrs {
		out[k] = v
	}
	proposeAttributes(t, block.Attributes, priorAttrs, configAttrs, out)
	for _, nested := range block.BlockTypes {
		name := nested.TypeName
		if p, ok := priorAttrs[name]; ok {
			out[name] = proposedBlock(t, nested.Block, p, configAttrs[name])
		}
	}
	return tftypes.NewValue(config.Type(), out)
}

func proposeAttributes(t *testing.T, attrs []*tfprotov6.SchemaAttribute, prior, config, out map[string]tftypes.Value) {
	t.Helper()
	for _, a := range attrs {
		c := config[a.Name]
		p, hasPrior := prior[a.Name]
		switch {
		case a.WriteOnly:
			out[a.Name] = tftypes.NewValue(c.Type(), nil)
		case c.IsNull() && a.Computed && hasPrior:
			out[a.Name] = p
		case a.NestedType != nil && !c.IsNull() && c.IsKnown() && a.NestedType.Nesting == tfprotov6.SchemaObjectNestingModeSingle:
			out[a.Name] = proposedObject(t, a.NestedType, p, c)
		case a.NestedType != nil && !c.IsNull() && c.IsKnown() && a.NestedType.Nesting == tfprotov6.SchemaObjectNestingModeList:
			var configList, priorList []tftypes.Value
			if err := c.As(&configList); err != nil {
				t.Fatal(err)
			}
			if hasPrior && !p.IsNull() {
				if err := p.As(&priorList); err != nil {
					t.Fatal(err)
				}
			}
			items := make([]tftypes.Value, len(configList))
			for i, item := range configList {
				before := tftypes.NewValue(item.Type(), nil)
				if i < len(priorList) {
					before = priorList[i]
				}
				items[i] = proposedObject(t, a.NestedType, before, item)
			}
			out[a.Name] = tftypes.NewValue(c.Type(), items)
		}
	}
}

func proposedObject(t *testing.T, schema *tfprotov6.SchemaObject, prior, config tftypes.Value) tftypes.Value {
	t.Helper()
	configAttrs := attributesOf(t, config)
	out := map[string]tftypes.Value{}
	for k, v := range configAttrs {
		out[k] = v
	}
	proposeAttributes(t, schema.Attributes, attributesOf(t, prior), configAttrs, out)
	return tftypes.NewValue(config.Type(), out)
}

func attributesOf(t *testing.T, v tftypes.Value) map[string]tftypes.Value {
	t.Helper()
	out := map[string]tftypes.Value{}
	if v.Type() == nil || v.IsNull() || !v.IsKnown() {
		return out
	}
	if err := v.As(&out); err != nil {
		t.Fatal(err)
	}
	return out
}

// toValue converts plain Go data to a value of a type. An object takes null
// for each attribute that the data leaves out.
func toValue(t *testing.T, typ tftypes.Type, data any) tftypes.Value {
	t.Helper()
	if data == nil {
		return tftypes.NewValue(typ, nil)
	}
	switch typed := typ.(type) {
	case tftypes.Object:
		in := data.(object)
		for k := range in {
			if _, ok := typed.AttributeTypes[k]; !ok {
				t.Fatalf("no attribute %q", k)
			}
		}
		out := map[string]tftypes.Value{}
		for k, at := range typed.AttributeTypes {
			out[k] = toValue(t, at, in[k])
		}
		return tftypes.NewValue(typ, out)
	case tftypes.List:
		return tftypes.NewValue(typ, toValues(t, typed.ElementType, data.([]any)))
	case tftypes.Set:
		return tftypes.NewValue(typ, toValues(t, typed.ElementType, data.([]any)))
	}
	if n, ok := data.(int); ok {
		return tftypes.NewValue(typ, big.NewFloat(float64(n)))
	}
	return tftypes.NewValue(typ, data)
}

func toValues(t *testing.T, typ tftypes.Type, data []any) []tftypes.Value {
	t.Helper()
	out := make([]tftypes.Value, len(data))
	for i, d := range data {
		out[i] = toValue(t, typ, d)
	}
	return out
}
