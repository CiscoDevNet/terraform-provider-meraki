// Copyright © 2024 Cisco Systems, Inc. and its affiliates.
// All rights reserved.
//
// Licensed under the Mozilla Public License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://mozilla.org/MPL/2.0/
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// SPDX-License-Identifier: MPL-2.0

//go:build ignore

package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/CiscoDevNet/terraform-provider-meraki/gen/yamlconfig"
	"github.com/tidwall/gjson"
	"gopkg.in/yaml.v3"

	"golang.org/x/exp/maps"
)

const specPath = "./gen/models/spec3.json"
const betaSpecPath = "./gen/models/beta_spec3.json"
const definitionsPath = "./gen/definitions/"

// errEndpointNotFound is returned when the endpoint exists in neither spec
var errEndpointNotFound = errors.New("failed to find endpoint in spec")

var usePutSchema = [...]string{"/networks/{networkId}/appliance/vlans/{vlanId}"}

const usage = `
Usage: go run gen/definition.go [-early-access] <endpoint> <resource_name>
       go run gen/definition.go -a

Arguments:
  endpoint      The specific endpoint that is to be converted to generator specification
  resource_name The name that will be given to the resource

Flags:
  -a             Update all existing definitions from the OpenAPI spec
  -early-access  Use the beta spec for the endpoint

Example:
  go run gen/definition.go "/networks/{networkId}/groupPolicies/{groupPolicyId}" "Network Group Policy"`

const orgPrerequisites = `
data "meraki_organization" "test" {
  name = var.test_org
}
`

const networkPrerequisites = `
data "meraki_organization" "test" {
  name = var.test_org
}
resource "meraki_network" "test" {
  organization_id = data.meraki_organization.test.id
  name            = var.test_network
  product_types   = ["switch", "wireless", "appliance", "sensor", "camera"]
}
`

const devicePrerequisites = `
data "meraki_organization" "test" {
  name = var.test_org
}
resource "meraki_network" "test" {
  organization_id = data.meraki_organization.test.id
  name            = var.test_network
  product_types   = ["switch", "wireless", "appliance", "sensor", "camera"]
}
resource "meraki_network_device_claim" "test" {
  network_id = meraki_network.test.id
  serials    = [var.test_switch_1_serial]
}
`

const smPrerequisites = `
data "meraki_organization" "test" {
  name = var.test_org
}
resource "meraki_network" "test" {
  organization_id = data.meraki_organization.test.id
  name            = var.test_network
  product_types   = ["systemsManager"]
}
`

func P[T any](v T) *T {
	return &v
}

func main() {
	log.SetFlags(0)
	updateAll := flag.Bool("a", false, "")
	earlyAccess := flag.Bool("early-access", false, "")
	flag.Usage = func() { fmt.Fprintln(os.Stderr, usage) }
	flag.Parse()
	if (*updateAll && flag.NArg() != 0) || (!*updateAll && flag.NArg() != 2) {
		flag.Usage()
		log.Fatalf("Error: failed to parse arguments")
	}

	spec, betaSpec, err := loadSpecs()
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	if *updateAll {
		err = updateDefinitions(spec, betaSpec)
		if err != nil {
			log.Fatalf("Error: %v", err)
		}
		return
	}

	endpointPath := flag.Arg(0)
	resourceName := flag.Arg(1)
	err = generateDefinition(spec, betaSpec, endpointPath, resourceName, *earlyAccess)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
}

// updateDefinitions refreshes all existing definitions from the OpenAPI specs
func updateDefinitions(spec, betaSpec interface{}) error {
	files, _ := os.ReadDir(definitionsPath)
	for _, filename := range files {
		path := filepath.Join(definitionsPath, filename.Name())
		fileBytes, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read %q: %w", path, err)
		}

		config, err := yamlconfig.NewYamlConfig(fileBytes)
		if err != nil {
			return fmt.Errorf("failed to parse %q: %w", path, err)
		}

		if config.SpecEndpoint == "" {
			continue
		}

		err = generateDefinition(spec, betaSpec, config.SpecEndpoint, config.Name, config.EarlyAccess)
		// Endpoints missing from the pinned specs (e.g. added in a newer
		// spec, or removed from the API) don't fail the whole update
		if errors.Is(err, errEndpointNotFound) {
			log.Printf("WARNING: definition '%s' not updated: %v", config.Name, err)
		} else if err != nil {
			return fmt.Errorf("failed to update definition '%s': %w", config.Name, err)
		}
	}
	return nil
}

func loadSpecs() (spec, betaSpec interface{}, err error) {
	spec, err = loadSpec(specPath)
	if err != nil {
		return nil, nil, err
	}
	betaSpec, err = loadSpec(betaSpecPath)
	if err != nil {
		return nil, nil, err
	}
	return spec, betaSpec, nil
}

func loadSpec(path string) (interface{}, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read OpenAPI spec %q: %w", path, err)
	}
	var spec interface{}
	if strings.HasSuffix(path, ".json") {
		err = json.Unmarshal(data, &spec)
	} else {
		err = yaml.Unmarshal(data, &spec)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to parse OpenAPI spec %q: %w", path, err)
	}
	return spec, nil
}

func generateDefinition(spec, betaSpec interface{}, endpointPath, resourceName string, earlyAccess bool) error {
	config := yamlconfig.YamlConfigP{}
	urlResult, err := parseUrl(endpointPath, spec, betaSpec, earlyAccess)
	if err != nil {
		return err
	}

	var example map[string]interface{}
	if e, ok := urlResult.schema["schema"].(map[string]interface{})["example"]; ok {
		example = e.(map[string]interface{})
	} else {
		example = urlResult.schema["example"].([]interface{})[0].(map[string]interface{})
	}
	exampleStr, err := json.Marshal(&example)
	if err != nil {
		return fmt.Errorf("failed to encode example: %w", err)
	}

	if urlResult.resultPath[len(urlResult.resultPath)-1] == '/' {
		urlResult.resultPath = urlResult.resultPath[:len(urlResult.resultPath)-1]
	}
	config.RestEndpoint = &urlResult.resultPath
	config.DocCategory = &urlResult.category
	config.Name = &resourceName
	config.PutCreate = urlResult.putCreate
	config.NoDelete = urlResult.noDelete
	config.GetFromAll = urlResult.getFromAll
	config.NoImport = urlResult.noImport
	config.NoResource = urlResult.noResource
	config.NoDataSource = urlResult.noDataSource
	config.BulkDataSource = urlResult.bulkDataSource
	config.NoUpdate = urlResult.noUpdate
	config.NoRead = urlResult.noRead
	config.TestVariables = urlResult.testVariables
	config.EarlyAccess = urlResult.earlyAccess

	if config.BulkDataSource != nil && *config.BulkDataSource && config.NoDataSource != nil && *config.NoDataSource {
		config.BulkName = config.Name
	}

	attributes := []yamlconfig.YamlConfigAttributeP{}
	for i, r := range urlResult.references {
		attr := yamlconfig.YamlConfigAttributeP{}
		attr.TfName = P(yamlconfig.CamelToSnake(r[1 : len(r)-1]))
		attr.Type = P("String")
		attr.Reference = P(true)
		if !urlResult.hasShortUrl && i == len(urlResult.references)-1 {
			attr.Id = P(true)
		}
		if *attr.TfName == "organization_id" {
			attr.Description = P("Organization ID")
			attr.TestValue = P("data.meraki_organization.test.id")
			attr.Example = P("123456")
		} else if *attr.TfName == "network_id" {
			attr.Description = P("Network ID")
			attr.TestValue = P("meraki_network.test.id")
			attr.Example = P("L_123456")
		} else if *attr.TfName == "serial" {
			attr.Description = P("Device serial")
			attr.TestValue = P("tolist(meraki_network_device_claim.test.serials)[0]")
			attr.Example = P("1234-ABCD-1234")
		} else {
			attr.Description = P("<<Description>>")
			attr.TestValue = P("<<TestValue>>")
			attr.Example = P("<<Example>>")
		}
		attributes = append(attributes, attr)
	}
	required := []string{}
	if r, ok := urlResult.schema["schema"].(map[string]interface{})["required"]; ok {
		required = toStringSlice(r.([]interface{}))
	}
	var rootProperties map[string]interface{}
	if p, ok := urlResult.schema["schema"].(map[string]interface{})["properties"]; ok {
		rootProperties = p.(map[string]interface{})
	} else {
		rootProperties = urlResult.schema["schema"].(map[string]interface{})["items"].(map[string]interface{})["properties"].(map[string]interface{})
	}
	attributes = append(attributes, traverseProperties(rootProperties, []string{}, "", string(exampleStr), required)...)
	config.Attributes = &attributes

	var dataSourceNameQuery *bool
	for _, a := range *config.Attributes {
		if a.ModelName != nil && *a.ModelName == "name" && (a.DataPath == nil || len(*a.DataPath) == 0) && (config.PutCreate == nil || !*config.PutCreate) {
			dataSourceNameQuery = P(true)
			break
		}
	}
	config.DataSourceNameQuery = dataSourceNameQuery

	if urlResult.category == "Systems Manager" && slices.Contains(*config.TestVariables, "test_network") {
		config.TestPrerequisites = P(smPrerequisites)
	} else if slices.Contains(*config.TestVariables, "test_switch_1_serial") {
		config.TestPrerequisites = P(devicePrerequisites)
	} else if slices.Contains(*config.TestVariables, "test_network") {
		config.TestPrerequisites = P(networkPrerequisites)
	} else if slices.Contains(*config.TestVariables, "test_org") {
		config.TestPrerequisites = P(orgPrerequisites)
	}

	outputPath := definitionsPath + yamlconfig.SnakeCase(resourceName) + ".yaml"

	existingConfig := yamlconfig.YamlConfigP{}
	comments := ""
	if yamlFile, err := os.ReadFile(outputPath); err == nil {
		// retain comments at the beginning of the definition file
		scanner := bufio.NewScanner(bytes.NewReader(yamlFile))
		for scanner.Scan() {
			line := scanner.Text()
			if line[0] == '#' {
				comments += line + "\n"
			} else {
				break
			}
		}
		err = yaml.Unmarshal(yamlFile, &existingConfig)
		if err != nil {
			return fmt.Errorf("failed to parse %s: %w", outputPath, err)
		}
	}
	if existingConfig.SpecEndpoint == nil || *existingConfig.SpecEndpoint == "" {
		*&existingConfig.SpecEndpoint = &endpointPath
	}

	if existingConfig.IgnoreAttributes != nil {
		removeIgnoredAttributes(config.Attributes, *existingConfig.IgnoreAttributes)
	}

	// Action definitions never render resource/data-source/import templates regardless of
	// these flags (see the `Action` checks in gen/generator.go), so they're meaningless noise
	// for an action. Drop them from both the freshly-inferred and the existing config (instead
	// of letting them be re-inferred from the spec, or carried forward from a stale file) so
	// re-running this on an existing action definition self-cleans it.
	if existingConfig.Action != nil && *existingConfig.Action {
		config.NoDataSource = nil
		config.NoResource = nil
		config.NoUpdate = nil
		config.NoDelete = nil
		config.NoImport = nil
		config.NoRead = nil
		existingConfig.NoDataSource = nil
		existingConfig.NoResource = nil
		existingConfig.NoUpdate = nil
		existingConfig.NoDelete = nil
		existingConfig.NoImport = nil
		existingConfig.NoRead = nil
	}

	newConfig := yamlconfig.MergeYamlConfig(&existingConfig, &config)

	var yamlBytes bytes.Buffer
	yamlEncoder := yaml.NewEncoder(&yamlBytes)
	yamlEncoder.SetIndent(2)
	err = yamlEncoder.Encode(&newConfig)
	if err != nil {
		return fmt.Errorf("failed to encode definition: %w", err)
	}
	writeString := fmt.Sprint(comments + yamlBytes.String())
	return os.WriteFile(outputPath, []byte(writeString), 0644)
}

func toStringSlice(i []interface{}) []string {
	ret := []string{}
	for _, v := range i {
		ret = append(ret, v.(string))
	}
	return ret
}

var jsonTypes = map[string]string{
	"integer": "Int64",
	"number":  "Float64",
	"boolean": "Bool",
	"string":  "String",
}

type parseUrlResult struct {
	resultPath     string
	references     []string
	category       string
	schema         map[string]interface{}
	putCreate      *bool
	noDelete       *bool
	getFromAll     *bool
	hasShortUrl    bool
	noResource     *bool
	noDataSource   *bool
	bulkDataSource *bool
	noImport       *bool
	noUpdate       *bool
	noRead         *bool
	earlyAccess    *bool
	testVariables  *[]string
}

func parseUrl(url string, spec interface{}, betaSpec interface{}, forceEarlyAccess bool) (parseUrlResult, error) {
	ret := parseUrlResult{}

	shortUrl := ""
	if url[len(url)-1] == '}' {
		parts := strings.Split(url, "/")
		if len(parts) > 0 {
			parts = parts[:len(parts)-1]
		}
		shortUrl = strings.Join(parts, "/")
	}
	if shortUrl != "" {
		ret.hasShortUrl = true
	}

	hasPost := false
	hasShortPost := false
	hasPut := false
	hasShortPut := false
	hasGet := false
	hasShortGet := false
	hasDelete := false
	hasShortDelete := false

	var paths map[string]interface{}
	if forceEarlyAccess {
		paths = betaSpec.(map[string]interface{})["paths"].(map[string]interface{})
	} else {
		paths = spec.(map[string]interface{})["paths"].(map[string]interface{})
	}
	if p, ok := paths[shortUrl]; ok && shortUrl != "" {
		if _, ok := p.(map[string]interface{})["post"]; ok {
			hasShortPost = true
		}
		if _, ok := p.(map[string]interface{})["put"]; ok {
			hasShortPut = true
		}
		if _, ok := p.(map[string]interface{})["get"]; ok {
			hasShortGet = true
		}
		if _, ok := p.(map[string]interface{})["delete"]; ok {
			hasShortDelete = true
		}
	}
	if p, ok := paths[url]; ok {
		if _, ok := p.(map[string]interface{})["post"]; ok {
			hasPost = true
		}
		if _, ok := p.(map[string]interface{})["put"]; ok {
			hasPut = true
		}
		if _, ok := p.(map[string]interface{})["get"]; ok {
			hasGet = true
		}
		if _, ok := p.(map[string]interface{})["delete"]; ok {
			hasDelete = true
		}
	}

	// use beta spec if no endpoint found in the main spec
	if !hasPost && !hasShortPost && !hasPut && !hasShortPut && !hasGet && !hasShortGet && !hasDelete && !hasShortDelete {
		paths = betaSpec.(map[string]interface{})["paths"].(map[string]interface{})
		if p, ok := paths[shortUrl]; ok && shortUrl != "" {
			if _, ok := p.(map[string]interface{})["post"]; ok {
				hasShortPost = true
			}
			if _, ok := p.(map[string]interface{})["put"]; ok {
				hasShortPut = true
			}
			if _, ok := p.(map[string]interface{})["get"]; ok {
				hasShortGet = true
			}
			if _, ok := p.(map[string]interface{})["delete"]; ok {
				hasShortDelete = true
			}
		}
		if p, ok := paths[url]; ok {
			if _, ok := p.(map[string]interface{})["post"]; ok {
				hasPost = true
			}
			if _, ok := p.(map[string]interface{})["put"]; ok {
				hasPut = true
			}
			if _, ok := p.(map[string]interface{})["get"]; ok {
				hasGet = true
			}
			if _, ok := p.(map[string]interface{})["delete"]; ok {
				hasDelete = true
			}
		}
		ret.earlyAccess = P(true)
	}

	if !hasPost && !hasShortPost && !hasPut && !hasShortPut && !hasGet && !hasShortGet && !hasDelete && !hasShortDelete {
		return ret, fmt.Errorf("%w: %q (searched %s and %s)", errEndpointNotFound, url, specPath, betaSpecPath)
	}

	if forceEarlyAccess {
		ret.earlyAccess = P(true)
	}

	if !hasPost && !hasShortPost && (hasPut || hasShortPut) {
		ret.putCreate = P(true)
	}
	if hasShortPost && hasShortGet {
		ret.bulkDataSource = P(true)
	}
	if ret.noResource == nil || !*ret.noResource {
		if !hasGet && hasShortGet {
			ret.getFromAll = P(true)
		}
		if !hasDelete && !hasShortDelete {
			ret.noDelete = P(true)
		}
		if !hasPut && !hasShortPut {
			ret.noUpdate = P(true)
		}
		if !hasGet && !hasShortGet {
			ret.noDataSource = P(true)
			ret.noImport = P(true)
			ret.noRead = P(true)
		}
	}

	if hasShortPost && !slices.Contains(usePutSchema[:], url) {
		ret.schema = paths[shortUrl].(map[string]interface{})["post"].(map[string]interface{})["requestBody"].(map[string]interface{})["content"].(map[string]interface{})["application/json"].(map[string]interface{})
	} else if hasPost && !slices.Contains(usePutSchema[:], url) {
		if p, ok := paths[url].(map[string]interface{})["post"].(map[string]interface{})["requestBody"]; ok {
			ret.schema = p.(map[string]interface{})["content"].(map[string]interface{})["application/json"].(map[string]interface{})
		} else {
			ret.schema = map[string]interface{}{"schema": map[string]interface{}{"example": map[string]interface{}{}, "properties": map[string]interface{}{}}}
		}
	} else if hasShortPut {
		ret.schema = paths[shortUrl].(map[string]interface{})["put"].(map[string]interface{})["requestBody"].(map[string]interface{})["content"].(map[string]interface{})["application/json"].(map[string]interface{})
	} else if hasPut {
		ret.schema = paths[url].(map[string]interface{})["put"].(map[string]interface{})["requestBody"].(map[string]interface{})["content"].(map[string]interface{})["application/json"].(map[string]interface{})
	} else if hasShortGet {
		ret.schema = paths[shortUrl].(map[string]interface{})["get"].(map[string]interface{})["responses"].(map[string]interface{})["200"].(map[string]interface{})["content"].(map[string]interface{})["application/json"].(map[string]interface{})
		ret.noResource = P(true)
	} else if hasGet {
		ret.schema = paths[url].(map[string]interface{})["get"].(map[string]interface{})["responses"].(map[string]interface{})["200"].(map[string]interface{})["content"].(map[string]interface{})["application/json"].(map[string]interface{})
		ret.noResource = P(true)
		if _, ok := ret.schema["schema"].(map[string]interface{})["items"]; ok {
			ret.bulkDataSource = P(true)
			ret.noDataSource = P(true)
		}
	}

	r := regexp.MustCompile(`{[a-zA-Z]+}`)
	parts := r.Split(url, -1)
	ids := r.FindAllString(url, -1)
	if ret.hasShortUrl {
		ret.resultPath = strings.Join(parts[:len(parts)-1], "%v")
		ret.references = ids[:len(ids)-1]
	} else {
		ret.resultPath = strings.Join(parts, "%v")
		ret.references = ids
	}
	// Derive category from URL
	if strings.Contains(parts[0], "/organizations") {
		ret.category = "Organizations"
	} else if strings.Contains(parts[0], "/networks") {
		ret.category = "Networks"
	} else if strings.Contains(parts[0], "/devices") {
		ret.category = "Devices"
	}
	if len(parts) > 1 {
		if strings.Contains(parts[1], "/switch") {
			ret.category = "Switches"
		} else if strings.Contains(parts[1], "/wireless") {
			ret.category = "Wireless"
		} else if strings.Contains(parts[1], "/appliance") {
			ret.category = "Appliances"
		} else if strings.Contains(parts[1], "/camera") {
			ret.category = "Cameras"
		} else if strings.Contains(parts[1], "/cellularGateway") {
			ret.category = "Cellular Gateways"
		} else if strings.Contains(parts[1], "/insight") {
			ret.category = "Insight"
		} else if strings.Contains(parts[1], "/licensing") {
			ret.category = "Licensing"
		} else if strings.Contains(parts[1], "/sensor") {
			ret.category = "Sensors"
		} else if strings.Contains(parts[1], "/sm") {
			ret.category = "Systems Manager"
		}
	}

	if strings.Contains(parts[0], "/organizations") {
		ret.testVariables = P(append([]string{}, "test_org"))
	} else if strings.Contains(parts[0], "/networks") {
		ret.testVariables = P(append([]string{}, "test_org"))
		ret.testVariables = P(append(*ret.testVariables, "test_network"))
	} else if strings.Contains(parts[0], "/devices") {
		ret.testVariables = P(append([]string{}, "test_org"))
		ret.testVariables = P(append(*ret.testVariables, "test_network"))
		ret.testVariables = P(append(*ret.testVariables, "test_switch_1_serial"))
	}
	return ret, nil
}

func traverseProperties(m map[string]interface{}, path []string, gjsonPath string, exampleStr string, requiredProperties []string) []yamlconfig.YamlConfigAttributeP {
	ret := []yamlconfig.YamlConfigAttributeP{}

	keys := maps.Keys(m)
	sort.Strings(keys)

	for _, propName := range keys {
		propMap := m[propName].(map[string]interface{})
		if propMap["type"] != "object" && propMap["type"] != "array" {
			// primitive value
			attr := yamlconfig.YamlConfigAttributeP{}
			if len(path) > 0 {
				attr.DataPath = P(append([]string{}, path...))
			}
			attr.Type = P(jsonTypes[propMap["type"].(string)])
			attr.ModelName = &propName
			childGjsonPath := (gjsonPath + "." + propName)[1:]
			res := gjson.Get(exampleStr, childGjsonPath)
			if res.String() != "" {
				example := strings.ReplaceAll(res.String(), "\"", "\\\"")
				attr.Example = P(example)
			}
			if desc, ok := propMap["description"]; ok {
				attr.Description = P(sanitizeDescription(desc.(string)))
			}
			if enums, ok := propMap["enum"]; ok && *attr.Type == "String" {
				for _, r := range enums.([]interface{}) {
					if attr.EnumValues == nil {
						attr.EnumValues = P([]string{})
					}
					attr.EnumValues = P(append(*attr.EnumValues, r.(string)))
				}
			}
			if min, ok := propMap["minimum"]; ok {
				if *attr.Type == "Int64" {
					value, ok := min.(int64)
					if ok {
						attr.MinInt = P(value)
					} else {
						value, ok := min.(float64)
						if ok {
							attr.MinInt = P(int64(value))
						}
					}
				} else if *attr.Type == "Float64" {
					attr.MinFloat = P(min.(float64))
				}
			}
			if max, ok := propMap["maximum"]; ok {
				if *attr.Type == "Int64" {
					value, ok := max.(int64)
					if ok {
						attr.MaxInt = P(value)
					} else {
						value, ok := max.(float64)
						if ok {
							attr.MaxInt = P(int64(value))
						}
					}
				} else if *attr.Type == "Float64" {
					attr.MaxFloat = P(max.(float64))
				}
			}
			if slices.Contains(requiredProperties, propName) && len(path) == 0 {
				attr.Mandatory = P(true)
			}
			ret = append(ret, attr)
		}
	}
	for _, propName := range keys {
		propMap := m[propName].(map[string]interface{})
		if propMap["type"] == "object" {
			childPath := append(path, propName)
			childGjsonPath := gjsonPath + "." + propName
			childRequired := []string{}
			if prop, ok := propMap["properties"]; ok {
				if rp, ok := propMap["required"]; ok {
					childRequired = toStringSlice(rp.([]interface{}))
				}
				children := traverseProperties(prop.(map[string]interface{}), childPath, childGjsonPath, exampleStr, childRequired)
				ret = append(ret, children...)
			} else {
				attr := yamlconfig.YamlConfigAttributeP{}
				if len(path) > 0 {
					attr.DataPath = P(append([]string{}, path...))
				}
				attr.Type = P("Map")
				attr.ModelName = &propName
				if desc, ok := propMap["description"]; ok {
					attr.Description = P(sanitizeDescription(desc.(string)))
				}
				if slices.Contains(requiredProperties, propName) && len(path) == 0 {
					attr.Mandatory = P(true)
				}
				ret = append(ret, attr)
			}
		}
	}
	for _, propName := range keys {
		propMap := m[propName].(map[string]interface{})
		if propMap["type"] == "array" {
			attr := yamlconfig.YamlConfigAttributeP{}
			if len(path) > 0 {
				attr.DataPath = P(append([]string{}, path...))
			}
			attr.Type = P("List")
			attr.ModelName = &propName
			if slices.Contains(requiredProperties, propName) && len(path) == 0 {
				attr.Mandatory = P(true)
			}
			items := propMap["items"].(map[string]interface{})
			if desc, ok := propMap["description"]; ok {
				attr.Description = P(sanitizeDescription(desc.(string)))
			}
			if strings.Contains(*attr.Description, "ordered array") {
				attr.OrderedList = P(true)
			}
			if t, ok := jsonTypes[items["type"].(string)]; ok {
				attr.ElementType = &t
				childGjsonPath := (gjsonPath + "." + propName + ".0")[1:]
				res := gjson.Get(exampleStr, childGjsonPath)
				if res.String() != "" {
					example := strings.ReplaceAll(res.String(), "\"", "\\\"")
					attr.Example = P(example)
				}
			} else if items["type"].(string) == "object" {
				childGjsonPath := gjsonPath + "." + propName + ".0"
				childRequired := []string{}
				if rp, ok := items["required"]; ok {
					childRequired = toStringSlice(rp.([]interface{}))
				}
				children := traverseProperties(items["properties"].(map[string]interface{}), []string{}, childGjsonPath, exampleStr, childRequired)
				attr.Attributes = &children
			}
			ret = append(ret, attr)
		}
	}
	return ret
}

func sanitizeDescription(desc string) string {
	desc = strings.ReplaceAll(desc, "\n", " ")
	r := regexp.MustCompile("<.*?>")
	desc = r.ReplaceAllString(desc, "")
	desc = strings.ReplaceAll(desc, "'", "`")
	desc = strings.ReplaceAll(desc, "\"", "'")
	desc = strings.Join(strings.Fields(desc), " ") // Remove extra spaces
	return desc
}

func removeIgnoredAttributes(attributes *[]yamlconfig.YamlConfigAttributeP, ignoreAttributes []string) {
	for _, attr := range ignoreAttributes {
		attrParts := strings.Split(attr, ".")
		modelName := attrParts[len(attrParts)-1]
		dataPath := attrParts[:len(attrParts)-1]
		for i, a := range *attributes {
			if a.ModelName != nil && *a.ModelName == modelName {
				if (a.DataPath == nil && len(dataPath) == 0) || (a.DataPath != nil && slices.Equal(*a.DataPath, dataPath)) {
					*attributes = append((*attributes)[:i], (*attributes)[i+1:]...)
					break
				}
			}
			if a.Attributes != nil && len(*a.Attributes) > 0 {
				removeIgnoredAttributes(a.Attributes, ignoreAttributes)
			}
		}
	}
}
