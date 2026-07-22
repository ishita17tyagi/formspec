package models

import "encoding/json"

// FormAnnotation is the root object describing how fields on a U.S. tax form
// should be annotated so that a rendering engine can locate, resolve,
// transform, format, and print values into the correct PDF boxes.
type FormAnnotation struct {
	// SchemaVersion is the semantic version of the annotation schema this
	// document conforms to (e.g. "1.0.0").
	SchemaVersion string `json:"schemaVersion"`

	Metadata Metadata `json:"metadata"`

	// Defaults holds reusable rendering defaults applied to fields that do
	// not explicitly override them.
	Defaults *Defaults `json:"defaults,omitempty"`

	Pages []Page `json:"pages"`
}

// Metadata identifies the annotated form. It intentionally excludes audit
// information (author, timestamps); that is owned by the surrounding
// storage/versioning system, not the annotation content.
type Metadata struct {
	// FormId is the canonical form identifier, typically the IRS form number.
	FormId string `json:"formId"`

	FormName string `json:"formName"`

	TaxYear int `json:"taxYear"`

	// Revision identifies the specific published version of the form.
	Revision string `json:"revision"`

	// Description is free-text notes for human maintainers. Ignored by the
	// renderer.
	Description *string `json:"description,omitempty"`
}

// Defaults holds reusable rendering defaults (formatting, fallback) applied
// to fields that do not explicitly override them, avoiding repetition across
// hundreds of fields. Defaults never carry positional, source, or validation
// information — those remain field-specific.
type Defaults struct {
	Formatting *Formatting    `json:"formatting,omitempty"`
	Fallback   *FallbackValue `json:"fallback,omitempty"`
}

// Page represents a single page of the form and the fields located on it.
// Field coordinates are relative to this page only.
type Page struct {
	// PageNumber is the 1-indexed page number within the form.
	PageNumber int `json:"pageNumber"`

	Dimensions Dimensions `json:"dimensions"`

	Fields []Field `json:"fields"`
}

// DimensionUnit is the unit of measurement for a page's dimensions and all
// field bounding boxes on that page.
type DimensionUnit string

const (
	DimensionUnitPoint      DimensionUnit = "pt"
	DimensionUnitInch       DimensionUnit = "in"
	DimensionUnitMillimeter DimensionUnit = "mm"
)

// Dimensions describes the physical size of a page, used to validate and
// interpret field coordinates.
type Dimensions struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`

	// Unit defaults to DimensionUnitPoint ("pt") when omitted.
	Unit *DimensionUnit `json:"unit,omitempty"`
}

// FieldType enumerates the kinds of content a field can render. Currency is
// not a field type; a currency value is a NUMBER field with currency
// formatting applied via Binding.Formatting.
type FieldType string

const (
	FieldTypeText      FieldType = "TEXT"
	FieldTypeNumber    FieldType = "NUMBER"
	FieldTypeDate      FieldType = "DATE"
	FieldTypeCheckbox  FieldType = "CHECKBOX"
	FieldTypeRadio     FieldType = "RADIO"
	FieldTypeImage     FieldType = "IMAGE"
	FieldTypeSignature FieldType = "SIGNATURE"
	FieldTypeBarcode   FieldType = "BARCODE"
	FieldTypeQRCode    FieldType = "QR_CODE"
)

// Field represents a single annotated box on the form: what data fills it,
// how that data is transformed and formatted, where it is drawn, and under
// what conditions it is drawn.
type Field struct {
	// Id uniquely identifies this field within the form annotation.
	Id string `json:"id"`

	Label string `json:"label"`

	// Description is a longer human-readable explanation for maintainers.
	// Ignored by the renderer.
	Description *string `json:"description,omitempty"`

	// FormReference points to the field's location on the official form
	// (e.g. "Line 1a"), for human cross-referencing. Ignored by the
	// renderer.
	FormReference *string `json:"formReference,omitempty"`

	Type FieldType `json:"type"`

	Binding Binding `json:"binding"`

	Position Position `json:"position"`

	Validation *Validation `json:"validation,omitempty"`

	Visibility *Visibility `json:"visibility,omitempty"`
}

// Binding describes the complete lifecycle of producing a field's final
// render value: where the raw value comes from, how the source is
// interpreted, what transformations are applied in sequence, how the result
// is formatted for display, and what to use if resolution fails.
type Binding struct {
	// Source is a path to the value within the taxpayer dataset, expressed
	// in the syntax defined by Resolver. When Resolver.Type is
	// ResolverTypeJSONPath, this is a JSONPath expression.
	Source string `json:"source"`

	// Resolver explains how Source should be interpreted. Defaults to
	// JSONPath when omitted.
	Resolver *Resolver `json:"resolver,omitempty"`

	// Transformations is an ordered pipeline of lightweight presentation
	// transformations applied to the resolved value, executed in slice
	// order.
	Transformations []Transformation `json:"transformations,omitempty"`

	Formatting *Formatting `json:"formatting,omitempty"`

	Fallback *FallbackValue `json:"fallback,omitempty"`
}

// ResolverType identifies the strategy used to interpret Binding.Source.
type ResolverType string

const (
	ResolverTypeJSONPath ResolverType = "JSONPath"
	ResolverTypeXML      ResolverType = "XML"
	ResolverTypeSQL      ResolverType = "SQL"
	ResolverTypeAPI      ResolverType = "API"
)

// Resolver explains how Binding.Source should be interpreted against the
// taxpayer dataset. Modeled as a struct (rather than a bare type) so future
// resolver types can carry type-specific configuration without changing the
// shape of Binding.
type Resolver struct {
	// Type defaults to ResolverTypeJSONPath when omitted.
	Type ResolverType `json:"type"`

	// Options holds resolver-type-specific configuration. Unused by the
	// JSONPath resolver; reserved for future resolver types (e.g. SQL or
	// API connection details).
	Options map[string]any `json:"options,omitempty"`
}

// TransformationType enumerates the supported presentation transformations.
// This is not a programming language: no loops, no user-defined functions,
// no tax calculations or other business logic.
type TransformationType string

const (
	TransformationTypeTrim           TransformationType = "trim"
	TransformationTypeUppercase      TransformationType = "uppercase"
	TransformationTypeLowercase      TransformationType = "lowercase"
	TransformationTypeConcat         TransformationType = "concat"
	TransformationTypeSubstring      TransformationType = "substring"
	TransformationTypeReplace        TransformationType = "replace"
	TransformationTypeRound          TransformationType = "round"
	TransformationTypeCeil           TransformationType = "ceil"
	TransformationTypeFloor          TransformationType = "floor"
	TransformationTypeAbsolute       TransformationType = "absolute"
	TransformationTypeFormatDate     TransformationType = "formatDate"
	TransformationTypeFormatCurrency TransformationType = "formatCurrency"
	TransformationTypePadLeft        TransformationType = "padLeft"
	TransformationTypePadRight       TransformationType = "padRight"
	TransformationTypeCoalesce       TransformationType = "coalesce"
)

// Transformation is a single step in a binding's transformation pipeline.
// Arguments is intentionally untyped (map[string]any) since its shape
// depends on Type; a later phase may introduce typed argument accessors or
// per-type argument structs without changing this wire format.
type Transformation struct {
	Type TransformationType `json:"type"`

	Arguments map[string]any `json:"arguments,omitempty"`
}

// TextAlignment describes horizontal alignment of rendered text within a
// field's bounding box.
type TextAlignment string

const (
	TextAlignmentLeft   TextAlignment = "left"
	TextAlignmentCenter TextAlignment = "center"
	TextAlignmentRight  TextAlignment = "right"
)

// Formatting describes how a resolved (and transformed) value should be
// displayed. It lives inside Binding because formatting produces the final
// display value — a data-lifecycle concern, not a rendering concern.
type Formatting struct {
	NumberFormat *NumberFormat `json:"numberFormat,omitempty"`

	// DatePattern is the display pattern applied when the field type is
	// DATE and no explicit formatDate transformation is present.
	DatePattern *string `json:"datePattern,omitempty"`

	// Alignment defaults to TextAlignmentLeft when omitted.
	Alignment *TextAlignment `json:"alignment,omitempty"`

	Font *Font `json:"font,omitempty"`
}

// NumberFormatStyle enumerates the display styles for numeric values.
type NumberFormatStyle string

const (
	NumberFormatStyleDecimal  NumberFormatStyle = "decimal"
	NumberFormatStyleCurrency NumberFormatStyle = "currency"
	NumberFormatStylePercent  NumberFormatStyle = "percent"
)

// NumberFormat describes display formatting for numeric values, including
// currency.
type NumberFormat struct {
	// Style defaults to NumberFormatStyleDecimal when omitted.
	Style *NumberFormatStyle `json:"style,omitempty"`

	// CurrencyCode is an ISO 4217 currency code, relevant when Style is
	// NumberFormatStyleCurrency. Defaults to "USD" when omitted.
	CurrencyCode *string `json:"currencyCode,omitempty"`

	// MinimumFractionDigits defaults to 2 when omitted.
	MinimumFractionDigits *int `json:"minimumFractionDigits,omitempty"`

	// MaximumFractionDigits defaults to 2 when omitted.
	MaximumFractionDigits *int `json:"maximumFractionDigits,omitempty"`

	// UseGrouping defaults to true when omitted.
	UseGrouping *bool `json:"useGrouping,omitempty"`
}

// FontWeight enumerates supported font weights for a field's font override.
type FontWeight string

const (
	FontWeightNormal FontWeight = "normal"
	FontWeightBold   FontWeight = "bold"
)

// FontStyle enumerates supported font styles for a field's font override.
type FontStyle string

const (
	FontStyleNormal FontStyle = "normal"
	FontStyleItalic FontStyle = "italic"
)

// Font describes a font override for a field's rendered text.
type Font struct {
	Family *string `json:"family,omitempty"`

	Size *float64 `json:"size,omitempty"`

	// Weight defaults to FontWeightNormal when omitted.
	Weight *FontWeight `json:"weight,omitempty"`

	// Style defaults to FontStyleNormal when omitted.
	Style *FontStyle `json:"style,omitempty"`
}

// FallbackValue is the value rendered when a binding's source cannot be
// resolved to a usable value. It may be a string, number, boolean, or null,
// so it is modeled as untyped and decoded/interpreted by later phases.
type FallbackValue struct {
	Value any
}

// MarshalJSON implements json.Marshaler, encoding FallbackValue as its
// underlying scalar value.
func (f FallbackValue) MarshalJSON() ([]byte, error) {
	return json.Marshal(f.Value)
}

// UnmarshalJSON implements json.Unmarshaler, decoding a raw JSON scalar
// (string, number, boolean, or null) into FallbackValue.
func (f *FallbackValue) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &f.Value)
}

// Position describes only where a field's final render value is drawn on
// the page. It is fully independent of Binding — Position has no knowledge
// of data, formatting, or transformations.
type Position struct {
	BoundingBox BoundingBox `json:"boundingBox"`

	// Rotation is the clockwise rotation of the rendered content, in
	// degrees. Defaults to 0 when omitted.
	Rotation *float64 `json:"rotation,omitempty"`
}

// BoundingBox is an axis-aligned box on the page, expressed in the unit
// declared by the page's Dimensions.Unit, measured from the page's
// bottom-left origin.
type BoundingBox struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// Validation describes structural/presentational validation of a field's
// rendered value. This is not tax-rule validation.
type Validation struct {
	// Required defaults to false when omitted.
	Required *bool `json:"required,omitempty"`

	// Pattern is a regular expression the final rendered value must match.
	Pattern *string `json:"pattern,omitempty"`

	MinLength *int `json:"minLength,omitempty"`
	MaxLength *int `json:"maxLength,omitempty"`

	// Minimum and Maximum apply to NUMBER field types, and to DATE field
	// types when expressed as an epoch or ordinal value.
	Minimum *float64 `json:"minimum,omitempty"`
	Maximum *float64 `json:"maximum,omitempty"`
}

// Visibility determines whether a field is rendered at all. Wrapped in a
// struct (rather than a bare string) so future versions can add composition
// (e.g. multiple named conditions) without breaking the Field shape.
type Visibility struct {
	// Condition is a lightweight boolean expression evaluated against the
	// taxpayer dataset (e.g. "salary > 0", "married == true"). This is not
	// a general-purpose scripting language.
	Condition string `json:"condition"`
}
