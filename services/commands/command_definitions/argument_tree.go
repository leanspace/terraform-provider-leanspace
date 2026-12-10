package command_definitions

import (
	"fmt"
	"math"
	"slices"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/leanspace/terraform-provider-leanspace/helper"
	"github.com/leanspace/terraform-provider-leanspace/helper/general_objects"
	"github.com/leanspace/terraform-provider-leanspace/provider"
)

func block(fields map[string]any, key string) map[string]any {
	list, _ := fields[key].([]any)
	if len(list) == 0 {
		return nil
	}
	entry, _ := list[0].(map[string]any)
	return entry
}

func (a *ArgumentTree) FromMap(m map[string]any) error {
	a.ID = m["id"].(string)
	a.Name = m["name"].(string)
	a.Description, _ = m["description"].(string)
	a.Identifier = m["identifier"].(string)
	a.ArgumentTreeType = m["argument_tree_type"].(string)
	if children, ok := m["leafs"].(*schema.Set); ok {
		var err error
		a.Leafs, err = helper.ParseFromMaps[ArgumentTree](children.List())
		if err != nil {
			return err
		}
	}
	if attributes := block(m, "attributes"); attributes != nil {
		a.Attributes = new(general_objects.DefinitionAttribute[any])
		if err := a.Attributes.FromMap(attributes); err != nil {
			return err
		}
		// SDKv2 represents scalar defaults as strings, including the empty unset value.
		if raw, ok := a.Attributes.DefaultValue.(string); ok {
			if raw == "" && a.Attributes.Type != "TEXT" {
				a.Attributes.DefaultValue = nil
			} else {
				value, err := scalarValue(a.Attributes.Type, raw)
				if err != nil {
					return fmt.Errorf("argument %q default_value: %w", a.Name, err)
				}
				a.Attributes.DefaultValue = value
			}
		}
	}
	if e := block(m, "encoding"); e != nil {
		l := block(e, "length") // Required by the schema.
		length := EncodingLength{
			Type:               l["type"].(string),
			Unit:               l["unit"].(string),
			Value:              l["value"].(int),
			ArgumentIdentifier: l["argument_identifier"].(string),
		}
		a.Encoding = &ArgumentEncoding{DataType: e["data_type"].(string), Length: length}
	}
	if c := block(m, "applicable_when"); c != nil {
		condition := &ApplicableWhen{ArgumentIdentifier: c["argument_identifier"].(string)}
		for _, v := range c["values"].([]any) {
			condition.Values = append(condition.Values, v.(string))
		}
		a.ApplicableWhen = condition
	}
	return nil
}

func (a *ArgumentTree) ToMap() map[string]any {
	m := map[string]any{"id": a.ID, "name": a.Name, "description": a.Description, "identifier": a.Identifier, "argument_tree_type": a.ArgumentTreeType}
	if len(a.Leafs) > 0 {
		m["leafs"] = helper.ParseToMaps(a.Leafs)
	}
	if a.Attributes != nil {
		m["attributes"] = []any{a.Attributes.ToMap()}
	}
	if a.Encoding != nil {
		l := a.Encoding.Length
		length := map[string]any{"type": l.Type, "unit": l.Unit}
		if l.Type == "PLAIN" {
			length["value"] = l.Value
		} else {
			length["argument_identifier"] = l.ArgumentIdentifier
		}
		m["encoding"] = []any{map[string]any{"data_type": a.Encoding.DataType, "length": []any{length}}}
	}
	if c := a.ApplicableWhen; c != nil {
		values := make([]string, len(c.Values))
		for i, v := range c.Values {
			values[i] = fmt.Sprint(v)
		}
		m["applicable_when"] = []any{map[string]any{"argument_identifier": c.ArgumentIdentifier, "values": values}}
	}
	return m
}

// Conditions may reference a leaf anywhere in the tree, including a later sibling.
func (cmd *CommandDefinition) PreMarshallProcess() error {
	types := map[string]string{}
	var conditions []*ApplicableWhen
	var collect func([]ArgumentTree)
	collect = func(nodes []ArgumentTree) {
		for _, a := range nodes {
			if a.Attributes != nil && a.Identifier != "" {
				types[a.Identifier] = a.Attributes.Type
			}
			if a.ApplicableWhen != nil {
				conditions = append(conditions, a.ApplicableWhen)
			}
			collect(a.Leafs)
		}
	}
	collect(cmd.ArgumentTree)
	for _, c := range conditions {
		if err := c.encodeValues(types[c.ArgumentIdentifier]); err != nil {
			return err
		}
	}
	return nil
}

func (c *ApplicableWhen) encodeValues(kind string) error {
	for i, v := range c.Values {
		value, err := scalarValue(kind, fmt.Sprint(v))
		if err != nil {
			return fmt.Errorf("applicable_when for %q: %w", c.ArgumentIdentifier, err)
		}
		c.Values[i] = value
	}
	return nil
}

func scalarValue(kind, raw string) (any, error) {
	switch kind {
	case "NUMERIC":
		number, err := strconv.ParseFloat(raw, 64)
		if math.IsInf(number, 0) || math.IsNaN(number) {
			return nil, fmt.Errorf("invalid NUMERIC value %q", raw)
		}
		return number, err
	case "ENUM":
		return strconv.ParseInt(raw, 10, 32)
	case "BOOLEAN":
		return strconv.ParseBool(raw)
	default:
		return raw, nil
	}
}

// Terraform stores condition values as strings. Keep the configured spelling
// when the API returns the same typed value (for example, "2.0" as 2).
func (cmd *CommandDefinition) PostReadProcess(_ *provider.Client, fetched any) error {
	preserveConditionSpellings(cmd.ArgumentTree, fetched.(*CommandDefinition).ArgumentTree)
	return nil
}

func preserveConditionSpellings(configured, fetched []ArgumentTree) {
	for _, remote := range fetched {
		index := slices.IndexFunc(configured, func(local ArgumentTree) bool {
			if local.ID != "" {
				return local.ID == remote.ID
			}
			return local.Name == remote.Name && local.Identifier == remote.Identifier && local.ArgumentTreeType == remote.ArgumentTreeType
		})
		if index < 0 {
			continue
		}
		local := configured[index]
		remote.ApplicableWhen.preserveSpellings(local.ApplicableWhen)
		preserveConditionSpellings(local.Leafs, remote.Leafs)
	}
}

func (actual *ApplicableWhen) preserveSpellings(configured *ApplicableWhen) {
	if actual == nil || configured == nil || actual.ArgumentIdentifier != configured.ArgumentIdentifier {
		return
	}
	for i := range min(len(actual.Values), len(configured.Values)) {
		raw := configured.Values[i].(string)
		received := actual.Values[i]
		kind := "TEXT"
		switch received.(type) {
		case float64:
			kind = "NUMERIC"
		case bool:
			kind = "BOOLEAN"
		}
		value, err := scalarValue(kind, raw)
		if err == nil && fmt.Sprint(value) == fmt.Sprint(received) {
			actual.Values[i] = raw
		}
	}
}
