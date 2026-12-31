/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package devrev

import (
	"maps"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/devrev/terraform-provider-devrev/internal/common"
)

type schemaBoolFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	DefaultValue *bool `tfsdk:"default_value" json:"default_value,omitzero"`
}

type schemaBoolListFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	DefaultValue []bool `tfsdk:"default_value" json:"default_value,omitzero"`
}

type schemaCardViewUIMetadataModel struct {
	IsVisible *bool `tfsdk:"is_visible" json:"is_visible,omitzero"`
}

type schemaClientOverrideModel struct {
	ClientName           *string                   `tfsdk:"client_name" json:"client_name,omitzero"`
	DecimalPlaces        *int32                    `tfsdk:"decimal_places" json:"decimal_places,omitzero"`
	DisplayName          *string                   `tfsdk:"display_name" json:"display_name,omitzero"`
	IDTypeRestriction    []string                  `tfsdk:"id_type_restriction" json:"id_type_restriction,omitzero"`
	IsGroupable          *bool                     `tfsdk:"is_groupable" json:"is_groupable,omitzero"`
	IsHidden             *bool                     `tfsdk:"is_hidden" json:"is_hidden,omitzero"`
	IsRequired           *bool                     `tfsdk:"is_required" json:"is_required,omitzero"`
	Order                *int32                    `tfsdk:"order" json:"order,omitzero"`
	Ordinal              *string                   `tfsdk:"ordinal" json:"ordinal,omitzero"`
	Placeholder          *string                   `tfsdk:"placeholder" json:"placeholder,omitzero"`
	SearchQuery          *string                   `tfsdk:"search_query" json:"search_query,omitzero"`
	Tooltip              *string                   `tfsdk:"tooltip" json:"tooltip,omitzero"`
	UseShorthandNotation *bool                     `tfsdk:"use_shorthand_notation" json:"use_shorthand_notation,omitzero"`
	ViewOverrides        []schemaViewOverrideModel `tfsdk:"view_overrides" json:"view_overrides,omitzero"`
}

type schemaCodeEditorConfigModel struct {
	Language                     *string `tfsdk:"language" json:"language,omitzero"`
	VariableReferencesAreAllowed *bool   `tfsdk:"variable_references_are_allowed" json:"variable_references_are_allowed,omitzero"`
}

type schemaCompositeFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	CompositeType *string `tfsdk:"composite_type" json:"composite_type,omitzero"`
}

type schemaCompositeListFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	CompositeType *string `tfsdk:"composite_type" json:"composite_type,omitzero"`
}

type schemaDateFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	DefaultValue *string `tfsdk:"default_value" json:"default_value,omitzero"`
}

type schemaDateListFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	DefaultValue []string `tfsdk:"default_value" json:"default_value,omitzero"`
}

type schemaDevrevEnumGroupModel struct {
	GroupKey        *string `tfsdk:"group_key" json:"group_key,omitzero"`
	IsHeaderVisible *bool   `tfsdk:"is_header_visible" json:"is_header_visible,omitzero"`
	Label           *string `tfsdk:"label" json:"label,omitzero"`
}

type schemaDoubleFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	DefaultValue *float64 `tfsdk:"default_value" json:"default_value,omitzero"`
	GT           *float64 `tfsdk:"gt" json:"gt,omitzero"`
	GTE          *float64 `tfsdk:"gte" json:"gte,omitzero"`
	LT           *float64 `tfsdk:"lt" json:"lt,omitzero"`
	LTE          *float64 `tfsdk:"lte" json:"lte,omitzero"`
}

type schemaDoubleListFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	DefaultValue []float64 `tfsdk:"default_value" json:"default_value,omitzero"`
	GT           *float64  `tfsdk:"gt" json:"gt,omitzero"`
	GTE          *float64  `tfsdk:"gte" json:"gte,omitzero"`
	LT           *float64  `tfsdk:"lt" json:"lt,omitzero"`
	LTE          *float64  `tfsdk:"lte" json:"lte,omitzero"`
}

type schemaEnumFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	AllowedValues    []string          `tfsdk:"allowed_values" json:"allowed_values,omitzero"`
	DefaultValue     *string           `tfsdk:"default_value" json:"default_value,omitzero"`
	IsOverridable    *bool             `tfsdk:"is_overridable" json:"is_overridable,omitzero"`
	TranslatedValues map[string]string `tfsdk:"translated_values" json:"translated_values,omitzero"`
}

type schemaEnumListFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	AllowedValues    []string          `tfsdk:"allowed_values" json:"allowed_values,omitzero"`
	DefaultValue     []string          `tfsdk:"default_value" json:"default_value,omitzero"`
	IsOverridable    *bool             `tfsdk:"is_overridable" json:"is_overridable,omitzero"`
	TranslatedValues map[string]string `tfsdk:"translated_values" json:"translated_values,omitzero"`
}

type schemaFieldCreateViewUIMetadataModel struct {
	IsHeader *bool `tfsdk:"is_header" json:"is_header,omitzero"`
	IsHidden *bool `tfsdk:"is_hidden" json:"is_hidden,omitzero"`
}

type schemaFieldDescriptorArrayTypeModel struct {
	Bool      *schemaBoolListFieldDescriptorModel      `tfsdk:"bool" json:"bool,omitzero"`
	Composite *schemaCompositeListFieldDescriptorModel `tfsdk:"composite" json:"composite,omitzero"`
	Date      *schemaDateListFieldDescriptorModel      `tfsdk:"date" json:"date,omitzero"`
	Double    *schemaDoubleListFieldDescriptorModel    `tfsdk:"double" json:"double,omitzero"`
	Enum      *schemaEnumListFieldDescriptorModel      `tfsdk:"enum" json:"enum,omitzero"`
	EqItems   *int64                                   `tfsdk:"eq_items" json:"eq_items,omitzero"`
	ID        *schemaIDListFieldDescriptorModel        `tfsdk:"id" json:"id,omitzero"`
	Int       *schemaIntListFieldDescriptorModel       `tfsdk:"int" json:"int,omitzero"`
	JSONValue *schemaJsonValueListFieldDescriptorModel `tfsdk:"json_value" json:"json_value,omitzero"`
	MaxItems  *int64                                   `tfsdk:"max_items" json:"max_items,omitzero"`
	MinItems  *int64                                   `tfsdk:"min_items" json:"min_items,omitzero"`
	RichText  *schemaRichTextListFieldDescriptorModel  `tfsdk:"rich_text" json:"rich_text,omitzero"`
	Struct    *schemaStructListFieldDescriptorModel    `tfsdk:"struct" json:"struct,omitzero"`
	Text      *schemaTextListFieldDescriptorModel      `tfsdk:"text" json:"text,omitzero"`
	Timestamp *schemaTimestampListFieldDescriptorModel `tfsdk:"timestamp" json:"timestamp,omitzero"`
	Tokens    *schemaTokensListFieldDescriptorModel    `tfsdk:"tokens" json:"tokens,omitzero"`
	Uenum     *schemaUenumListFieldDescriptorModel     `tfsdk:"uenum" json:"uenum,omitzero"`
}

type schemaFieldDescriptorCommonModel struct {
	DataName     *string                          `tfsdk:"data_name" json:"data_name,omitzero"`
	Description  *string                          `tfsdk:"description" json:"description,omitzero"`
	Gateway      *schemaFieldGatewayMetadataModel `tfsdk:"gateway" json:"gateway,omitzero"`
	IsDerived    *bool                            `tfsdk:"is_derived" json:"is_derived,omitzero"`
	IsFilterable *bool                            `tfsdk:"is_filterable" json:"is_filterable,omitzero"`
	IsImmutable  *bool                            `tfsdk:"is_immutable" json:"is_immutable,omitzero"`
	IsPii        *bool                            `tfsdk:"is_pii" json:"is_pii,omitzero"`
	IsRequired   *bool                            `tfsdk:"is_required" json:"is_required,omitzero"`
	IsSystem     *bool                            `tfsdk:"is_system" json:"is_system,omitzero"`
	MFZ          *schemaFieldMfzMetadataModel     `tfsdk:"mfz" json:"mfz,omitzero"`
	Name         *string                          `tfsdk:"name" json:"name,omitzero"`
	Oasis        *schemaFieldOasisMetadataModel   `tfsdk:"oasis" json:"oasis,omitzero"`
	Origin       *string                          `tfsdk:"origin" json:"origin,omitzero"`
	UI           *schemaFieldUIMetadataModel      `tfsdk:"ui" json:"ui,omitzero"`
	Unit         *schemaFieldUnitMetadataModel    `tfsdk:"unit" json:"unit,omitzero"`
}

type schemaFieldDescriptorModel struct {
	Array              *schemaFieldDescriptorArrayTypeModel `tfsdk:"array" json:"array,omitzero"`
	Bool               *schemaBoolFieldDescriptorModel      `tfsdk:"bool" json:"bool,omitzero"`
	Composite          *schemaCompositeFieldDescriptorModel `tfsdk:"composite" json:"composite,omitzero"`
	DQLFilterOps       []string                             `tfsdk:"dql_filter_ops" json:"dql_filter_ops,omitzero"`
	Date               *schemaDateFieldDescriptorModel      `tfsdk:"date" json:"date,omitzero"`
	Double             *schemaDoubleFieldDescriptorModel    `tfsdk:"double" json:"double,omitzero"`
	Enum               *schemaEnumFieldDescriptorModel      `tfsdk:"enum" json:"enum,omitzero"`
	ID                 *schemaIDFieldDescriptorModel        `tfsdk:"id" json:"id,omitzero"`
	Int                *schemaIntFieldDescriptorModel       `tfsdk:"int" json:"int,omitzero"`
	JSONValue          *schemaJsonValueFieldDescriptorModel `tfsdk:"json_value" json:"json_value,omitzero"`
	RichText           *schemaRichTextFieldDescriptorModel  `tfsdk:"rich_text" json:"rich_text,omitzero"`
	Struct             *schemaStructFieldDescriptorModel    `tfsdk:"struct" json:"struct,omitzero"`
	SupportedFilterOps []string                             `tfsdk:"supported_filter_ops" json:"supported_filter_ops,omitzero"`
	Text               *schemaTextFieldDescriptorModel      `tfsdk:"text" json:"text,omitzero"`
	Timestamp          *schemaTimestampFieldDescriptorModel `tfsdk:"timestamp" json:"timestamp,omitzero"`
	Tokens             *schemaTokensFieldDescriptorModel    `tfsdk:"tokens" json:"tokens,omitzero"`
	Uenum              *schemaUenumFieldDescriptorModel     `tfsdk:"uenum" json:"uenum,omitzero"`
	Unknown            *schemaUnknownFieldDescriptorModel   `tfsdk:"unknown" json:"unknown,omitzero"`
}

type schemaFieldDetailViewUIMetadataModel struct {
	IsHidden *bool `tfsdk:"is_hidden" json:"is_hidden,omitzero"`
}

type schemaFieldFilterViewUIMetadataModel struct {
	IsHidden *bool `tfsdk:"is_hidden" json:"is_hidden,omitzero"`
}

type schemaFieldGatewayMetadataModel struct {
	APIName       *string `tfsdk:"api_name" json:"api_name,omitzero"`
	APIVisibility *string `tfsdk:"api_visibility" json:"api_visibility,omitzero"`
}

type schemaFieldListViewUIMetadataModel struct {
	IsHidden *bool `tfsdk:"is_hidden" json:"is_hidden,omitzero"`
}

type schemaFieldMaskCharacterRedactionMetadataModel struct {
	CharacterCount *int32 `tfsdk:"character_count" json:"character_count,omitzero"`
}

type schemaFieldMaskMetadataRedactionStructuredTypeModel struct {
	FirstNCharacters *schemaFieldMaskCharacterRedactionMetadataModel `tfsdk:"first_n_characters" json:"first_n_characters,omitzero"`
	LastNCharacters  *schemaFieldMaskCharacterRedactionMetadataModel `tfsdk:"last_n_characters" json:"last_n_characters,omitzero"`
}

type schemaFieldMaskMetadataRedactionUnstructuredTypeModel struct{}

type schemaFieldMaskMetadataStructuredTypeModel struct {
	Redaction *schemaFieldMaskMetadataRedactionStructuredTypeModel `tfsdk:"redaction" json:"redaction,omitzero"`
}

type schemaFieldMaskMetadataUnstructuredTypeModel struct {
	Redaction *schemaFieldMaskMetadataRedactionUnstructuredTypeModel `tfsdk:"redaction" json:"redaction,omitzero"`
}

type schemaFieldMfzMetadataModel struct {
	CaveatsPermitted   *bool    `tfsdk:"caveats_permitted" json:"caveats_permitted,omitzero"`
	GrantReadAccessTo  []string `tfsdk:"grant_read_access_to" json:"grant_read_access_to,omitzero"`
	GrantWriteAccessTo []string `tfsdk:"grant_write_access_to" json:"grant_write_access_to,omitzero"`
}

type schemaFieldOasisEnumMetadataModel struct {
	DisplayName *string `tfsdk:"display_name" json:"display_name,omitzero"`
	ID          *int32  `tfsdk:"id" json:"id,omitzero"`
	Name        *string `tfsdk:"name" json:"name,omitzero"`
}

type schemaFieldOasisMetadataModel struct {
	Formula           *string                             `tfsdk:"formula" json:"formula,omitzero"`
	Function          *string                             `tfsdk:"function" json:"function,omitzero"`
	IsDisabled        *bool                               `tfsdk:"is_disabled" json:"is_disabled,omitzero"`
	IsSummary         *bool                               `tfsdk:"is_summary" json:"is_summary,omitzero"`
	Name              *string                             `tfsdk:"name" json:"name,omitzero"`
	OasisEnumMetadata []schemaFieldOasisEnumMetadataModel `tfsdk:"oasis_enum_metadata" json:"oasis_enum_metadata,omitzero"`
	OasisFieldType    *string                             `tfsdk:"oasis_field_type" json:"oasis_field_type,omitzero"`
	TimestampRollup   *string                             `tfsdk:"timestamp_rollup" json:"timestamp_rollup,omitzero"`
}

type schemaFieldSummaryViewUIMetadataModel struct {
	IsHidden *bool `tfsdk:"is_hidden" json:"is_hidden,omitzero"`
}

type schemaFieldUIMetadataModel struct {
	AllowedValues         []string                               `tfsdk:"allowed_values" json:"allowed_values,omitzero"`
	CardView              *schemaCardViewUIMetadataModel         `tfsdk:"card_view" json:"card_view,omitzero"`
	ClientOverrides       []schemaClientOverrideModel            `tfsdk:"client_overrides" json:"client_overrides,omitzero"`
	CreateView            *schemaFieldCreateViewUIMetadataModel  `tfsdk:"create_view" json:"create_view,omitzero"`
	DecimalPlaces         *int32                                 `tfsdk:"decimal_places" json:"decimal_places,omitzero"`
	DependentFields       []string                               `tfsdk:"dependent_fields" json:"dependent_fields,omitzero"`
	DetailView            *schemaFieldDetailViewUIMetadataModel  `tfsdk:"detail_view" json:"detail_view,omitzero"`
	DevrevEnumGroups      []schemaDevrevEnumGroupModel           `tfsdk:"devrev_enum_groups" json:"devrev_enum_groups,omitzero"`
	DisplayName           *string                                `tfsdk:"display_name" json:"display_name,omitzero"`
	FieldWorkflowMetadata *schemaFieldWorkflowMetadataModel      `tfsdk:"field_workflow_metadata" json:"field_workflow_metadata,omitzero"`
	FilterPresets         []string                               `tfsdk:"filter_presets" json:"filter_presets,omitzero"`
	FilterView            *schemaFieldFilterViewUIMetadataModel  `tfsdk:"filter_view" json:"filter_view,omitzero"`
	GroupName             *string                                `tfsdk:"group_name" json:"group_name,omitzero"`
	IDTypeRestriction     []string                               `tfsdk:"id_type_restriction" json:"id_type_restriction,omitzero"`
	IsActiveInDetailView  *bool                                  `tfsdk:"is_active_in_detail_view" json:"is_active_in_detail_view,omitzero"`
	IsBaseField           *bool                                  `tfsdk:"is_base_field" json:"is_base_field,omitzero"`
	IsBulkActionEnabled   *bool                                  `tfsdk:"is_bulk_action_enabled" json:"is_bulk_action_enabled,omitzero"`
	IsCurrencyField       *bool                                  `tfsdk:"is_currency_field" json:"is_currency_field,omitzero"`
	IsGroupable           *bool                                  `tfsdk:"is_groupable" json:"is_groupable,omitzero"`
	IsHidden              *bool                                  `tfsdk:"is_hidden" json:"is_hidden,omitzero"`
	IsHiddenDuringCreate  *bool                                  `tfsdk:"is_hidden_during_create" json:"is_hidden_during_create,omitzero"`
	IsReadOnly            *bool                                  `tfsdk:"is_read_only" json:"is_read_only,omitzero"`
	IsRequired            *bool                                  `tfsdk:"is_required" json:"is_required,omitzero"`
	IsShownInSummary      *bool                                  `tfsdk:"is_shown_in_summary" json:"is_shown_in_summary,omitzero"`
	IsSortable            *bool                                  `tfsdk:"is_sortable" json:"is_sortable,omitzero"`
	ListView              *schemaFieldListViewUIMetadataModel    `tfsdk:"list_view" json:"list_view,omitzero"`
	Order                 *int32                                 `tfsdk:"order" json:"order,omitzero"`
	Ordinal               *string                                `tfsdk:"ordinal" json:"ordinal,omitzero"`
	Placeholder           *string                                `tfsdk:"placeholder" json:"placeholder,omitzero"`
	RendererHint          *string                                `tfsdk:"renderer_hint" json:"renderer_hint,omitzero"`
	ReplaceWith           *string                                `tfsdk:"replace_with" json:"replace_with,omitzero"`
	RichTextMetadata      *schemaRichTextMetadataModel           `tfsdk:"rich_text_metadata" json:"rich_text_metadata,omitzero"`
	SearchQuery           *string                                `tfsdk:"search_query" json:"search_query,omitzero"`
	SummaryView           *schemaFieldSummaryViewUIMetadataModel `tfsdk:"summary_view" json:"summary_view,omitzero"`
	Tooltip               *string                                `tfsdk:"tooltip" json:"tooltip,omitzero"`
	Unit                  *string                                `tfsdk:"unit" json:"unit,omitzero"`
	UseShorthandNotation  *bool                                  `tfsdk:"use_shorthand_notation" json:"use_shorthand_notation,omitzero"`
}

type schemaFieldUenumValueModel struct {
	Color         *string `tfsdk:"color" json:"color,omitzero"`
	ID            *int64  `tfsdk:"id" json:"id,omitzero"`
	IsDeprecated  *bool   `tfsdk:"is_deprecated" json:"is_deprecated,omitzero"`
	IsOverridable *bool   `tfsdk:"is_overridable" json:"is_overridable,omitzero"`
	Label         *string `tfsdk:"label" json:"label,omitzero"`
	Ordinal       *int64  `tfsdk:"ordinal" json:"ordinal,omitzero"`
	Tooltip       *string `tfsdk:"tooltip" json:"tooltip,omitzero"`
	Value         *string `tfsdk:"value" json:"value,omitzero"`
}

type schemaFieldUnitMetadataModel struct {
	Class *string `tfsdk:"class" json:"class,omitzero"`
	Value *string `tfsdk:"value" json:"value,omitzero"`
}

type schemaFieldWorkflowMetadataModel struct {
	DefaultValuesArePopulated     *bool `tfsdk:"default_values_are_populated" json:"default_values_are_populated,omitzero"`
	KeyringReferencesAreAllowed   *bool `tfsdk:"keyring_references_are_allowed" json:"keyring_references_are_allowed,omitzero"`
	VariableReferencesAreDisabled *bool `tfsdk:"variable_references_are_disabled" json:"variable_references_are_disabled,omitzero"`
}

type schemaIDAllowedValueModel struct {
	IsDeprecated *bool   `tfsdk:"is_deprecated" json:"is_deprecated,omitzero"`
	ValueID      *string `tfsdk:"value_id" json:"value_id,omitzero"`
}

type schemaIDFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	AllowedValues  []schemaIDAllowedValueModel `tfsdk:"allowed_values" json:"allowed_values,omitzero"`
	DefaultValueID *string                     `tfsdk:"default_value_id" json:"default_value_id,omitzero"`
	IDType         []string                    `tfsdk:"id_type" json:"id_type,omitzero"`
}

type schemaIDListFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	AllowedValues   []schemaIDAllowedValueModel `tfsdk:"allowed_values" json:"allowed_values,omitzero"`
	DefaultValueIDs []string                    `tfsdk:"default_value_ids" json:"default_value_ids,omitzero"`
	IDType          []string                    `tfsdk:"id_type" json:"id_type,omitzero"`
}

type schemaIntFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	DefaultValue *int64 `tfsdk:"default_value" json:"default_value,omitzero"`
	GT           *int64 `tfsdk:"gt" json:"gt,omitzero"`
	GTE          *int64 `tfsdk:"gte" json:"gte,omitzero"`
	LT           *int64 `tfsdk:"lt" json:"lt,omitzero"`
	LTE          *int64 `tfsdk:"lte" json:"lte,omitzero"`
}

type schemaIntListFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	DefaultValue []int64 `tfsdk:"default_value" json:"default_value,omitzero"`
	GT           *int64  `tfsdk:"gt" json:"gt,omitzero"`
	GTE          *int64  `tfsdk:"gte" json:"gte,omitzero"`
	LT           *int64  `tfsdk:"lt" json:"lt,omitzero"`
	LTE          *int64  `tfsdk:"lte" json:"lte,omitzero"`
}

type schemaJsonValueFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	DefaultValue *string `tfsdk:"default_value" json:"default_value,omitzero"`
}

type schemaJsonValueListFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	DefaultValue []string `tfsdk:"default_value" json:"default_value,omitzero"`
}

type schemaRichTextFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	Contains     *string                                       `tfsdk:"contains" json:"contains,omitzero"`
	DefaultValue *string                                       `tfsdk:"default_value" json:"default_value,omitzero"`
	EqLen        *int64                                        `tfsdk:"eq_len" json:"eq_len,omitzero"`
	Mask         *schemaFieldMaskMetadataUnstructuredTypeModel `tfsdk:"mask" json:"mask,omitzero"`
	MaxLen       *int64                                        `tfsdk:"max_len" json:"max_len,omitzero"`
	MinLen       *int64                                        `tfsdk:"min_len" json:"min_len,omitzero"`
	Pattern      *string                                       `tfsdk:"pattern" json:"pattern,omitzero"`
	Prefix       *string                                       `tfsdk:"prefix" json:"prefix,omitzero"`
	Suffix       *string                                       `tfsdk:"suffix" json:"suffix,omitzero"`
}

type schemaRichTextListFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	Contains     *string                                       `tfsdk:"contains" json:"contains,omitzero"`
	DefaultValue []string                                      `tfsdk:"default_value" json:"default_value,omitzero"`
	EqLen        *int64                                        `tfsdk:"eq_len" json:"eq_len,omitzero"`
	Mask         *schemaFieldMaskMetadataUnstructuredTypeModel `tfsdk:"mask" json:"mask,omitzero"`
	MaxLen       *int64                                        `tfsdk:"max_len" json:"max_len,omitzero"`
	MinLen       *int64                                        `tfsdk:"min_len" json:"min_len,omitzero"`
	Pattern      *string                                       `tfsdk:"pattern" json:"pattern,omitzero"`
	Prefix       *string                                       `tfsdk:"prefix" json:"prefix,omitzero"`
	Suffix       *string                                       `tfsdk:"suffix" json:"suffix,omitzero"`
}

type schemaRichTextMetadataModel struct {
	CodeEditorConfig *schemaCodeEditorConfigModel `tfsdk:"code_editor_config" json:"code_editor_config,omitzero"`
}

type schemaStructFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	DefaultValue *string `tfsdk:"default_value" json:"default_value,omitzero"`
}

type schemaStructListFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	DefaultValue []string `tfsdk:"default_value" json:"default_value,omitzero"`
}

type schemaTextFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	Contains     *string                                       `tfsdk:"contains" json:"contains,omitzero"`
	DefaultValue *string                                       `tfsdk:"default_value" json:"default_value,omitzero"`
	EqLen        *int64                                        `tfsdk:"eq_len" json:"eq_len,omitzero"`
	Mask         *schemaFieldMaskMetadataUnstructuredTypeModel `tfsdk:"mask" json:"mask,omitzero"`
	MaxLen       *int64                                        `tfsdk:"max_len" json:"max_len,omitzero"`
	MinLen       *int64                                        `tfsdk:"min_len" json:"min_len,omitzero"`
	Pattern      *string                                       `tfsdk:"pattern" json:"pattern,omitzero"`
	Prefix       *string                                       `tfsdk:"prefix" json:"prefix,omitzero"`
	Suffix       *string                                       `tfsdk:"suffix" json:"suffix,omitzero"`
}

type schemaTextListFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	Contains     *string                                       `tfsdk:"contains" json:"contains,omitzero"`
	DefaultValue []string                                      `tfsdk:"default_value" json:"default_value,omitzero"`
	EqLen        *int64                                        `tfsdk:"eq_len" json:"eq_len,omitzero"`
	Mask         *schemaFieldMaskMetadataUnstructuredTypeModel `tfsdk:"mask" json:"mask,omitzero"`
	MaxLen       *int64                                        `tfsdk:"max_len" json:"max_len,omitzero"`
	MinLen       *int64                                        `tfsdk:"min_len" json:"min_len,omitzero"`
	Pattern      *string                                       `tfsdk:"pattern" json:"pattern,omitzero"`
	Prefix       *string                                       `tfsdk:"prefix" json:"prefix,omitzero"`
	Suffix       *string                                       `tfsdk:"suffix" json:"suffix,omitzero"`
}

type schemaTimestampFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	DefaultValue *string `tfsdk:"default_value" json:"default_value,omitzero"`
}

type schemaTimestampListFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	DefaultValue []string `tfsdk:"default_value" json:"default_value,omitzero"`
}

type schemaTokensFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	Contains     *string                                     `tfsdk:"contains" json:"contains,omitzero"`
	DefaultValue *string                                     `tfsdk:"default_value" json:"default_value,omitzero"`
	EqLen        *int64                                      `tfsdk:"eq_len" json:"eq_len,omitzero"`
	Mask         *schemaFieldMaskMetadataStructuredTypeModel `tfsdk:"mask" json:"mask,omitzero"`
	MaxLen       *int64                                      `tfsdk:"max_len" json:"max_len,omitzero"`
	MinLen       *int64                                      `tfsdk:"min_len" json:"min_len,omitzero"`
	Pattern      *string                                     `tfsdk:"pattern" json:"pattern,omitzero"`
	Prefix       *string                                     `tfsdk:"prefix" json:"prefix,omitzero"`
	Suffix       *string                                     `tfsdk:"suffix" json:"suffix,omitzero"`
}

type schemaTokensListFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	Contains     *string                                     `tfsdk:"contains" json:"contains,omitzero"`
	DefaultValue []string                                    `tfsdk:"default_value" json:"default_value,omitzero"`
	EqLen        *int64                                      `tfsdk:"eq_len" json:"eq_len,omitzero"`
	Mask         *schemaFieldMaskMetadataStructuredTypeModel `tfsdk:"mask" json:"mask,omitzero"`
	MaxLen       *int64                                      `tfsdk:"max_len" json:"max_len,omitzero"`
	MinLen       *int64                                      `tfsdk:"min_len" json:"min_len,omitzero"`
	Pattern      *string                                     `tfsdk:"pattern" json:"pattern,omitzero"`
	Prefix       *string                                     `tfsdk:"prefix" json:"prefix,omitzero"`
	Suffix       *string                                     `tfsdk:"suffix" json:"suffix,omitzero"`
}

type schemaUenumFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	AllowedValues []schemaFieldUenumValueModel `tfsdk:"allowed_values" json:"allowed_values,omitzero"`
	DefaultValue  *int64                       `tfsdk:"default_value" json:"default_value,omitzero"`
}

type schemaUenumListFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
	AllowedValues []schemaFieldUenumValueModel `tfsdk:"allowed_values" json:"allowed_values,omitzero"`
	DefaultValue  []int64                      `tfsdk:"default_value" json:"default_value,omitzero"`
}

type schemaUnknownFieldDescriptorModel struct {
	schemaFieldDescriptorCommonModel
}

type schemaViewOverrideModel struct {
	DecimalPlaces        *int32   `tfsdk:"decimal_places" json:"decimal_places,omitzero"`
	DisplayName          *string  `tfsdk:"display_name" json:"display_name,omitzero"`
	IDTypeRestriction    []string `tfsdk:"id_type_restriction" json:"id_type_restriction,omitzero"`
	IsGroupable          *bool    `tfsdk:"is_groupable" json:"is_groupable,omitzero"`
	IsHidden             *bool    `tfsdk:"is_hidden" json:"is_hidden,omitzero"`
	IsRequired           *bool    `tfsdk:"is_required" json:"is_required,omitzero"`
	Order                *int32   `tfsdk:"order" json:"order,omitzero"`
	Ordinal              *string  `tfsdk:"ordinal" json:"ordinal,omitzero"`
	Placeholder          *string  `tfsdk:"placeholder" json:"placeholder,omitzero"`
	SearchQuery          *string  `tfsdk:"search_query" json:"search_query,omitzero"`
	Tooltip              *string  `tfsdk:"tooltip" json:"tooltip,omitzero"`
	UseShorthandNotation *bool    `tfsdk:"use_shorthand_notation" json:"use_shorthand_notation,omitzero"`
	ViewName             *string  `tfsdk:"view_name" json:"view_name,omitzero"`
}

var schemaBoolFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"default_value": schema.BoolAttribute{
			Description: "Default value.",
			Optional:    true,
		},
	}),
}

var schemaBoolListFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"default_value": schema.ListAttribute{
			Description: "Default value.",
			ElementType: types.BoolType,
			Optional:    true,
		},
	}),
}

var schemaCardViewUIMetadataSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"is_visible": schema.BoolAttribute{
			Description: "True if field is visible in card view.",
			Optional:    true,
		},
	},
	Description: "Card view UI hint overrides.",
}

var schemaClientOverrideSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"client_name": schema.StringAttribute{
			Description: "The name of the client.",
			Optional:    true,
		},
		"decimal_places": schema.Int32Attribute{
			Description: "Number of decimal places to show. Only applicable for number fields.",
			Optional:    true,
		},
		"display_name": schema.StringAttribute{
			Description: "The display name of the field.",
			Optional:    true,
		},
		"id_type_restriction": schema.ListAttribute{
			Description: "Allowed object ID types (only ID fields).",
			ElementType: types.StringType,
			Optional:    true,
		},
		"is_groupable": schema.BoolAttribute{
			Description: "Whether the field is groupable in the UI.",
			Optional:    true,
		},
		"is_hidden": schema.BoolAttribute{
			Description: "Whether the field is hidden in the UI.",
			Optional:    true,
		},
		"is_required": schema.BoolAttribute{
			Description: "Whether the field is mandatory.",
			Optional:    true,
		},
		"order": schema.Int32Attribute{
			Description: "Relative order in which the field is shown.",
			Optional:    true,
		},
		"ordinal": schema.StringAttribute{
			Description: "Relative lexicographic order in which the field is shown.",
			Optional:    true,
		},
		"placeholder": schema.StringAttribute{
			Description: "A placeholder for the field.",
			Optional:    true,
		},
		"search_query": schema.StringAttribute{
			Description: "Templatized search query to be used when rendering dropdown options for id fields.",
			Optional:    true,
		},
		"tooltip": schema.StringAttribute{
			Description: "Tooltip for the field.",
			Optional:    true,
		},
		"use_shorthand_notation": schema.BoolAttribute{
			Description: "Whether to use shorthand notation. Example, 1K instead of 1000. Only applicable for number fields.",
			Optional:    true,
		},
		"view_overrides": schema.ListNestedAttribute{
			Description:  "The view overrides for the client.",
			NestedObject: schema.NestedAttributeObject{Attributes: schemaViewOverrideSchema.Attributes},
			Optional:     true,
		},
	},
	Description: "UI hint overrides for a client.",
}

var schemaCodeEditorConfigSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"language": schema.StringAttribute{
			Description: "Language supported by the code editor.",
			Optional:    true,
			Validators:  []validator.String{stringvalidator.OneOf("html", "javascript", "json", "python")},
		},
		"variable_references_are_allowed": schema.BoolAttribute{
			Description: "Whether to allow variable references in the code editor.",
			Optional:    true,
		},
	},
	Description: "Configuration for the code editor.",
}

var schemaCompositeFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"composite_type": schema.StringAttribute{
			Description: "Composite type. Required when field type is composite.",
			Optional:    true,
		},
	}),
}

var schemaCompositeListFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"composite_type": schema.StringAttribute{
			Description: "Composite type. Required when field type is composite.",
			Optional:    true,
		},
	}),
}

var schemaDateFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"default_value": schema.StringAttribute{
			Description: "Default value.",
			Optional:    true,
		},
	}),
}

var schemaDateListFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"default_value": schema.ListAttribute{
			Description: "Default value.",
			ElementType: types.StringType,
			Optional:    true,
		},
	}),
}

var schemaDevrevEnumGroupSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"group_key": schema.StringAttribute{
			Description: "enum group key.",
			Optional:    true,
		},
		"is_header_visible": schema.BoolAttribute{
			Description: "true if header is visible.",
			Optional:    true,
		},
		"label": schema.StringAttribute{
			Description: "label of the field.",
			Optional:    true,
		},
	},
	Description: "Enum group information.",
}

var schemaDoubleFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"default_value": schema.Float64Attribute{
			Description: "Default value.",
			Optional:    true,
		},
		"gt": schema.Float64Attribute{
			Description: "The minimum value for the double (exclusive).",
			Optional:    true,
		},
		"gte": schema.Float64Attribute{
			Description: "The minimum value for the double (inclusive).",
			Optional:    true,
		},
		"lt": schema.Float64Attribute{
			Description: "The maximum value for the double (exclusive).",
			Optional:    true,
		},
		"lte": schema.Float64Attribute{
			Description: "The maximum value for the double (inclusive).",
			Optional:    true,
		},
	}),
}

var schemaDoubleListFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"default_value": schema.ListAttribute{
			Description: "Default value.",
			ElementType: types.Float64Type,
			Optional:    true,
		},
		"gt": schema.Float64Attribute{
			Description: "The minimum value for the double (exclusive).",
			Optional:    true,
		},
		"gte": schema.Float64Attribute{
			Description: "The minimum value for the double (inclusive).",
			Optional:    true,
		},
		"lt": schema.Float64Attribute{
			Description: "The maximum value for the double (exclusive).",
			Optional:    true,
		},
		"lte": schema.Float64Attribute{
			Description: "The maximum value for the double (inclusive).",
			Optional:    true,
		},
	}),
}

var schemaEnumFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"allowed_values": schema.ListAttribute{
			Description: "Allowed values for the field.",
			ElementType: types.StringType,
			Required:    true,
		},
		"default_value": schema.StringAttribute{
			Description: "Default value.",
			Optional:    true,
		},
		"is_overridable": schema.BoolAttribute{
			Description: "Whether the enum is overridable.",
			Optional:    true,
		},
		"translated_values": schema.MapAttribute{
			Description: "Translations for allowed_values field.",
			ElementType: types.StringType,
			Optional:    true,
		},
	}),
}

var schemaEnumListFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"allowed_values": schema.ListAttribute{
			Description: "Allowed values for the field.",
			ElementType: types.StringType,
			Required:    true,
		},
		"default_value": schema.ListAttribute{
			Description: "Default value.",
			ElementType: types.StringType,
			Optional:    true,
		},
		"is_overridable": schema.BoolAttribute{
			Description: "Whether the enum is overridable.",
			Optional:    true,
		},
		"translated_values": schema.MapAttribute{
			Description: "Translations for allowed_values field.",
			ElementType: types.StringType,
			Optional:    true,
		},
	}),
}

var schemaFieldCreateViewUIMetadataSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"is_header": schema.BoolAttribute{
			Description: "Whether field is a header in the UI create view.",
			Optional:    true,
		},
		"is_hidden": schema.BoolAttribute{
			Description: "Whether field is hidden in the UI create view.",
			Optional:    true,
		},
	},
	Description: "Create view UI hint overrides.",
}

var schemaFieldDescriptorArrayTypeSchemaSubtypeFields = []string{
	"bool", "composite", "date", "double", "enum", "id", "int", "json_value",
	"rich_text", "struct", "text", "timestamp", "tokens", "uenum",
}

var schemaFieldDescriptorArrayTypeSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"bool": schema.SingleNestedAttribute{
			Attributes: schemaBoolListFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorArrayTypeSchemaSubtypeFields, "bool"),
			},
		},
		"composite": schema.SingleNestedAttribute{
			Attributes: schemaCompositeListFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorArrayTypeSchemaSubtypeFields, "composite"),
			},
		},
		"date": schema.SingleNestedAttribute{
			Attributes: schemaDateListFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorArrayTypeSchemaSubtypeFields, "date"),
			},
		},
		"double": schema.SingleNestedAttribute{
			Attributes: schemaDoubleListFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorArrayTypeSchemaSubtypeFields, "double"),
			},
		},
		"enum": schema.SingleNestedAttribute{
			Attributes: schemaEnumListFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorArrayTypeSchemaSubtypeFields, "enum"),
			},
		},
		"eq_items": schema.Int64Attribute{
			Description: "The exact array length.",
			Optional:    true,
		},
		"id": schema.SingleNestedAttribute{
			Attributes: schemaIDListFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorArrayTypeSchemaSubtypeFields, "id"),
			},
		},
		"int": schema.SingleNestedAttribute{
			Attributes: schemaIntListFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorArrayTypeSchemaSubtypeFields, "int"),
			},
		},
		"json_value": schema.SingleNestedAttribute{
			Attributes: schemaJsonValueListFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorArrayTypeSchemaSubtypeFields, "json_value"),
			},
		},
		"max_items": schema.Int64Attribute{
			Description: "The maximum array length.",
			Optional:    true,
		},
		"min_items": schema.Int64Attribute{
			Description: "The minimum array length.",
			Optional:    true,
		},
		"rich_text": schema.SingleNestedAttribute{
			Attributes: schemaRichTextListFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorArrayTypeSchemaSubtypeFields, "rich_text"),
			},
		},
		"struct": schema.SingleNestedAttribute{
			Attributes: schemaStructListFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorArrayTypeSchemaSubtypeFields, "struct"),
			},
		},
		"text": schema.SingleNestedAttribute{
			Attributes: schemaTextListFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorArrayTypeSchemaSubtypeFields, "text"),
			},
		},
		"timestamp": schema.SingleNestedAttribute{
			Attributes: schemaTimestampListFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorArrayTypeSchemaSubtypeFields, "timestamp"),
			},
		},
		"tokens": schema.SingleNestedAttribute{
			Attributes: schemaTokensListFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorArrayTypeSchemaSubtypeFields, "tokens"),
			},
		},
		"uenum": schema.SingleNestedAttribute{
			Attributes: schemaUenumListFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorArrayTypeSchemaSubtypeFields, "uenum"),
			},
		},
	},
}

var schemaFieldDescriptorSchemaSubtypeFields = []string{
	"array", "bool", "composite", "date", "double", "enum", "id", "int", "json_value",
	"rich_text", "struct", "text", "timestamp", "tokens", "uenum", "unknown",
}

var schemaFieldDescriptorSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"array": schema.SingleNestedAttribute{
			Attributes: schemaFieldDescriptorArrayTypeSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorSchemaSubtypeFields, "array"),
			},
		},
		"bool": schema.SingleNestedAttribute{
			Attributes: schemaBoolFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorSchemaSubtypeFields, "bool"),
			},
		},
		"composite": schema.SingleNestedAttribute{
			Attributes: schemaCompositeFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorSchemaSubtypeFields, "composite"),
			},
		},
		"date": schema.SingleNestedAttribute{
			Attributes: schemaDateFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorSchemaSubtypeFields, "date"),
			},
		},
		"double": schema.SingleNestedAttribute{
			Attributes: schemaDoubleFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorSchemaSubtypeFields, "double"),
			},
		},
		"dql_filter_ops": schema.ListAttribute{
			Description: "DQL filter operators supported for this field.",
			ElementType: types.StringType,
			Optional:    true,
			Validators:  []validator.List{listvalidator.ValueStringsAre(stringvalidator.OneOf("all", "any", "empty", "not_any", "not_empty"))},
		},
		"enum": schema.SingleNestedAttribute{
			Attributes: schemaEnumFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorSchemaSubtypeFields, "enum"),
			},
		},
		"id": schema.SingleNestedAttribute{
			Attributes: schemaIDFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorSchemaSubtypeFields, "id"),
			},
		},
		"int": schema.SingleNestedAttribute{
			Attributes: schemaIntFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorSchemaSubtypeFields, "int"),
			},
		},
		"json_value": schema.SingleNestedAttribute{
			Attributes: schemaJsonValueFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorSchemaSubtypeFields, "json_value"),
			},
		},
		"rich_text": schema.SingleNestedAttribute{
			Attributes: schemaRichTextFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorSchemaSubtypeFields, "rich_text"),
			},
		},
		"struct": schema.SingleNestedAttribute{
			Attributes: schemaStructFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorSchemaSubtypeFields, "struct"),
			},
		},
		"supported_filter_ops": schema.ListAttribute{
			Description: "Filter operators supported for this field.",
			ElementType: types.StringType,
			Optional:    true,
			Validators:  []validator.List{listvalidator.ValueStringsAre(stringvalidator.OneOf("all", "any", "empty", "not_any", "not_empty"))},
		},
		"text": schema.SingleNestedAttribute{
			Attributes: schemaTextFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorSchemaSubtypeFields, "text"),
			},
		},
		"timestamp": schema.SingleNestedAttribute{
			Attributes: schemaTimestampFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorSchemaSubtypeFields, "timestamp"),
			},
		},
		"tokens": schema.SingleNestedAttribute{
			Attributes: schemaTokensFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorSchemaSubtypeFields, "tokens"),
			},
		},
		"uenum": schema.SingleNestedAttribute{
			Attributes: schemaUenumFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorSchemaSubtypeFields, "uenum"),
			},
		},
		"unknown": schema.SingleNestedAttribute{
			Attributes: schemaUnknownFieldDescriptorSchema.Attributes,
			Optional:   true,
			Validators: []validator.Object{
				exactlyOneOfSiblings(schemaFieldDescriptorSchemaSubtypeFields, "unknown"),
			},
		},
	},
	Description: "Set of field attributes.",
}

var schemaFieldDetailViewUIMetadataSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"is_hidden": schema.BoolAttribute{
			Description: "Whether the field is hidden in the UI detail view.",
			Optional:    true,
		},
	},
	Description: "Detail view UI hint overrides.",
}

var schemaFieldFilterViewUIMetadataSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"is_hidden": schema.BoolAttribute{
			Description: "Whether field is hidden in the UI filter view.",
			Optional:    true,
		},
	},
	Description: "Filter view UI hint overrides.",
}

var schemaFieldGatewayMetadataSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"api_name": schema.StringAttribute{
			Description: "Gateway api name of the field.",
			Optional:    true,
		},
		"api_visibility": schema.StringAttribute{
			Description: "Gateway api visibility of the field.",
			Optional:    true,
		},
	},
	Description: "The schema of gateway specific fields.",
}

var schemaFieldListViewUIMetadataSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"is_hidden": schema.BoolAttribute{
			Description: "Whether the field is hidden in the UI list view.",
			Optional:    true,
		},
	},
	Description: "List view UI hint overrides.",
}

var schemaFieldMaskCharacterRedactionMetadataSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"character_count": schema.Int32Attribute{
			Description: "Number of characters to mask.",
			Required:    true,
		},
	},
}

var schemaFieldMaskMetadataRedactionStructuredTypeSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"first_n_characters": schema.SingleNestedAttribute{
			Attributes:  schemaFieldMaskCharacterRedactionMetadataSchema.Attributes,
			Description: "Redaction type for first n characters.",
			Optional:    true,
		},
		"last_n_characters": schema.SingleNestedAttribute{
			Attributes:  schemaFieldMaskCharacterRedactionMetadataSchema.Attributes,
			Description: "Redaction type for last n characters.",
			Optional:    true,
		},
	},
}

var schemaFieldMaskMetadataRedactionUnstructuredTypeSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{},
}

var schemaFieldMaskMetadataStructuredTypeSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"redaction": schema.SingleNestedAttribute{
			Attributes: schemaFieldMaskMetadataRedactionStructuredTypeSchema.Attributes,
			Optional:   true,
		},
	},
	Description: "Metadata for field masking of structured type.",
}

var schemaFieldMaskMetadataUnstructuredTypeSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"redaction": schema.SingleNestedAttribute{
			Attributes: schemaFieldMaskMetadataRedactionUnstructuredTypeSchema.Attributes,
			Optional:   true,
		},
	},
	Description: "Metadata for field masking of unstructured type.",
}

var schemaFieldMfzMetadataSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"caveats_permitted": schema.BoolAttribute{
			Description: "Whether users are allowed to write MFZ caveats with this field.",
			Optional:    true,
		},
		"grant_read_access_to": schema.ListAttribute{
			Description: "Type of user who are granted read access to this field.",
			ElementType: types.StringType,
			Optional:    true,
			Validators:  []validator.List{listvalidator.ValueStringsAre(stringvalidator.OneOf("devu", "revu", "svcacc", "sysu"))},
		},
		"grant_write_access_to": schema.ListAttribute{
			Description: "Type of user who are granted write access to this field.",
			ElementType: types.StringType,
			Optional:    true,
			Validators:  []validator.List{listvalidator.ValueStringsAre(stringvalidator.OneOf("devu", "revu", "svcacc", "sysu"))},
		},
	},
	Description: "The schema of MFZ specific fields.",
}

var schemaFieldOasisEnumMetadataSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"display_name": schema.StringAttribute{
			Description: "Display string for the enum value.",
			Optional:    true,
		},
		"id": schema.Int32Attribute{
			Description: "Integer id of the enum value.",
			Optional:    true,
		},
		"name": schema.StringAttribute{
			Description: "Name of the enum value.",
			Optional:    true,
		},
	},
	Description: "The metadata for a specific DevRev enum value.",
}

var schemaFieldOasisMetadataSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"formula": schema.StringAttribute{
			Description: "SQL formula for the field. Applicable for derived fields.",
			Optional:    true,
		},
		"function": schema.StringAttribute{
			Description: "Aggregation function that can be applied on the field.",
			Optional:    true,
		},
		"is_disabled": schema.BoolAttribute{
			Description: "Whether to write the field into Oasis.",
			Optional:    true,
		},
		"is_summary": schema.BoolAttribute{
			Description: "Whether the field should be present in the object's summary in Oasis.",
			Optional:    true,
		},
		"name": schema.StringAttribute{
			Description: "Oasis name of the field.",
			Optional:    true,
		},
		"oasis_enum_metadata": schema.ListNestedAttribute{
			Description:  "Metadata for each legacy_enum value.",
			NestedObject: schema.NestedAttributeObject{Attributes: schemaFieldOasisEnumMetadataSchema.Attributes},
			Optional:     true,
		},
		"oasis_field_type": schema.StringAttribute{
			Description: "Oasis field type.",
			Optional:    true,
		},
		"timestamp_rollup": schema.StringAttribute{
			Description: "Rollup type for timestamp fields.",
			Optional:    true,
		},
	},
	Description: "The schema of oasis specific fields.",
}

var schemaFieldSummaryViewUIMetadataSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"is_hidden": schema.BoolAttribute{
			Description: "Whether field is hidden in the UI summary view.",
			Optional:    true,
		},
	},
	Description: "Summary view UI hint overrides.",
}

var schemaFieldUenumValueSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"color": schema.StringAttribute{
			Description: "Color of the enum value (e.g., red, green, teal).",
			Optional:    true,
		},
		"id": schema.Int64Attribute{
			Description: "The immutable id of the enum value.",
			Required:    true,
		},
		"is_deprecated": schema.BoolAttribute{
			Description: "True if this value is deprecated.",
			Optional:    true,
		},
		"is_overridable": schema.BoolAttribute{
			Description: "Whether this enum value is overridable.",
			Optional:    true,
		},
		"label": schema.StringAttribute{
			Description: "The human readable name of the enum value.",
			Optional:    true,
		},
		"ordinal": schema.Int64Attribute{
			Description: "The order value of the enum.",
			Required:    true,
		},
		"tooltip": schema.StringAttribute{
			Description: "Tooltip shown in the UI for this value.",
			Optional:    true,
		},
		"value": schema.StringAttribute{
			CustomType:  jsontypes.NormalizedType{},
			Description: "The actual value of the enum.",
			Optional:    true,
		},
	},
	Description: "A unified enum value.",
}

var schemaFieldUIMetadataSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"allowed_values": schema.ListAttribute{
			Description: "Allowed values of the field.",
			ElementType: types.StringType,
			Optional:    true,
		},
		"card_view": schema.SingleNestedAttribute{
			Attributes:  schemaCardViewUIMetadataSchema.Attributes,
			Description: "Card view UI hint overrides.",
			Optional:    true,
		},
		"client_overrides": schema.ListNestedAttribute{
			Description:  "The client overrides for the field.",
			NestedObject: schema.NestedAttributeObject{Attributes: schemaClientOverrideSchema.Attributes},
			Optional:     true,
		},
		"create_view": schema.SingleNestedAttribute{
			Attributes:  schemaFieldCreateViewUIMetadataSchema.Attributes,
			Description: "Create view UI hint overrides.",
			Optional:    true,
		},
		"decimal_places": schema.Int32Attribute{
			Description: "Number of decimal places to show (only applicable for number fields).",
			Optional:    true,
		},
		"dependent_fields": schema.ListAttribute{
			Description: "Fields on which this field depends on.",
			ElementType: types.StringType,
			Optional:    true,
		},
		"detail_view": schema.SingleNestedAttribute{
			Attributes:  schemaFieldDetailViewUIMetadataSchema.Attributes,
			Description: "Detail view UI hint overrides.",
			Optional:    true,
		},
		"devrev_enum_groups": schema.ListNestedAttribute{
			Description:  "enum groups.",
			NestedObject: schema.NestedAttributeObject{Attributes: schemaDevrevEnumGroupSchema.Attributes},
			Optional:     true,
		},
		"display_name": schema.StringAttribute{
			Description: "The display name of the field.",
			Optional:    true,
		},
		"field_workflow_metadata": schema.SingleNestedAttribute{
			Attributes:  schemaFieldWorkflowMetadataSchema.Attributes,
			Description: "Workflow-specific metadata for this field.",
			Optional:    true,
		},
		"filter_presets": schema.ListAttribute{
			Description: "Filter presets in simple string format that UI can parse and convert to DQL DateTimePresetOperator. Format: {value_type}:{value}. Current examples: - last_n_days:7 - after_n_hours:12 Currently supported value_types: last_n_days, next_n_days, before_n_days, after_n_days, last_n_hours, next_n_hours, before_n_hours, after_n_hours. We might need to extend the parsing logic to support presets with more delimiters later(e.g., custom_fiscal_quarter:Q2:2025) but that should be it.",
			ElementType: types.StringType,
			Optional:    true,
		},
		"filter_view": schema.SingleNestedAttribute{
			Attributes:  schemaFieldFilterViewUIMetadataSchema.Attributes,
			Description: "Filter view UI hint overrides.",
			Optional:    true,
		},
		"group_name": schema.StringAttribute{
			Description: "An optional group name for the field.",
			Optional:    true,
		},
		"id_type_restriction": schema.ListAttribute{
			Description: "Allowed object ID types (only ID fields).",
			ElementType: types.StringType,
			Optional:    true,
		},
		"is_active_in_detail_view": schema.BoolAttribute{
			Description: "Whether the field is active in the UI detail view.",
			Optional:    true,
		},
		"is_base_field": schema.BoolAttribute{
			Description: "Whether stock field is rendered at top.",
			Optional:    true,
		},
		"is_bulk_action_enabled": schema.BoolAttribute{
			Description: "Whether the field supports bulk action.",
			Optional:    true,
		},
		"is_currency_field": schema.BoolAttribute{
			Description: "Indicates if the field holds a currency value.",
			Optional:    true,
		},
		"is_groupable": schema.BoolAttribute{
			Description: "Whether the field is groupable in the UI.",
			Optional:    true,
		},
		"is_hidden": schema.BoolAttribute{
			Description: "Whether the field is hidden in the UI.",
			Optional:    true,
		},
		"is_hidden_during_create": schema.BoolAttribute{
			Description: "Whether the field is hidden in the UI during creation.",
			Optional:    true,
		},
		"is_read_only": schema.BoolAttribute{
			Description: "Whether the field is read-only in the UI.",
			Optional:    true,
		},
		"is_required": schema.BoolAttribute{
			Description: "Whether the field is mandatory in the UI.",
			Optional:    true,
		},
		"is_shown_in_summary": schema.BoolAttribute{
			Description: "Whether the field is shown in the UI summary view.",
			Optional:    true,
		},
		"is_sortable": schema.BoolAttribute{
			Description: "Whether the field is sortable in the UI.",
			Optional:    true,
		},
		"list_view": schema.SingleNestedAttribute{
			Attributes:  schemaFieldListViewUIMetadataSchema.Attributes,
			Description: "List view UI hint overrides.",
			Optional:    true,
		},
		"order": schema.Int32Attribute{
			Description: "Order in which field is shown.",
			Optional:    true,
		},
		"ordinal": schema.StringAttribute{
			Description: "Relative lexicographic order in which the field is shown.",
			Optional:    true,
		},
		"placeholder": schema.StringAttribute{
			Description: "A placeholder for the field.",
			Optional:    true,
		},
		"renderer_hint": schema.StringAttribute{
			Description: "Renderer hint for the field.",
			Optional:    true,
		},
		"replace_with": schema.StringAttribute{
			Description: "Name of the field whose value will be used to replace this field's value.",
			Optional:    true,
		},
		"rich_text_metadata": schema.SingleNestedAttribute{
			Attributes:  schemaRichTextMetadataSchema.Attributes,
			Description: "Metadata for rich text field.",
			Optional:    true,
		},
		"search_query": schema.StringAttribute{
			Description: "Templatized search query to be used when rendering dropdown options for id fields.",
			Optional:    true,
		},
		"summary_view": schema.SingleNestedAttribute{
			Attributes:  schemaFieldSummaryViewUIMetadataSchema.Attributes,
			Description: "Summary view UI hint overrides.",
			Optional:    true,
		},
		"tooltip": schema.StringAttribute{
			Description: "Tooltip for the field.",
			Optional:    true,
		},
		"unit": schema.StringAttribute{
			Description: "Unit of measurment.",
			Optional:    true,
		},
		"use_shorthand_notation": schema.BoolAttribute{
			Description: "Whether to use shorthand notation (only applicable for number fields).",
			Optional:    true,
		},
	},
	Description: "The schema of ui specific fields.",
}

var schemaFieldUnitMetadataSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"class": schema.StringAttribute{
			Description: "Class of the unit.",
			Optional:    true,
			Validators:  []validator.String{stringvalidator.OneOf("time")},
		},
		"value": schema.StringAttribute{
			Description: "Unit value within the selected class.",
			Optional:    true,
			Validators:  []validator.String{stringvalidator.OneOf("days", "hours", "milliseconds", "minutes", "seconds")},
		},
	},
	Description: "Unit in which a field value is stored.",
}

var schemaFieldWorkflowMetadataSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"default_values_are_populated": schema.BoolAttribute{
			Description: "Whether default values should be populated for the field in workflows.",
			Optional:    true,
		},
		"keyring_references_are_allowed": schema.BoolAttribute{
			Description: "Whether keyring references are allowed for the field in workflows.",
			Optional:    true,
		},
		"variable_references_are_disabled": schema.BoolAttribute{
			Description: "Whether variable references are disabled for the field in workflows.",
			Optional:    true,
		},
	},
	Description: "Workflow-specific metadata for a field.",
}

var schemaIDAllowedValueSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"is_deprecated": schema.BoolAttribute{
			Description: "Whether the value is deprecated.",
			Optional:    true,
		},
		"value_id": schema.StringAttribute{
			CustomType:  common.DONType{},
			Description: "The DON ID of the allowed value.",
			Optional:    true,
		},
	},
}

var schemaIDFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"allowed_values": schema.ListNestedAttribute{
			Description:  "List of allowed values with deprecation info.",
			NestedObject: schema.NestedAttributeObject{Attributes: schemaIDAllowedValueSchema.Attributes},
			Optional:     true,
		},
		"default_value_id": schema.StringAttribute{
			CustomType:  common.DONType{},
			Description: "Default value.",
			Optional:    true,
		},
		"id_type": schema.ListAttribute{
			Description: "Object ID types. Required when field type is ID.",
			ElementType: types.StringType,
			Optional:    true,
		},
	}),
}

var schemaIDListFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"allowed_values": schema.ListNestedAttribute{
			Description:  "List of allowed values with deprecation info.",
			NestedObject: schema.NestedAttributeObject{Attributes: schemaIDAllowedValueSchema.Attributes},
			Optional:     true,
		},
		"default_value_ids": schema.ListAttribute{
			Description: "Default value.",
			ElementType: common.DONType{},
			Optional:    true,
		},
		"id_type": schema.ListAttribute{
			Description: "Object ID types. Required when field type is ID.",
			ElementType: types.StringType,
			Optional:    true,
		},
	}),
}

var schemaIntFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"default_value": schema.Int64Attribute{
			Description: "Default value.",
			Optional:    true,
		},
		"gt": schema.Int64Attribute{
			Description: "The minimum value for the integer (exclusive).",
			Optional:    true,
		},
		"gte": schema.Int64Attribute{
			Description: "The minimum value for the integer (inclusive).",
			Optional:    true,
		},
		"lt": schema.Int64Attribute{
			Description: "The maximum value for the integer (exclusive).",
			Optional:    true,
		},
		"lte": schema.Int64Attribute{
			Description: "The maximum value for the integer (inclusive).",
			Optional:    true,
		},
	}),
}

var schemaIntListFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"default_value": schema.ListAttribute{
			Description: "Default value.",
			ElementType: types.Int64Type,
			Optional:    true,
		},
		"gt": schema.Int64Attribute{
			Description: "The minimum value for the integer (exclusive).",
			Optional:    true,
		},
		"gte": schema.Int64Attribute{
			Description: "The minimum value for the integer (inclusive).",
			Optional:    true,
		},
		"lt": schema.Int64Attribute{
			Description: "The maximum value for the integer (exclusive).",
			Optional:    true,
		},
		"lte": schema.Int64Attribute{
			Description: "The maximum value for the integer (inclusive).",
			Optional:    true,
		},
	}),
}

var schemaJsonValueFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"default_value": schema.StringAttribute{
			CustomType:  jsontypes.NormalizedType{},
			Description: "Default value.",
			Optional:    true,
		},
	}),
}

var schemaJsonValueListFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"default_value": schema.ListAttribute{
			Description: "Default value.",
			ElementType: jsontypes.NormalizedType{},
			Optional:    true,
		},
	}),
}

var schemaRichTextFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"contains": schema.StringAttribute{
			Description: "The contained substring.",
			Optional:    true,
		},
		"default_value": schema.StringAttribute{
			Description: "Default value.",
			Optional:    true,
		},
		"eq_len": schema.Int64Attribute{
			Description: "The exact string length.",
			Optional:    true,
		},
		"mask": schema.SingleNestedAttribute{
			Attributes:  schemaFieldMaskMetadataUnstructuredTypeSchema.Attributes,
			Description: "Mask related fields.",
			Optional:    true,
		},
		"max_len": schema.Int64Attribute{
			Description: "The maximum string length.",
			Optional:    true,
		},
		"min_len": schema.Int64Attribute{
			Description: "The minimum string length.",
			Optional:    true,
		},
		"pattern": schema.StringAttribute{
			Description: "The string pattern (regular expression).",
			Optional:    true,
		},
		"prefix": schema.StringAttribute{
			Description: "The string prefix.",
			Optional:    true,
		},
		"suffix": schema.StringAttribute{
			Description: "The string suffix.",
			Optional:    true,
		},
	}),
}

var schemaRichTextListFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"contains": schema.StringAttribute{
			Description: "The contained substring.",
			Optional:    true,
		},
		"default_value": schema.ListAttribute{
			Description: "Default value.",
			ElementType: types.StringType,
			Optional:    true,
		},
		"eq_len": schema.Int64Attribute{
			Description: "The exact string length.",
			Optional:    true,
		},
		"mask": schema.SingleNestedAttribute{
			Attributes:  schemaFieldMaskMetadataUnstructuredTypeSchema.Attributes,
			Description: "Mask related fields.",
			Optional:    true,
		},
		"max_len": schema.Int64Attribute{
			Description: "The maximum string length.",
			Optional:    true,
		},
		"min_len": schema.Int64Attribute{
			Description: "The minimum string length.",
			Optional:    true,
		},
		"pattern": schema.StringAttribute{
			Description: "The string pattern (regular expression).",
			Optional:    true,
		},
		"prefix": schema.StringAttribute{
			Description: "The string prefix.",
			Optional:    true,
		},
		"suffix": schema.StringAttribute{
			Description: "The string suffix.",
			Optional:    true,
		},
	}),
}

var schemaRichTextMetadataSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"code_editor_config": schema.SingleNestedAttribute{
			Attributes:  schemaCodeEditorConfigSchema.Attributes,
			Description: "Configuration for the code editor.",
			Optional:    true,
		},
	},
	Description: "Metadata for rich text field.",
}

var schemaStructFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"default_value": schema.StringAttribute{
			CustomType:  jsontypes.NormalizedType{},
			Description: "Default value.",
			Optional:    true,
		},
	}),
}

var schemaStructListFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"default_value": schema.ListAttribute{
			Description: "Default value.",
			ElementType: jsontypes.NormalizedType{},
			Optional:    true,
		},
	}),
}

var schemaTextFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"contains": schema.StringAttribute{
			Description: "The contained substring.",
			Optional:    true,
		},
		"default_value": schema.StringAttribute{
			Description: "Default value.",
			Optional:    true,
		},
		"eq_len": schema.Int64Attribute{
			Description: "The exact string length.",
			Optional:    true,
		},
		"mask": schema.SingleNestedAttribute{
			Attributes:  schemaFieldMaskMetadataUnstructuredTypeSchema.Attributes,
			Description: "Mask related fields.",
			Optional:    true,
		},
		"max_len": schema.Int64Attribute{
			Description: "The maximum string length.",
			Optional:    true,
		},
		"min_len": schema.Int64Attribute{
			Description: "The minimum string length.",
			Optional:    true,
		},
		"pattern": schema.StringAttribute{
			Description: "The string pattern (regular expression).",
			Optional:    true,
		},
		"prefix": schema.StringAttribute{
			Description: "The string prefix.",
			Optional:    true,
		},
		"suffix": schema.StringAttribute{
			Description: "The string suffix.",
			Optional:    true,
		},
	}),
}

var schemaTextListFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"contains": schema.StringAttribute{
			Description: "The contained substring.",
			Optional:    true,
		},
		"default_value": schema.ListAttribute{
			Description: "Default value.",
			ElementType: types.StringType,
			Optional:    true,
		},
		"eq_len": schema.Int64Attribute{
			Description: "The exact string length.",
			Optional:    true,
		},
		"mask": schema.SingleNestedAttribute{
			Attributes:  schemaFieldMaskMetadataUnstructuredTypeSchema.Attributes,
			Description: "Mask related fields.",
			Optional:    true,
		},
		"max_len": schema.Int64Attribute{
			Description: "The maximum string length.",
			Optional:    true,
		},
		"min_len": schema.Int64Attribute{
			Description: "The minimum string length.",
			Optional:    true,
		},
		"pattern": schema.StringAttribute{
			Description: "The string pattern (regular expression).",
			Optional:    true,
		},
		"prefix": schema.StringAttribute{
			Description: "The string prefix.",
			Optional:    true,
		},
		"suffix": schema.StringAttribute{
			Description: "The string suffix.",
			Optional:    true,
		},
	}),
}

var schemaTimestampFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"default_value": schema.StringAttribute{
			Description: "Default value.",
			Optional:    true,
		},
	}),
}

var schemaTimestampListFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"default_value": schema.ListAttribute{
			Description: "Default value.",
			ElementType: types.StringType,
			Optional:    true,
		},
	}),
}

var schemaTokensFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"contains": schema.StringAttribute{
			Description: "The contained substring.",
			Optional:    true,
		},
		"default_value": schema.StringAttribute{
			Description: "Default value.",
			Optional:    true,
		},
		"eq_len": schema.Int64Attribute{
			Description: "The exact string length.",
			Optional:    true,
		},
		"mask": schema.SingleNestedAttribute{
			Attributes:  schemaFieldMaskMetadataStructuredTypeSchema.Attributes,
			Description: "Mask related fields.",
			Optional:    true,
		},
		"max_len": schema.Int64Attribute{
			Description: "The maximum string length.",
			Optional:    true,
		},
		"min_len": schema.Int64Attribute{
			Description: "The minimum string length.",
			Optional:    true,
		},
		"pattern": schema.StringAttribute{
			Description: "The string pattern (regular expression).",
			Optional:    true,
		},
		"prefix": schema.StringAttribute{
			Description: "The string prefix.",
			Optional:    true,
		},
		"suffix": schema.StringAttribute{
			Description: "The string suffix.",
			Optional:    true,
		},
	}),
}

var schemaTokensListFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"contains": schema.StringAttribute{
			Description: "The contained substring.",
			Optional:    true,
		},
		"default_value": schema.ListAttribute{
			Description: "Default value.",
			ElementType: types.StringType,
			Optional:    true,
		},
		"eq_len": schema.Int64Attribute{
			Description: "The exact string length.",
			Optional:    true,
		},
		"mask": schema.SingleNestedAttribute{
			Attributes:  schemaFieldMaskMetadataStructuredTypeSchema.Attributes,
			Description: "Mask related fields.",
			Optional:    true,
		},
		"max_len": schema.Int64Attribute{
			Description: "The maximum string length.",
			Optional:    true,
		},
		"min_len": schema.Int64Attribute{
			Description: "The minimum string length.",
			Optional:    true,
		},
		"pattern": schema.StringAttribute{
			Description: "The string pattern (regular expression).",
			Optional:    true,
		},
		"prefix": schema.StringAttribute{
			Description: "The string prefix.",
			Optional:    true,
		},
		"suffix": schema.StringAttribute{
			Description: "The string suffix.",
			Optional:    true,
		},
	}),
}

var schemaUenumFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"allowed_values": schema.ListNestedAttribute{
			Description:  "Allowed values for the field.",
			NestedObject: schema.NestedAttributeObject{Attributes: schemaFieldUenumValueSchema.Attributes},
			Required:     true,
		},
		"default_value": schema.Int64Attribute{
			Description: "Default value.",
			Optional:    true,
		},
	}),
}

var schemaUenumListFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(map[string]schema.Attribute{
		"allowed_values": schema.ListNestedAttribute{
			Description:  "Allowed values for the field.",
			NestedObject: schema.NestedAttributeObject{Attributes: schemaFieldUenumValueSchema.Attributes},
			Required:     true,
		},
		"default_value": schema.ListAttribute{
			Description: "Default value.",
			ElementType: types.Int64Type,
			Optional:    true,
		},
	}),
}

var schemaUnknownFieldDescriptorSchema = schema.Schema{
	Attributes: fieldDescriptorAttributes(nil),
}

var schemaViewOverrideSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"decimal_places": schema.Int32Attribute{
			Description: "Number of decimal places to show. Only applicable for number fields.",
			Optional:    true,
		},
		"display_name": schema.StringAttribute{
			Description: "The display name of the field.",
			Optional:    true,
		},
		"id_type_restriction": schema.ListAttribute{
			Description: "Allowed object ID types (only ID fields).",
			ElementType: types.StringType,
			Optional:    true,
		},
		"is_groupable": schema.BoolAttribute{
			Description: "Whether the field is groupable in the UI.",
			Optional:    true,
		},
		"is_hidden": schema.BoolAttribute{
			Description: "Whether the field is hidden in the UI.",
			Optional:    true,
		},
		"is_required": schema.BoolAttribute{
			Description: "Whether the field is mandatory.",
			Optional:    true,
		},
		"order": schema.Int32Attribute{
			Description: "Relative order in which the field is shown.",
			Optional:    true,
		},
		"ordinal": schema.StringAttribute{
			Description: "Relative lexicographic order in which the field is shown.",
			Optional:    true,
		},
		"placeholder": schema.StringAttribute{
			Description: "A placeholder for the field.",
			Optional:    true,
		},
		"search_query": schema.StringAttribute{
			Description: "Templatized search query to be used when rendering dropdown options for id fields.",
			Optional:    true,
		},
		"tooltip": schema.StringAttribute{
			Description: "Tooltip for the field.",
			Optional:    true,
		},
		"use_shorthand_notation": schema.BoolAttribute{
			Description: "Whether to use shorthand notation. Example, 1K instead of 1000. Only applicable for number fields.",
			Optional:    true,
		},
		"view_name": schema.StringAttribute{
			Description: "The name of the view.",
			Optional:    true,
		},
	},
	Description: "UI hint overrides for a view.",
}

func fieldDescriptorAttributes(specificAttributes map[string]schema.Attribute) map[string]schema.Attribute {
	attributes := map[string]schema.Attribute{
		"data_name": schema.StringAttribute{
			Description: "Name of the field as present in the data.",
			Optional:    true,
		},
		"description": schema.StringAttribute{
			Description: "Description of the field.",
			Optional:    true,
		},
		"gateway": schema.SingleNestedAttribute{
			Attributes:  schemaFieldGatewayMetadataSchema.Attributes,
			Description: "Gateway realted fields.",
			Optional:    true,
		},
		"is_derived": schema.BoolAttribute{
			Description: "Whether this field is derived (computed by the system and not settable by users).",
			Optional:    true,
		},
		"is_filterable": schema.BoolAttribute{
			Description: "Whether this field is filterable, groupable and sortable.",
			Optional:    true,
		},
		"is_immutable": schema.BoolAttribute{
			Description: "Whether this field is immutable or not.",
			Optional:    true,
		},
		"is_pii": schema.BoolAttribute{
			Description: "Whether this field can hold Personally Identifiable Information (PII).",
			Optional:    true,
		},
		"is_required": schema.BoolAttribute{
			Description: "Whether this field is required or not.",
			Optional:    true,
		},
		"is_system": schema.BoolAttribute{
			Description: "Whether this field is a system field or not.",
			Optional:    true,
		},
		"mfz": schema.SingleNestedAttribute{
			Attributes:  schemaFieldMfzMetadataSchema.Attributes,
			Description: "MFZ related fields.",
			Optional:    true,
		},
		"name": schema.StringAttribute{
			Description: "Name of the field.",
			Required:    true,
		},
		"oasis": schema.SingleNestedAttribute{
			Attributes:  schemaFieldOasisMetadataSchema.Attributes,
			Description: "Oasis related fields.",
			Optional:    true,
		},
		"origin": schema.StringAttribute{
			Description: "Type this field is from.",
			Optional:    true,
		},
		"ui": schema.SingleNestedAttribute{
			Attributes:  schemaFieldUIMetadataSchema.Attributes,
			Description: "UI related fields.",
			Optional:    true,
		},
		"unit": schema.SingleNestedAttribute{
			Attributes:  schemaFieldUnitMetadataSchema.Attributes,
			Description: "Unit in which the field value is stored.",
			Optional:    true,
		},
	}
	maps.Copy(attributes, specificAttributes)
	return attributes
}
