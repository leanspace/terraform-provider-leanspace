package provider

import (
	"io"

	"github.com/leanspace/terraform-provider-leanspace/helper"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type ParseableModel[T any] interface {
	*T
	helper.Parseable
	// A function that returns the ID of a model instance instance.
	GetID() string
}

// into JSON, XML,
type ExtraMarshallModel interface {
	// An optional extra function that is called before the object is marshalled.
	// This can be useful to encode specific fields to an API-compatible format, or to extrapolate optional data.
	// This function is guaranteed to only be called once for the instance of this model.
	PreMarshallProcess() error
}

// into Go objects
type ExtraUnmarshallModel interface {
	// An optional extra function that is called after the object was unmarshalled.
	// This can be useful to decode specific fields from an API-compatible format, or to extrapolate optional data.
	// This function is guaranteed to only be called once for the instance of this model.
	PostUnmarshallProcess() error
}

type PostCreateModel interface {
	// An optional extra function that is called after this instance is created remotely by terraform.
	// Extra requests can be done here, as this method is exclusively called when the resource is created (unlike
	// PostUnmarshallProcess).
	// The parameter is the instance of the model that was created - it can be used to compare the desired result
	// with what was actually created.
	PostCreateProcess(*Client, any) error
}

type PostReadModel interface {
	// An optional extra function that is called after this instance was read remotely by terraform.
	// Extra requests (e.g. extra data fetching) can be done here, as this method is exclusively called after the resource
	// is read, and changes done to this instance will be persisted when saving to the state.
	// The parameter is the instance of the model after being updated. It can be used to compare the desired
	// state with what is currently present.
	PostReadProcess(*Client, any) error
}

type PostUpdateModel interface {
	// An optional extra function that is called after this instance was updated remotely by terraform.
	// Extra requests can be done here, as this method is exclusively called after the resource is updated (unlike
	// PostUnmarshallProcess).
	// The parameter is the instance of the model after being updated. It can be used to compare the desired
	// state with what is currently present.
	PostUpdateProcess(*Client, any) error
}

type PreDeleteModel interface {
	// An optional extra function that is called before this instance was delete remotely by terraform.
	// Extra requests (e.g. detaching linked entity) can be done here to allow for the deletion of the resource,
	// as this method is exclusively called before the resource is deleted..
	PreDeleteProcess(*Client, any) error
}

type PostDeleteModel interface {
	// An optional extra function that is called after this instance was delete remotely by terraform.
	// Extra requests (e.g. a cleanup) can be done here, as this method is exclusively called after the resource
	// is successfuly deleted.
	PostDeleteProcess(*Client) error
}

type CustomEncodingModel interface {
	// An optional extra function that is called when this instance needs to be encoded by terraform
	// for a request (when creating or updating).
	// If this is implemented, it will replace the default body and content types of the request.
	// This can be useful to properly encode multipart data, for instance.
	// The parameters are the JSON encoded representation of the model, and the client used.
	// It must return a reader to the body, the content type, and possibly an error.
	CustomEncoding([]byte, bool) (io.Reader, string, error)
}

type ValidationModel interface {
	// An optional extra function that is called before an instance of this resource is parsed
	// (ie. FromMap is called) for creation / update. This can be used to ensure all values are valid
	// and are coherent, and to avoid having validation and error throwing during FromMap (better
	// isolating resource logic from parsing).
	// The instance this method is called on is empty/irrelevant - all the data is in the map, and will
	// be the same as what FromMap receives.
	// If an error is thrown the action is stopped and the error is displayed to the user.
	Validate(map[string]any) error
}

type GenericClient[T any, PT ParseableModel[T]] struct {
	Client         *Client
	Path           string
	CreatePath     func(PT) string
	ReadPath       func(PT) string
	DeletePath     func(PT) string
	UpdatePath     func(PT) string
	UpdateFunction func(*Client, string, PT) (PT, error)
	CreateFunction func(*Client, PT) (PT, error)
	DeleteFunction func(*Client, string, PT) error
	IsUnique       bool `default:"false"`
}

type DataSourceType[T any, PT ParseableModel[T]] struct {
	// Will be used in the terraform file!
	ResourceIdentifier string
	// The path to which API requests are sent (e.g. "asset-repository/nodes")
	// This path will be used for all requests (GET/POST/PUT/DELETE), except if `CreatePath` is specified.
	Path string
	// Optional. A function that returns the path to which API *creation* requests are sent.
	// This can be useful when the path to create a resource depends on the resource's owner (e.g. "nodes/NODE_ID/properties")
	CreatePath func(PT) string
	// Optional. A function that returns the path to which API reading requests are sent.
	// It receives the resource model so nested paths can use multiple resource fields.
	ReadPath func(PT) string
	// Optional. A function that returns the path to which API delete requests are sent.
	// It receives the resource model so nested paths can use multiple resource fields.
	DeletePath func(PT) string
	// Optional. A function that returns the path to which API update requests are sent.
	// It receives the resource model so nested paths can use multiple resource fields.
	UpdatePath func(PT) string
	// Optional. A function that is called when an update is requested. This can be useful when the update
	// request is different from the default Update request.
	UpdateFunction func(*Client, string, PT) (PT, error)
	// Optional. A function that is called when an update is requested. This can be useful when the update
	// request is different from the default Create request.
	CreateFunction func(*Client, PT) (PT, error)
	// Optional. A function that is called when a delete is requested. This can be useful when the remote
	// API does not expose a delete endpoint: the function can then be a no-op, and destroying the
	// resource will only remove it from the Terraform state.
	DeleteFunction func(*Client, string, PT) error
	// The schema to represent the data
	Schema map[string]*schema.Schema
	// The filters used for this resource's data source. The only allowed fields are primitives and lists of
	// strings. Note that some fields are already declared and don't need to be redefined: ids, query, page, size, sort.
	// A value of nil is treated as an empty map, and only the fields specified previously will be usable.
	FilterSchema map[string]*schema.Schema
	// If the filet endpoint is paginated or not. Defaults to true.
	IsUnique bool `default:"false"`
	// If true, the update flow skips the explicit d.HasChange scan.
	// Terraform still computes the plan diff, but the provider avoids re-checking
	// a potentially huge nested schema during UpdateContext.
	SkipHasChangeCheck bool `default:"false"`
}

func (dataSource DataSourceType[T, PT]) convert(client *Client) GenericClient[T, PT] {
	return GenericClient[T, PT]{
		Client:         client,
		Path:           dataSource.Path,
		CreatePath:     dataSource.CreatePath,
		ReadPath:       dataSource.ReadPath,
		DeletePath:     dataSource.DeletePath,
		UpdatePath:     dataSource.UpdatePath,
		UpdateFunction: dataSource.UpdateFunction,
		CreateFunction: dataSource.CreateFunction,
		DeleteFunction: dataSource.DeleteFunction,
		IsUnique:       dataSource.IsUnique,
	}
}
