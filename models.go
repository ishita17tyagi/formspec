package models

import "encoding/json"

// FormAnnotation represents the root object for tax form annotations.
type FormAnnotation struct {
	// SchemaVersion is the semantic version of the annotation schema.
	SchemaVersion string `json:"schemaVersion"`

	Metadata Metadata `json:"metadata"`

	// Defaults holds reusable rendering settings for fields.
	Defaults *Defaults `json:"defaults,omitempty"`

	Pages []Page `json:"pages"`
}

// Metadata identifies the annotated form.
type Metadata struct {
	// FormId is the canonical form identifier.
	FormId string `json:"formId"`

	FormName string `json:"formName"`

	TaxYear int `json:"taxYear"`

	// Revision identifies the published version of the form.
	Revision string `json:"revision"`

	// Description contains maintainer notes.
	Description *string `json:"description,omitempty"`
}

// Defaults holds reusable rendering configuration applied across fields.
type Defaults struct {
	Formatting *Formatting    `json:"formatting,omitempty"`
	Fallback   *FallbackValue `json:"fallback,omitempty"`
}

// Page represents a single form page and its fields.
type Page struct {
	// PageNumber is the 1-indexed page number within the form.
	PageNumber int `json:"pageNumber"`

	Dimensions Dimensions `json:"dimensions"`

	Fields []Field `json:"fields"`
}

// DimensionUnit specifies the unit of measurement for page and field dimensions.
type DimensionUnit string

const (
	DimensionUnitPoint      DimensionUnit = "pt"
	DimensionUnitInch       DimensionUnit = "in"
	DimensionUnitMillimeter DimensionUnit = "mm"
)

// Dimensions describes the physical size of a page.
type Dimensions struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`

	// Unit defaults to points ("pt") when omitted.
	Unit *DimensionUnit `json:"unit,omitempty"`
}

// FieldType enumerates supported content types for a field.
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

// Field represents a single annotated element on a form.
type Field struct {
	// Id uniquely identifies this field within the form.
	Id string `json:"id"`

	Label string `json:"label"`

	// Description contains maintainer notes.
	Description *string `json:"description,omitempty"`

	// FormReference identifies the corresponding location on the official form.
	FormReference *string `json:"formReference,omitempty"`

	Type FieldType `json:"type"`

	Binding Binding `json:"binding"`

	Position Position `json:"position"`

	Validation *Validation `json:"validation,omitempty"`

	Visibility *Visibility `json:"visibility,omitempty"`
}

// Binding defines how field data is resolved, transformed, and formatted.
type Binding struct {
	// Source specifies the data path within the input dataset.
	Source string `json:"source"`

	// Resolver specifies the evaluation strategy for Source.
	Resolver *Resolver `json:"resolver,omitempty"`

	// Transformations defines an ordered sequence of presentation transformations.
	Transformations []Transformation `json:"transformations,omitempty"`

	Formatting *Formatting `json:"formatting,omitempty"`

	Fallback *FallbackValue `json:"fallback,omitempty"`
}

// ResolverType identifies the evaluation strategy used to resolve a source path.
type ResolverType string

const (
	ResolverTypeJSONPath ResolverType = "JSONPath"
	ResolverTypeXML      ResolverType = "XML"
	ResolverTypeSQL      ResolverType = "SQL"
	ResolverTypeAPI      ResolverType = "API"
)

// Resolver configures how a binding source path is evaluated against input data.
type Resolver struct {
	// Type specifies the resolver strategy.
	Type ResolverType `json:"type"`

	// Options holds strategy-specific configuration options.
	Options map[string]any `json:"options,omitempty"`
}

// TransformationType enumerates supported presentation transformations.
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

// Transformation represents a single step in a value transformation pipeline.
type Transformation struct {
	Type TransformationType `json:"type"`

	Arguments map[string]any `json:"arguments,omitempty"`
}

// TextAlignment specifies horizontal alignment of rendered text.
type TextAlignment string

const (
	TextAlignmentLeft   TextAlignment = "left"
	TextAlignmentCenter TextAlignment = "center"
	TextAlignmentRight  TextAlignment = "right"
)

// Formatting defines how a resolved value is formatted for display.
type Formatting struct {
	NumberFormat *NumberFormat `json:"numberFormat,omitempty"`

	// DatePattern specifies the display layout applied to DATE fields.
	DatePattern *string `json:"datePattern,omitempty"`

	// Alignment specifies text horizontal alignment.
	Alignment *TextAlignment `json:"alignment,omitempty"`

	Font *Font `json:"font,omitempty"`
}

// NumberFormatStyle enumerates display styles for numeric values.
type NumberFormatStyle string

const (
	NumberFormatStyleDecimal  NumberFormatStyle = "decimal"
	NumberFormatStyleCurrency NumberFormatStyle = "currency"
	NumberFormatStylePercent  NumberFormatStyle = "percent"
)

// NumberFormat defines display formatting for numeric values.
type NumberFormat struct {
	// Style specifies the display style.
	Style *NumberFormatStyle `json:"style,omitempty"`

	// CurrencyCode specifies the ISO 4217 currency code.
	CurrencyCode *string `json:"currencyCode,omitempty"`

	// MinimumFractionDigits sets the minimum number of decimal places.
	MinimumFractionDigits *int `json:"minimumFractionDigits,omitempty"`

	// MaximumFractionDigits sets the maximum number of decimal places.
	MaximumFractionDigits *int `json:"maximumFractionDigits,omitempty"`

	// UseGrouping controls whether digit grouping separators are applied.
	UseGrouping *bool `json:"useGrouping,omitempty"`
}

// FontWeight enumerates font weight options.
type FontWeight string

const (
	FontWeightNormal FontWeight = "normal"
	FontWeightBold   FontWeight = "bold"
)

// FontStyle enumerates font style options.
type FontStyle string

const (
	FontStyleNormal FontStyle = "normal"
	FontStyleItalic FontStyle = "italic"
)

// Font defines text styling overrides for a field.
type Font struct {
	Family *string `json:"family,omitempty"`

	Size *float64 `json:"size,omitempty"`

	// Weight specifies the font weight.
	Weight *FontWeight `json:"weight,omitempty"`

	// Style specifies the font style.
	Style *FontStyle `json:"style,omitempty"`
}

// FallbackValue represents a scalar value used when resolution fails.
type FallbackValue struct {
	Value any
}

// MarshalJSON implements json.Marshaler.
func (f FallbackValue) MarshalJSON() ([]byte, error) {
	return json.Marshal(f.Value)
}

// UnmarshalJSON implements json.Unmarshaler.
func (f *FallbackValue) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &f.Value)
}

// Position defines the page layout and orientation for rendering a field.
type Position struct {
	BoundingBox BoundingBox `json:"boundingBox"`

	// Rotation specifies clockwise rotation in degrees.
	Rotation *float64 `json:"rotation,omitempty"`
}

// BoundingBox defines an axis-aligned rectangular area on a page.
type BoundingBox struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// Validation defines structural and presentational validation rules for a field.
type Validation struct {
	// Required specifies whether the field value must be present.
	Required *bool `json:"required,omitempty"`

	// Pattern specifies a regular expression the rendered value must match.
	Pattern *string `json:"pattern,omitempty"`

	MinLength *int `json:"minLength,omitempty"`
	MaxLength *int `json:"maxLength,omitempty"`

	// Minimum specifies the lower bound for numeric or date values.
	Minimum *float64 `json:"minimum,omitempty"`

	// Maximum specifies the upper bound for numeric or date values.
	Maximum *float64 `json:"maximum,omitempty"`
}

// Visibility defines conditional rendering rules for a field.
type Visibility struct {
	// Condition specifies a boolean expression controlling field visibility.
	Condition string `json:"condition"`
}
