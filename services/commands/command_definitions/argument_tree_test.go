package command_definitions

import (
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/leanspace/terraform-provider-leanspace/provider"
)

func TestArgumentTreeRoundTrip(t *testing.T) {
	CommandDataType.Subscribe()
	if err := provider.Provider().InternalValidate(); err != nil {
		t.Fatal(err)
	}
	config := map[string]any{
		"name": "Packet", "node_id": "00000000-0000-0000-0000-000000000001",
		"encoding": []any{map[string]any{"endianness": "LE"}},
		"argument_tree": []any{
			map[string]any{"name": "Group", "argument_tree_type": "NODE", "leafs": []any{
				map[string]any{"name": "Inner", "argument_tree_type": "NODE", "leafs": []any{
					map[string]any{"name": "Body", "argument_tree_type": "NODE", "leafs": []any{
						map[string]any{"name": "Data", "description": "Payload bytes", "argument_tree_type": "LEAF", "attributes": []any{map[string]any{"type": "TEXT"}},
							"applicable_when": []any{map[string]any{"argument_identifier": "size", "values": []any{"2.0"}}},
							"encoding":        []any{map[string]any{"data_type": "TEXT", "length": []any{map[string]any{"type": "REFERENCE", "unit": "BYTES", "argument_identifier": "size"}}}},
						},
					}},
				}},
			}},
			map[string]any{"name": "Size", "identifier": "size", "argument_tree_type": "LEAF", "attributes": []any{map[string]any{"type": "NUMERIC"}},
				"encoding": []any{map[string]any{"data_type": "UINT", "length": []any{map[string]any{"type": "PLAIN", "unit": "BITS", "value": 8}}}},
			},
			map[string]any{"name": "Enabled", "identifier": "enabled", "argument_tree_type": "LEAF", "attributes": []any{map[string]any{"type": "BOOLEAN"}}},
			map[string]any{"name": "Extension", "argument_tree_type": "EMBEDDED",
				"applicable_when": []any{map[string]any{"argument_identifier": "enabled", "values": []any{"TRUE"}}},
			},
		},
	}
	data := schema.TestResourceDataRaw(t, commandDefinitionSchema, config)
	fields := map[string]any{}
	for key := range commandDefinitionSchema {
		fields[key] = data.Get(key)
	}
	var request CommandDefinition
	if err := request.FromMap(fields); err != nil {
		t.Fatal(err)
	}
	var configured CommandDefinition
	if err := configured.FromMap(fields); err != nil {
		t.Fatal(err)
	}
	if err := request.PreMarshallProcess(); err != nil {
		t.Fatal(err)
	}
	if err := request.PreMarshallProcess(); err != nil {
		t.Fatal(err)
	}
	if len(request.ArgumentTree) != 4 {
		t.Fatalf("unexpected tree: %#v", request.ArgumentTree)
	}
	for _, entry := range request.ArgumentTree {
		if entry.Name == "Group" {
			leaf := entry.Leafs[0].Leafs[0].Leafs[0]
			condition := leaf.ApplicableWhen.Values[0]
			if condition != float64(2) || leaf.Encoding.Length.ArgumentIdentifier != "size" {
				t.Fatalf("unexpected leaf: %+v", leaf)
			}
		}
		if entry.Name == "Extension" && entry.ApplicableWhen.Values[0] != true {
			t.Fatalf("condition must contain a primitive boolean: %+v", entry.ApplicableWhen)
		}
	}
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	var response CommandDefinition
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatal(err)
	}
	response.ArgumentTree[0].ID = "server-generated"
	if err := configured.PostReadProcess(nil, &response); err != nil {
		t.Fatal(err)
	}
	for key, value := range response.ToMap() {
		if err := data.Set(key, value); err != nil {
			t.Fatal(err)
		}
	}
	roundTrip := data.Get("argument_tree").(*schema.Set)
	original := fields["argument_tree"].(*schema.Set)
	if original.Difference(roundTrip).Len() != 0 || roundTrip.Len() != original.Len() {
		t.Fatalf("argument tree drift after refresh")
	}
}
