/*
 * Copyright (c) 2026 DevRev, Inc. All rights reserved.
 */

package common

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/attr/xattr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

type DONType struct {
	basetypes.StringType
}

var _ basetypes.StringTypable = (*DONType)(nil)

func (DONType) String() string {
	return "devrev.DONType"
}

func (DONType) Equal(other attr.Type) bool {
	_, ok := other.(DONType)
	return ok
}

func (DONType) ValueType(context.Context) attr.Value {
	return DONValue{}
}

func (DONType) ValueFromString(_ context.Context, value basetypes.StringValue) (basetypes.StringValuable, diag.Diagnostics) {
	return DONValue{StringValue: value}, nil
}

func (t DONType) ValueFromTerraform(ctx context.Context, value tftypes.Value) (attr.Value, error) {
	converted, err := t.StringType.ValueFromTerraform(ctx, value)
	if err != nil {
		return nil, err
	}
	return DONValue{
		StringValue: converted.(basetypes.StringValue),
	}, nil
}

type DONValue struct {
	basetypes.StringValue
}

var (
	_ basetypes.StringValuable    = (*DONValue)(nil)
	_ xattr.ValidateableAttribute = (*DONValue)(nil)
)

func (DONValue) Type(context.Context) attr.Type {
	return DONType{}
}

func (v DONValue) Equal(other attr.Value) bool {
	converted, ok := other.(DONValue)
	return ok && v.StringValue.Equal(converted.StringValue)
}

func (v DONValue) ValidateAttribute(_ context.Context, req xattr.ValidateAttributeRequest, res *xattr.ValidateAttributeResponse) {
	if v.IsNull() || v.IsUnknown() {
		return
	}
	if value := v.ValueString(); !strings.HasPrefix(value, "don:") {
		res.Diagnostics.AddAttributeError(req.Path, "Invalid ID", fmt.Sprintf("expected an ID starting with \"don:\", got %q", value))
	}
}
