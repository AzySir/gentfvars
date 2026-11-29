package main

import (
	"bytes"
	"fmt"
	"sort"
	"strings"

	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/zclconf/go-cty/cty"
	ctyjson "github.com/zclconf/go-cty/cty/json"
)

// outputPath maps a JSON input path to the sibling .tfvars path.
// "filename.json" becomes "filename.tfvars" in the same directory.
func outputPath(jsonPath string) (string, error) {
	if !strings.HasSuffix(strings.ToLower(jsonPath), ".json") {
		return "", fmt.Errorf("%q must be a path ending in .json", jsonPath)
	}
	return jsonPath[:len(jsonPath)-len(".json")] + ".tfvars", nil
}

// jsonToHCL converts a JSON object into HCL attribute syntax for a .tfvars
// file. Rendering uses hclwrite.
func jsonToHCL(src []byte) ([]byte, error) {
	src = bytes.TrimSpace(src)
	if len(src) == 0 {
		return nil, fmt.Errorf("JSON file is empty")
	}

	ty, err := ctyjson.ImpliedType(src)
	if err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	val, err := ctyjson.Unmarshal(src, ty)
	if err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	if val.IsNull() || (!val.Type().IsObjectType() && !val.Type().IsMapType()) {
		return nil, fmt.Errorf("JSON root must be an object so it can be written as .tfvars attributes")
	}

	keys := make([]string, 0, val.LengthInt())
	values := make(map[string]cty.Value, val.LengthInt())
	for it := val.ElementIterator(); it.Next(); {
		keyVal, attrVal := it.Element()
		key := keyVal.AsString()
		if !hclsyntax.ValidIdentifier(key) {
			return nil, fmt.Errorf("JSON object key %q is not a valid HCL identifier", key)
		}
		keys = append(keys, key)
		values[key] = attrVal
	}
	sort.Strings(keys)

	file := hclwrite.NewEmptyFile()
	body := file.Body()
	for _, key := range keys {
		body.SetAttributeRaw(key, tokensForJSONValue(values[key]))
	}
	return hclwrite.Format(file.Bytes()), nil
}

// tokensForJSONValue renders a cty value as HCL tokens. Object and map keys
// are emitted in sorted order so repeated runs produce the same file.
func tokensForJSONValue(val cty.Value) hclwrite.Tokens {
	ty := val.Type()
	switch {
	case val.IsNull() || ty.IsPrimitiveType():
		return hclwrite.TokensForValue(val)
	case ty.IsListType() || ty.IsSetType() || ty.IsTupleType():
		elems := make([]hclwrite.Tokens, 0, val.LengthInt())
		for it := val.ElementIterator(); it.Next(); {
			_, elem := it.Element()
			elems = append(elems, tokensForJSONValue(elem))
		}
		return hclwrite.TokensForTuple(elems)
	case ty.IsMapType() || ty.IsObjectType():
		keys := make([]string, 0, val.LengthInt())
		values := make(map[string]cty.Value, val.LengthInt())
		for it := val.ElementIterator(); it.Next(); {
			keyVal, attrVal := it.Element()
			key := keyVal.AsString()
			keys = append(keys, key)
			values[key] = attrVal
		}
		sort.Strings(keys)

		attrs := make([]hclwrite.ObjectAttrTokens, len(keys))
		for i, key := range keys {
			var name hclwrite.Tokens
			if hclsyntax.ValidIdentifier(key) {
				name = hclwrite.TokensForIdentifier(key)
			} else {
				name = hclwrite.TokensForValue(cty.StringVal(key))
			}
			attrs[i] = hclwrite.ObjectAttrTokens{
				Name:  name,
				Value: tokensForJSONValue(values[key]),
			}
		}
		return hclwrite.TokensForObject(attrs)
	default:
		return hclwrite.TokensForValue(val)
	}
}
