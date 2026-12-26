// Copyright 2026, Pulumi Corporation.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package converter

import (
	"strings"
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/hashicorp/hcl/v2/hclwrite"
	sdkschema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/pulumi/pulumi-hcl/tests/testutil/schemaloader"
	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfbridge"
	shimv2 "github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfshim/sdk-v2"
	pclsyntax "github.com/pulumi/pulumi/pkg/v3/codegen/hcl2/syntax"
	"github.com/pulumi/pulumi/pkg/v3/codegen/pcl"
	"github.com/pulumi/pulumi/pkg/v3/codegen/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ejectMaxItemsOne converts the resources and outputs in body to PCL against
// a bridged provider whose `test_thing` resource has MaxItems=1 fields:
//
//   - `tags`, a list attribute of strings that the bridge flattens to a string;
//   - `items`, a list of blocks, each with `inner`, a MaxItems=1 block.
//
// It checks that the PCL binds and returns it.
func ejectMaxItemsOne(t *testing.T, body string) string {
	t.Helper()

	sdk := &sdkschema.Provider{ResourcesMap: map[string]*sdkschema.Resource{
		"test_thing": {Schema: map[string]*sdkschema.Schema{
			"name": {Type: sdkschema.TypeString, Required: true},
			"tags": {
				Type: sdkschema.TypeList, Optional: true, MaxItems: 1,
				Elem: &sdkschema.Schema{Type: sdkschema.TypeString},
			},
			"items": {
				Type: sdkschema.TypeList, Optional: true,
				Elem: &sdkschema.Resource{Schema: map[string]*sdkschema.Schema{
					"key": {Type: sdkschema.TypeString, Optional: true},
					"inner": {
						Type: sdkschema.TypeList, Optional: true, MaxItems: 1,
						Elem: &sdkschema.Resource{Schema: map[string]*sdkschema.Schema{
							"v": {Type: sdkschema.TypeString, Optional: true},
						}},
					},
				}},
			},
		}},
	}}
	require.NoError(t, sdk.InternalValidate())
	info := &tfbridge.ProviderInfo{P: shimv2.NewProvider(sdk), Name: "test", Version: "1.0.0"}

	stringType := schema.TypeSpec{Type: "string"}
	innerRef := schema.TypeSpec{Ref: "#/types/test:index:ThingItemInner"}
	itemsType := schema.TypeSpec{Type: "array", Items: &schema.TypeSpec{Ref: "#/types/test:index:ThingItem"}}
	thingProperties := map[string]schema.PropertySpec{
		"name":  {TypeSpec: stringType},
		"tags":  {TypeSpec: stringType},
		"items": {TypeSpec: itemsType},
	}
	loader := schemaloader.New(t, schema.PackageSpec{
		Name:    "test",
		Version: "1.0.0",
		Types: map[string]schema.ComplexTypeSpec{
			"test:index:ThingItemInner": {ObjectTypeSpec: schema.ObjectTypeSpec{
				Type:       "object",
				Properties: map[string]schema.PropertySpec{"v": {TypeSpec: stringType}},
			}},
			"test:index:ThingItem": {ObjectTypeSpec: schema.ObjectTypeSpec{
				Type: "object",
				Properties: map[string]schema.PropertySpec{
					"key":   {TypeSpec: stringType},
					"inner": {TypeSpec: innerRef},
				},
			}},
		},
		Resources: map[string]schema.ResourceSpec{
			"test:index:Thing": {
				InputProperties: thingProperties,
				ObjectTypeSpec:  schema.ObjectTypeSpec{Properties: thingProperties},
			},
		},
	})

	src := []byte(`terraform {
  required_providers {
    test = {
      source  = "pulumi/test"
      version = "1.0.0"
    }
  }
}

` + body)
	f, diags := hclsyntax.ParseConfig(src, "main.tf", hcl.Pos{Line: 1, Column: 1})
	require.False(t, diags.HasErrors(), diags.Error())
	hclBody := f.Body.(*hclsyntax.Body)
	infos := fakeInfoSource{infos: map[string]*tfbridge.ProviderInfo{"test": info}}
	ft, diags := newProjectTransformer(t.Context(), loader, infos, nil,
		[]*hclsyntax.Body{hclBody}, map[string][]byte{"main.tf": src})
	require.False(t, diags.HasErrors(), diags.Error())
	out := hclwrite.NewEmptyFile()
	diags, err := ft.emitFile(t.Context(), src, "main.tf", hclBody, out.Body(), nil)
	require.NoError(t, err)
	require.False(t, diags.HasErrors(), diags.Error())

	pp := string(out.Bytes())
	parser := pclsyntax.NewParser()
	require.NoError(t, parser.ParseFile(strings.NewReader(pp), "main.pp"))
	require.False(t, parser.Diagnostics.HasErrors(), parser.Diagnostics.Error())
	_, bindDiags, err := pcl.BindProgram(parser.Files, loader)
	require.NoErrorf(t, err, "the PCL does not bind:\n%s", pp)
	require.False(t, bindDiags.HasErrors(), bindDiags.Error())
	return pp
}

// TestEjectMaxItemsOneAttributeValue checks the value that HCL assigns to a
// MaxItems=1 list attribute. HCL assigns a list, and the bridge flattens the
// attribute to its one element, so every list becomes that element.
func TestEjectMaxItemsOneAttributeValue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		value    string
		expected string
	}{
		{"list literal", `["a"]`, `"a"`},
		{"empty list literal", `[]`, `null`},
		{"null", `null`, `null`},
		{"local", `local.tag_list`, `singleOrNone(tag_list)`},
		{"variable", `var.tag_var`, `singleOrNone(tag_var)`},
		{"function call", `split(",", "a")`, `singleOrNone(split(",", "a"))`},
		{"reference to a MaxItems=1 attribute", `test_thing.source.tags`, `source.tags`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			pp := ejectMaxItemsOne(t, `variable "tag_var" {
  type    = list(string)
  default = ["a"]
}

locals {
  tag_list = ["a"]
}

resource "test_thing" "source" {
  name = "source"
  tags = ["a"]
}

resource "test_thing" "thing" {
  name = "thing"
  tags = `+tt.value+`
}
`)
			assert.Contains(t, pp, `resource "thing" "test:index:Thing" {
  name = "thing"
  tags = `+tt.expected+`
`)
		})
	}
}
