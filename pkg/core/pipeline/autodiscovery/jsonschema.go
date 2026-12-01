package autodiscovery

import (
	"strings"

	jschema "github.com/invopop/jsonschema"
	"github.com/updatecli/updatecli/pkg/core/jsonschema"
)

// JSONSchema implements the json schema interface to generate the "condition" jsonschema.
func (CrawlersConfig) JSONSchema() *jschema.Schema {
	type CrawlersConfigAlias CrawlersConfig

	schema := jsonschema.AppendMapToJsonSchema(
		CrawlersConfigAlias{},
		GetAutodiscoverySpecsMapping())

	appendVariantSpecToCrawlerSchemas(schema)

	return schema
}

// appendVariantSpecToCrawlerSchemas adds the settings shared by every crawler to each crawler schema:
// "postcommand" to all of them, and the variant settings, such as "tracks", to all but the WASM plugin one.
func appendVariantSpecToCrawlerSchemas(schema *jschema.Schema) {
	if schema == nil || schema.Properties == nil {
		return
	}

	variantSchema := jsonschema.AppendMapToJsonSchema(VariantSpec{}, nil)
	if variantSchema == nil || variantSchema.Properties == nil {
		return
	}

	// Crawlers without "age" reject it in tracks, so their schema doesn't offer it.
	variantSchemaWithoutAge := jsonschema.AppendMapToJsonSchema(VariantSpec{}, nil)
	if tracks, ok := variantSchemaWithoutAge.Properties.Get(tracksKey); ok && tracks != nil &&
		tracks.Items != nil && tracks.Items.Properties != nil {
		tracks.Items.Properties.Delete(ageKey)
	}

	postCommandSchema := jsonschema.AppendMapToJsonSchema(PostCommandSpec{}, nil)

	for pair := schema.Properties.Oldest(); pair != nil; pair = pair.Next() {
		if pair.Value != nil && pair.Value.Properties != nil && postCommandSchema != nil && postCommandSchema.Properties != nil {
			for postPair := postCommandSchema.Properties.Oldest(); postPair != nil; postPair = postPair.Next() {
				pair.Value.Properties.Set(postPair.Key, postPair.Value)
			}
		}

		if pair.Key == pluginCrawlerKind || strings.HasSuffix(pair.Key, ".wasm") {
			continue
		}

		crawlerSchema := pair.Value
		if crawlerSchema == nil || crawlerSchema.Properties == nil {
			continue
		}

		variantSchema := variantSchema
		if !crawlerSupports(pair.Key, ageKey) {
			variantSchema = variantSchemaWithoutAge
		}

		for variantPair := variantSchema.Properties.Oldest(); variantPair != nil; variantPair = variantPair.Next() {
			crawlerSchema.Properties.Set(variantPair.Key, variantPair.Value)
		}
	}
}
