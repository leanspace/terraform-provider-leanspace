package command_definitions

import (
	"fmt"
	"math"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/leanspace/terraform-provider-leanspace/helper"
	"github.com/leanspace/terraform-provider-leanspace/helper/general_objects"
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
	a.ID, _ = m["id"].(string)
	a.Name = m["name"].(string)
	a.Identifier = m["identifier"].(string)
	a.ArgumentTreeType = m["argument_tree_type"].(string)
	if children, ok := m["leafs"].(*schema.Set); ok {
		var err error
		a.Leafs, err = helper.ParseFromMaps[ArgumentTree](children.List())
		if err != nil {
			return err
		}
	}
	if (len(a.Leafs) > 0) != (a.ArgumentTreeType == "NODE") {
		return fmt.Errorf("argument %q: only NODE entries may have leafs and each NODE needs at least one child", a.Name)
	}
	attributes := block(m, "attributes")
	if (attributes != nil) != (a.ArgumentTreeType == "LEAF") {
		return fmt.Errorf("argument %q: attributes are required exclusively on LEAF entries", a.Name)
	}
	if attributes != nil {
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
		if a.ArgumentTreeType != "LEAF" {
			return fmt.Errorf("argument %q: encoding requires a LEAF", a.Name)
		}
		l := block(e, "length")
		if l == nil {
			return fmt.Errorf("argument %q: encoding requires length", a.Name)
		}
		length := EncodingLength{
			Type:               l["type"].(string),
			Unit:               l["unit"].(string),
			Value:              l["value"].(int),
			ArgumentIdentifier: l["argument_identifier"].(string),
		}
		if (length.Type == "PLAIN") != (length.Value > 0) || (length.Type == "REFERENCE") != (length.ArgumentIdentifier != "") {
			return fmt.Errorf("argument %q: PLAIN length requires only value, REFERENCE length requires only argument_identifier", a.Name)
		}
		a.Encoding = &ArgumentEncoding{DataType: e["data_type"].(string), Length: length}
	}
	if c := block(m, "applicable_when"); c != nil {
		condition := &ApplicableWhen{ArgumentIdentifier: c["argument_identifier"].(string)}
		for _, v := range c["values"].([]any) {
			condition.Values = append(condition.Values, general_objects.ValueAttribute[any]{Value: v.(string)})
		}
		a.ApplicableWhen = condition
	}
	return nil
}

func (a *ArgumentTree) ToMap() map[string]any {
	m := map[string]any{"id": a.ID, "name": a.Name, "identifier": a.Identifier, "argument_tree_type": a.ArgumentTreeType}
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
			values[i] = fmt.Sprint(v.Value)
		}
		m["applicable_when"] = []any{map[string]any{"argument_identifier": c.ArgumentIdentifier, "values": values}}
	}
	return m
}

// Conditions may reference a leaf anywhere in the tree, including a later sibling.
func resolveConditionValues(tree []ArgumentTree) error {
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
	collect(tree)
	for _, c := range conditions {
		kind := types[c.ArgumentIdentifier]
		if kind == "" || kind == "ARRAY" {
			return fmt.Errorf("applicable_when requires an identifier of a scalar leaf, got %q", c.ArgumentIdentifier)
		}
		for i := range c.Values {
			v := &c.Values[i]
			raw := v.Value.(string)

			value, err := scalarValue(kind, raw)
			v.Value = value
			if err != nil {
				return fmt.Errorf("applicable_when for %q: %w", c.ArgumentIdentifier, err)
			}
			v.Type = kind
		}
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
