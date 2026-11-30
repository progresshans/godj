package output

import (
	"context"
	"math"
	"slices"
	"time"

	"github.com/progresshans/godj/api/openapi"
	"github.com/progresshans/godj/calendar"
	"github.com/progresshans/godj/clock"
	"github.com/progresshans/godj/decimal"
	"github.com/progresshans/godj/duration"
	"github.com/progresshans/godj/serializers"
)

func String() Shape[string] {
	return Shape[string]{node: &node{schema: openapi.String()}, project: func(value string) (serializers.Projection, error) {
		return serializers.ValueProjection(serializers.String(value)), nil
	}}
}

// StringChoices owns a nonempty, distinct string domain shared by projection
// and OpenAPI. An invalid value fails before any response is published.
func StringChoices(values ...string) Shape[string] {
	values = slices.Clone(values)
	schema, err := openapi.EnumStrings(values...)
	return Shape[string]{node: &node{schema: schema, err: err}, project: func(value string) (serializers.Projection, error) {
		if !slices.Contains(values, value) {
			return serializers.Projection{}, invalidValue("string", "output is outside the declared choices")
		}
		return serializers.ValueProjection(serializers.String(value)), nil
	}}
}

func Boolean() Shape[bool] {
	return Shape[bool]{node: &node{schema: openapi.Boolean()}, project: func(value bool) (serializers.Projection, error) {
		return serializers.ValueProjection(serializers.Boolean(value)), nil
	}}
}

func Int64() Shape[int64] { return Int64Range(math.MinInt64, math.MaxInt64) }

// Float emits finite binary64 JSON numbers. Model NaN and Infinity remain
// valid ORM values but fail this JSON output boundary before publication.
func Float() Shape[float64] {
	return Shape[float64]{node: &node{schema: openapi.Float()}, project: func(value float64) (serializers.Projection, error) {
		return serializers.ValueProjection(serializers.Float(value)), nil
	}}
}

// Decimal emits canonical exact strings without applying source-field scale.
func Decimal() Shape[decimal.Decimal] {
	return Shape[decimal.Decimal]{node: &node{schema: openapi.Decimal()}, project: func(value decimal.Decimal) (serializers.Projection, error) {
		return serializers.ValueProjection(serializers.Decimal(value)), nil
	}}
}

func Duration() Shape[duration.Duration] {
	return Shape[duration.Duration]{node: &node{schema: openapi.Duration()}, project: func(value duration.Duration) (serializers.Projection, error) {
		return serializers.ValueProjection(serializers.Duration(value)), nil
	}}
}

func DateTime() Shape[time.Time] {
	return Shape[time.Time]{node: &node{schema: openapi.DateTime()}, project: func(value time.Time) (serializers.Projection, error) {
		return serializers.ValueProjection(serializers.DateTime(value)), nil
	}}
}

func Date() Shape[calendar.Date] {
	return Shape[calendar.Date]{node: &node{schema: openapi.Date()}, project: func(value calendar.Date) (serializers.Projection, error) {
		return serializers.ValueProjection(serializers.Date(value)), nil
	}}
}

func Time() Shape[clock.Time] {
	return Shape[clock.Time]{node: &node{schema: openapi.Time()}, project: func(value clock.Time) (serializers.Projection, error) {
		return serializers.ValueProjection(serializers.Time(value)), nil
	}}
}

func Int64Range(minimum, maximum int64) Shape[int64] {
	schema, err := openapi.IntegerRange(minimum, maximum)
	return Shape[int64]{node: &node{schema: schema, err: err}, project: func(value int64) (serializers.Projection, error) {
		if value < minimum || value > maximum {
			return serializers.Projection{}, invalidValue("integer", "output is outside the declared range")
		}
		return serializers.ValueProjection(serializers.Integer(value)), nil
	}}
}

// Nullable maps nil to JSON null and a present pointer to the original shape.
// It does not omit object fields or change requiredness.
func Nullable[T any](shape Shape[T]) Shape[*T] {
	schema, err := openapi.Nullable(schemaOf(shape.node))
	return Shape[*T]{node: &node{schema: schema, err: err, children: []*node{shape.node}}, project: func(value *T) (serializers.Projection, error) {
		if value == nil {
			return serializers.ValueProjection(serializers.Null()), nil
		}
		return shape.project(*value)
	}}
}

// Array always emits an array, including [] for a nil slice. Bounds are
// inclusive; the response's shared resource limits apply independently.
func Array[T any](items Shape[T], minimum, maximum int) Shape[[]T] {
	schema, err := openapi.ArrayRange(schemaOf(items.node), minimum, maximum)
	return Shape[[]T]{node: &node{schema: schema, err: err, children: []*node{items.node}}, project: func(values []T) (serializers.Projection, error) {
		if len(values) < minimum || len(values) > maximum {
			return serializers.Projection{}, invalidValue("array", "output length is outside the declared range")
		}
		return serializers.ArrayProjection(len(values), func(_ context.Context, index int) (serializers.Projection, error) {
			return items.project(values[index])
		}), nil
	}}
}

// Property connects a declared output member to a typed, pure getter.
// Nil, duplicate and invalid declarations are rejected by New before reads.
type Property[T any] struct {
	name     string
	node     *node
	project  func(T) (serializers.Projection, error)
	required bool
	include  func(T) bool
}

func Field[T, V any](name string, shape Shape[V], get func(T) V) Property[T] {
	property := Property[T]{name: name, node: shape.node, required: true}
	if get != nil && shape.project != nil {
		property.project = func(value T) (serializers.Projection, error) { return shape.project(get(value)) }
	}
	return property
}

// OptionalField emits the property when include returns true. Its getter then
// supplies the value, including explicit null through Nullable. An absent
// property's getter never runs.
func OptionalField[T, V any](name string, shape Shape[V], include func(T) bool, get func(T) V) Property[T] {
	property := Field(name, shape, get)
	property.required, property.include = false, include
	return property
}

// Object emits present fields in declaration order. It owns its property
// slice. During encoding it determines presence, then calls each admitted
// getter once. Creating a declaration invokes no application callbacks.
func Object[T any](properties ...Property[T]) Shape[T] {
	properties = slices.Clone(properties)
	n := &node{children: make([]*node, len(properties))}
	schemas := make([]openapi.Property, len(properties))
	hasOptional := false
	for index, property := range properties {
		n.children[index] = property.node
		schemas[index] = openapi.Property{Name: property.name, Schema: schemaOf(property.node), Required: property.required}
		if !property.required {
			hasOptional = true
			if property.include == nil {
				n.err = configError("optional object field has a nil presence predicate", nil)
			}
		}
		if property.project == nil {
			n.err = configError("object field has a nil getter or invalid shape", nil)
		}
	}
	schema, err := openapi.Object(schemas...)
	n.schema = schema
	if err != nil {
		n.err = err
	}
	return Shape[T]{node: n, project: func(value T) (serializers.Projection, error) {
		read := func(_ context.Context, index int) (string, serializers.Projection, error) {
			property := properties[index]
			child, err := property.project(value)
			return property.name, child, err
		}
		if hasOptional {
			include := func(_ context.Context, index int) bool {
				property := properties[index]
				return property.required || property.include(value)
			}
			return serializers.FilteredObjectProjection(len(properties), include, read), nil
		}
		return serializers.ObjectProjection(len(properties), read), nil
	}}
}

// Named binds a component identity to the same output declaration. Reuse this
// returned shape wherever that component is needed; free references cannot be
// supplied to an unrelated output codec.
func Named[T any](name string, shape Shape[T]) Shape[T] {
	ref, err := openapi.Ref(name)
	return Shape[T]{node: &node{name: name, schema: ref, definition: schemaOf(shape.node), err: err, children: []*node{shape.node}}, project: shape.project}
}

// Model derives both schema and output from the encoder's own immutable spec.
// Existing input choices/defaults/trimming do not become output validation;
// model nullability, lengths, exact values and computed allowlists are retained.
func Model[M any](encoder serializers.ModelEncoder[M]) Shape[M] {
	schema, err := openapi.ModelResponseSchema(encoder.Spec())
	return Shape[M]{node: &node{schema: schema, err: err}, project: func(value M) (serializers.Projection, error) {
		return encoder.Project(value), nil
	}}
}
