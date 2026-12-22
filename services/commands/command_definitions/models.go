package command_definitions

import "github.com/leanspace/terraform-provider-leanspace/helper/general_objects"

type CommandDefinition struct {
	ID                          string                       `json:"id"`
	NodeId                      string                       `json:"nodeId"`
	Name                        string                       `json:"name"`
	Description                 string                       `json:"description,omitempty"`
	Identifier                  string                       `json:"identifier,omitempty"`
	Encoding                    *CommandEncoding             `json:"encoding,omitempty"`
	PreTransmissionVerification *PreTransmissionVerification `json:"preTransmissionVerification,omitempty"`
	ArgumentTree                []ArgumentTree               `json:"argumentTree,omitempty"`
	Metadata                    []Metadata[any]              `json:"metadata,omitempty"`
	Arguments                   []Argument[any]              `json:"arguments,omitempty"`
	CreatedAt                   string                       `json:"createdAt"`
	CreatedBy                   string                       `json:"createdBy"`
	LastModifiedAt              string                       `json:"lastModifiedAt"`
	LastModifiedBy              string                       `json:"lastModifiedBy"`
}

func (cmdDefinition *CommandDefinition) GetID() string { return cmdDefinition.ID }

type CommandEncoding struct {
	Endianness string `json:"endianness"`
}

type PreTransmissionVerification struct {
	DefaultEnabled bool               `json:"defaultEnabled"`
	Rules          []VerificationRule `json:"rules"`
}

type VerificationRule struct {
	ID                 string  `json:"id,omitempty"`
	MetricID           string  `json:"metricId"`
	ComparisonOperator string  `json:"comparisonOperator"`
	ComparisonValue    float64 `json:"comparisonValue"`
}

type ArgumentTree struct {
	ID               string                                    `json:"id,omitempty"`
	Name             string                                    `json:"name"`
	Identifier       string                                    `json:"identifier,omitempty"`
	Description      string                                    `json:"description,omitempty"`
	ArgumentTreeType string                                    `json:"argumentTreeType"`
	Leafs            []ArgumentTree                            `json:"leafs,omitempty"`
	Attributes       *general_objects.DefinitionAttribute[any] `json:"attributes,omitempty"`
	ApplicableWhen   *ApplicableWhen                           `json:"applicableWhen,omitempty"`
	Encoding         *ArgumentEncoding                         `json:"encoding,omitempty"`
}

type ApplicableWhen struct {
	ArgumentIdentifier string `json:"argumentIdentifier"`
	Values             []any  `json:"values"`
}

type ArgumentEncoding struct {
	DataType string         `json:"dataType"`
	Length   EncodingLength `json:"length"`
}

type EncodingLength struct {
	Type               string `json:"type"`
	Unit               string `json:"unit"`
	Value              int    `json:"value,omitempty"`
	ArgumentIdentifier string `json:"argumentIdentifier,omitempty"`
}

type Metadata[T any] struct {
	ID          string                            `json:"id"`
	Name        string                            `json:"name"`
	Description string                            `json:"description,omitempty"`
	Attributes  general_objects.ValueAttribute[T] `json:"attributes"`
}

type Argument[T any] struct {
	ID          string                                 `json:"id"`
	Name        string                                 `json:"name"`
	Identifier  string                                 `json:"identifier"`
	Description string                                 `json:"description,omitempty"`
	Attributes  general_objects.DefinitionAttribute[T] `json:"attributes"`
}
