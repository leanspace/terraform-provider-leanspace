package routes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/leanspace/terraform-provider-leanspace/provider"
)

func TestRoutePassMappings(t *testing.T) {
	const destination = "e4ed0627-1af6-4c22-bf93-857c643a8b3c"
	const gateway = "c1381285-19fd-4586-b62b-19f812fb9411"
	first := map[string]any{"destination_asset_id": destination, "gateway_asset_id": gateway}
	second := map[string]any{"destination_asset_id": gateway, "gateway_asset_id": destination}
	for _, tc := range []struct {
		name     string
		mappings []any
		wantSize int
	}{
		{"reordered", []any{first, second}, 2},
		{"duplicate", []any{first, first}, 1},
		{"removed", []any{}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := schema.TestResourceDataRaw(t, routeSchema, map[string]any{
				"name":          "Terraform Route",
				"definition":    []any{map[string]any{"log_level": "INFO"}},
				"pass_mappings": tc.mappings,
			})
			raw := map[string]any{}
			for key := range routeSchema {
				raw[key] = data.Get(key)
			}
			route := Route{}
			if err := route.FromMap(raw); err != nil {
				t.Fatal(err)
			}
			body, err := json.Marshal(route)
			if err != nil {
				t.Fatal(err)
			}
			payload := struct {
				Mappings []PassMapping `json:"passMappings"`
			}{}
			if err := json.Unmarshal(body, &payload); err != nil {
				t.Fatal(err)
			}
			if payload.Mappings == nil || len(payload.Mappings) != tc.wantSize {
				t.Fatalf("expected %d mappings, got %#v", tc.wantSize, payload.Mappings)
			}
			slices.Reverse(payload.Mappings)
			response := Route{PassMappings: payload.Mappings}
			if err := data.Set("pass_mappings", response.ToMap()["pass_mappings"]); err != nil {
				t.Fatal(err)
			}
			if got := data.Get("pass_mappings").(*schema.Set); !got.Equal(raw["pass_mappings"].(*schema.Set)) {
				t.Fatalf("unexpected state: %v", got.List())
			}
		})
	}
}

func TestRouteAssetFilters(t *testing.T) {
	destinations := []string{"e4ed0627-1af6-4c22-bf93-857c643a8b3c", "cc681485-55fa-4216-b37d-3368bd86dbfa"}
	gateways := []string{"c1381285-19fd-4586-b62b-19f812fb9411", "443173c5-ecb7-484d-9320-41d74aa537c9"}
	data := schema.TestResourceDataRaw(t, RouteDataType.FilterSchema, map[string]any{
		"destination_asset_ids": []any{destinations[0], destinations[1]},
		"gateway_asset_ids":     []any{gateways[0], gateways[1]},
	})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if !slices.Equal(query["destinationAssetIds"], destinations) || !slices.Equal(query["gatewayAssetIds"], gateways) {
			t.Errorf("unexpected route filters: %v", query)
		}
		w.Write([]byte(`{"content":[]}`))
	}))
	defer server.Close()
	client := provider.GenericClient[Route, *Route]{
		Client: &provider.Client{HostURL: server.URL, HTTPClient: server.Client()},
		Path:   RouteDataType.Path,
	}
	_, err := client.GetAll(map[string]any{
		"destination_asset_ids": data.Get("destination_asset_ids"),
		"gateway_asset_ids":     data.Get("gateway_asset_ids"),
	})
	if err != nil {
		t.Fatal(err)
	}
}
