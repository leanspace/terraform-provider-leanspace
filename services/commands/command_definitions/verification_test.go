package command_definitions

import (
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

const metricID = "00000000-0000-0000-0000-000000000002"

func verificationConfig(rules ...any) map[string]any {
	config := map[string]any{"name": "Packet", "node_id": "00000000-0000-0000-0000-000000000001"}
	if rules != nil {
		config["pre_transmission_verification"] = []any{map[string]any{"rules": rules}}
	}
	return config
}

func rule(operator string, value float64) map[string]any {
	return map[string]any{"metric_id": metricID, "comparison_operator": operator, "comparison_value": value}
}

func TestVerificationValidation(t *testing.T) {
	resource := &schema.Resource{Schema: commandDefinitionSchema}
	valid := rule("EQUAL_TO", 0)
	invalidMetric := rule("EQUAL_TO", 0)
	invalidMetric["metric_id"] = "bad"
	for name, rules := range map[string][]any{
		"empty":             {},
		"too many":          {valid, valid, valid, valid, valid, valid},
		"invalid metric":    {invalidMetric},
		"invalid operator":  {rule("GT", 1)},
		"missing threshold": {map[string]any{"metric_id": metricID, "comparison_operator": "EQUAL_TO"}},
	} {
		t.Run(name, func(t *testing.T) {
			if !resource.Validate(terraform.NewResourceConfigRaw(verificationConfig(rules...))).HasError() {
				t.Fatal("expected validation error")
			}
		})
	}
	if diags := resource.Validate(terraform.NewResourceConfigRaw(verificationConfig(valid, valid, valid, valid, valid))); diags.HasError() {
		t.Fatal(diags)
	}
}

func TestVerificationRoundTrip(t *testing.T) {
	upper, lower := rule("LESSER_THAN", 42.5), rule("GREATER_THAN_OR_EQUAL_TO", 0)
	config := verificationConfig(upper, lower)
	data := schema.TestResourceDataRaw(t, commandDefinitionSchema, config)
	fields := map[string]any{}
	for key := range commandDefinitionSchema {
		fields[key] = data.Get(key)
	}
	var cmd CommandDefinition
	if err := cmd.FromMap(fields); err != nil {
		t.Fatal(err)
	}
	expected := &PreTransmissionVerification{
		DefaultEnabled: true,
		Rules: []VerificationRule{
			{MetricID: metricID, ComparisonOperator: "LESSER_THAN", ComparisonValue: 42.5},
			{MetricID: metricID, ComparisonOperator: "GREATER_THAN_OR_EQUAL_TO", ComparisonValue: 0},
		},
	}
	if !reflect.DeepEqual(cmd.PreTransmissionVerification, expected) {
		t.Fatalf("unexpected verification: %+v", cmd.PreTransmissionVerification)
	}

	cmd.PreTransmissionVerification.Rules[0].ID = "first"
	cmd.PreTransmissionVerification.Rules[1].ID = "second"
	data.SetId("cmd")
	if err := data.Set("pre_transmission_verification", cmd.ToMap()["pre_transmission_verification"]); err != nil {
		t.Fatal(err)
	}
	if data.Get("pre_transmission_verification.0.rules.0.id") != "first" || data.Get("pre_transmission_verification.0.rules.1.id") != "second" {
		t.Fatal("expected generated rule IDs in evaluation order")
	}

	resource := &schema.Resource{Schema: commandDefinitionSchema}
	disabled := verificationConfig(upper, lower)
	block(disabled, "pre_transmission_verification")["default_enabled"] = false
	for name, cfg := range map[string]map[string]any{
		"unchanged": config,
		"disabled":  disabled,
		"reordered": verificationConfig(lower, upper),
		"removed":   verificationConfig(),
	} {
		diff, err := resource.Diff(t.Context(), data.State(), terraform.NewResourceConfigRaw(cfg), nil)
		if err != nil {
			t.Fatal(err)
		}
		if diff.Empty() != (name == "unchanged") || diff.RequiresNew() {
			t.Errorf("%s: unexpected plan: %v", name, diff)
		}
	}
}
