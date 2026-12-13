package main

import (
	"io"
	"log"
	"os"

	"github.com/guardian/asana-tickets/asana"
	"gopkg.in/yaml.v3"
)

type CustomFieldValue struct {
	Name string `yaml:"name"`
	GUID string `yaml:"guid"`
}

type CustomFieldEntry struct {
	FieldId string           `yaml:"fieldId"`
	Value   CustomFieldValue `yaml:"value"`
}

type Membership struct {
	ProjectId string `yaml:"projectId"`
	SectionId string `yaml:"sectionId"`
}

type Workspace struct {
	GUID string `yaml:"guid"`
	Name string `yaml:"name"`
}

type NewCardsSetup struct {
	Workspace    *Workspace         `yaml:"workspace"`
	Memberships  []Membership       `yaml:"memberships"`
	CustomFields []CustomFieldEntry `yaml:"custom_fields"`
}

type CustomFieldDefinition struct {
	GUID      string `yaml:"guid"`
	FieldName string `yaml:"field_name"`
	FieldType string `yaml:"field_type"`
}

type Config struct {
	NewCards          NewCardsSetup           `yaml:"new_cards"`
	KnownCustomFields []CustomFieldDefinition `yaml:"known_custom_fields"`
	customFieldsMap   map[string]CustomFieldDefinition
}

func LoadConfig(filename string) (*Config, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	content, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}
	var config Config
	err = yaml.Unmarshal(content, &config)
	if err != nil {
		return nil, err
	}

	config.customFieldsMap = make(map[string]CustomFieldDefinition, 0)
	// Cache the custom field definitions for more efficient lookup
	for _, def := range config.KnownCustomFields {
		config.customFieldsMap[def.GUID] = def
	}
	return &config, err
}

func (c *Config) AssembleCustomFields() *asana.CustomFieldsBuilder {
	b := asana.NewCustomFieldsBuilder()

	for _, setup := range c.NewCards.CustomFields {
		if fieldDef, isKnown := c.customFieldsMap[setup.FieldId]; isKnown {
			switch fieldDef.FieldType {
			case "enum":
				b.AddEnumValue(setup.FieldId, setup.Value.GUID)
			case "multi_enum":
				b.AddEnumValue(setup.FieldId, setup.Value.GUID)
				//b.AddMultiEnumValue(setup.FieldId, []string{setup.Value.GUID})
			case "text":
				b.AddTextValue(setup.FieldId, setup.Value.Name)
			case "reference":
				b.AddTextValue(setup.FieldId, setup.Value.GUID)
			default:
				log.Fatalf("Unknown or unsupported field type in your definitions: %s. Please check", fieldDef.FieldType)
			}
		} else {
			log.Fatalf("There is no field type definition for field %s (%s). Please add one to the config.", setup.FieldId, setup.Value.Name)
		}
	}
	return b
}

func (c *Config) AssembleProjectIds() []string {
	projectIds := make([]string, len(c.NewCards.Memberships))

	for i, m := range c.NewCards.Memberships {
		projectIds[i] = m.ProjectId
	}
	return projectIds
}
