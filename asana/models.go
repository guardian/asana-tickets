package asana

import "time"

/*
Opt In. A user object represents an account in Asana that can be given access to various workspaces, projects, and tasks.
*/
type AsanaResourceReference struct {
	GID          string `json:"gid"`
	ResourceType string `json:"resource_type"`
}

type AsanaEntityRef struct {
	GID  string      `json:"gid`
	User AsanaEntity `json:"user"`
}

type AsanaEntity struct {
	GID          string `json:"gid"`
	ResourceType string `json:"resource_type"`
	Name         string `json:"name"`
}

type AsanaTaskProject struct {
	GID             string `json:"gid"`
	ResourceType    string `json:"resource_type"`
	Name            string `json:"name"`
	ResourceSubtype string `json:"resource_subtype"` // default_project / custom
}

type AsanaTaskSection struct {
	GID          string `json:"gid"` //Presumably, the GID of the section
	ResourceType string `json:"resource_type"`
	Name         string `json:"name"` //Name of the section as displayed in the UI
}

type AsanaTaskMembership struct {
	Project *AsanaTaskProject `json:"project"`
	Section *AsanaTaskSection `json:"section"`
}

type AsanaEnumOption struct {
	GID          string `json:"gid"`
	ResourceType string `json:"resource_type"`
	Name         string `json:"name"`    //Text of the enum option
	Enabled      bool   `json:"enabled"` //true if this option is selectable in the given field
	Colour       string `json:"color"`   //defaults to "none"
}

type AsanaDateValue struct {
	Date     string  `json:"date"`      //ISO local date
	DateTime *string `json:"date_time"` //ISO 8601 timestamp. Can be null if no time part selected
}

// Return the parsed time value
func (v *AsanaDateValue) Value() (time.Time, error) {
	if v.DateTime != nil {
		return time.Parse(time.RFC3339, *v.DateTime)
	} else {
		return time.Parse("2006-01-02", v.Date)
	}
}

type AsanaCustomField struct {
	GID                     string                  `json:"gid"`
	ResouceType             string                  `json:"resource_type"`
	Name                    string                  `json:"name"`                //Name of the custom field
	Type                    *string                 `json:"type"`                //Deprecated: new integrations should prefer the resource_subtype field
	EnumOptions             *[]AsanaEnumOption      `json:"enum_options"`        //Allowed options for an enum type field
	Enabled                 bool                    `json:"enabled"`             //Whether the custom field is enabled or not
	RepresentationType      string                  `json:"representation_type"` //text enum multi_enum number date people formula custom_id reference
	IdPrefix                *string                 `json:"id_prefix"`           //This field is the unique custom ID string for the custom field.
	InputRestrictions       *[]string               `json:"input_restrictions"`  //Only relevant for custom fields of type reference; task project portfolio goal team record note customrecordtype commandticket serviceticket contact release article page meeting artifact
	IsFormulaField          bool                    `json:"is_formula_field"`
	IsLookupField           bool                    `json:"is_lookup_field"`
	DateValue               *AsanaDateValue         `json:"date_value"`             // Only relevant for custom fields of type "date"
	EnumValue               *AsanaEnumOption        `json:"enum_value"`             //Only relevant for custom fields of type "enum"
	MultiEnumValues         *[]AsanaEnumOption      `json:"multi_enum_values"`      // Only relevant for "enum"
	NumberValue             *float64                `json:"number_value"`           // Only relevant for "number"
	TextValue               *string                 `json:"text_value"`             //Only relevant for "text"
	DisplayValue            *string                 `json:"display_value"`          // String that is set for whatever value is in use
	Description             *string                 `json:"description"`            //Description of the field (opt-in)
	Precision               *int32                  `json:"precision"`              //Only relevant for "number" - round decimal to this many dp
	Format                  *string                 `json:"format"`                 // currency identifier percentage custom duration none
	CurrencyCode            *string                 `json:"currency_code"`          // ISO 4217 currency code, only relevant if the type is "currency"
	CustomLabel             *string                 `json:"custom_label"`           // This is the string that appears next to the custom field value. This will be null if the format is not custom.
	CustomLabelPosition     *string                 `json:"custom_label_position"`  // prefix suffix null
	IsGlobalToWorkspace     bool                    `json:"is_global_to_workspace"` //This flag describes whether this custom field is available to every container in the workspace. Before project-specific custom fields, this field was always true.
	HasNotificationsEnabled bool                    `json:"has_notifications_enabled"`
	IsValueReadOnly         bool                    `json:"is_value_read_only"`
	CreatedBy               *AsanaEntity            `json:"created_by"`
	PeopleValue             *[]AsanaEntity          `json:"people_value"`    // Only relevant for custom fields of type "people"
	ReferenceValue          *AsanaResourceReference `json:"reference_value"` // Only relevant for custom fields of type "reference"
	HtmlTextValue           *string                 `json:"html_text_value"`
	PrivacySetting          *string                 `json:"privacy_setting"`      // public_with_guests public private
	DefaultAccessLevel      *string                 `json:"default_access_level"` // admin editor user
	ResourceSubtype         string                  `json:"resource_subtype"`     // text enum multi_enum number date people reference
}

type AsanaTaskParent struct {
	GID             string                  `json:"gid"`
	ResourceType    string                  `json:"resource_type"`
	Name            string                  `json:"name"`
	ResourceSubtype string                  `json:"resource_subtype"` // default_task milestone approval custom
	CreatedBy       *AsanaResourceReference `json:"created_by"`
}

/*
	AsanaTask represents the data that the API can give us about a task

See https://developers.asana.com/reference/gettask
*/
type AsanaTask struct {
	GID             string                  `json:"gid"`              //Globally Unique Identifier of the task
	ResourceType    string                  `json:"resource_type"`    //Base resource type - task, milestone, etc.
	Name            string                  `json:"name"`             // Task name, as displayed in the UI
	ResourceSubtype *string                 `json:"resource_subtype"` //default_task / milestone / approval / custom
	CreatedBy       *AsanaResourceReference `json:"created_by"`
	ApprovalStatus  *string                 `json:"approval_status"` // pending / approved / rejected / changes_requested
	// Skipping AssignedBy
	Completed   bool         `json:"completed"`
	CompletedAt *string      `json:"completed_at"` //ISO 8601 datetime
	CompletedBy *AsanaEntity `json:"completed_by"`
	CreatedAt   string       `json:"created_at"` //ISO 8601 datetime
	// Opt-in (must be requested in the URL)
	Dependencies *[]AsanaResourceReference `json:"dependencies"`
	// Opt-in (must be requested in the URL)
	Dependents      *[]AsanaResourceReference `json:"dependents"`
	DueAt           *string                   `json:"due_at"`     //ISO 8601 datetime. Don't use with DueOn
	DueOn           *string                   `json:"due_on"`     //ISO local date. Don't use with DueAt
	HtmlNotes       *string                   `json:"html_notes"` //Task body in rich text
	IsSeparator     bool                      `json:"is_rendered_as_separator"`
	Liked           bool                      `json:"liked"` // True if the task is liked by the authorized user, false if not.
	Likes           *[]AsanaEntityRef         `json:"likes"`
	Memberships     []AsanaTaskMembership     `json:"memberships"` // List of projects and sections (columns) to which this task belongs
	ModifiedAt      *string                   `json:"modified_at"` // ISO 8601 datetime
	Notes           *string                   `json:"notes"`       // Plain text notes. Filled in by the API if created with HtmlNotes
	NumSubtasks     *int32                    `json:"num_subtasks"`
	StartAt         *string                   `json:"start_at"` //ISO 8601 datetime. Don;t use with StartOn
	StartOn         *string                   `json:"start_on"` //ISO local date. Don't use with StartAt
	ActualTimeMins  *float32                  `json:"actual_time_minutes"`
	Assignee        *AsanaEntity              `json:"assignee"`
	AssigneeSection *AsanaEntity              `json:"assignee_section"` //The assignee section is a subdivision of a project that groups tasks together in the assignee's "My tasks" list. It can either be a header above a list of tasks in a list view or a column in a board view of "My tasks."
	//The assignee_section property will be returned in the response only if the request was sent by the user who is the assignee of the task. Note that you can only write to assignee_section with the gid of an existing section visible in the user's "My tasks" list.
	//a User object is returned, but Name is the name of the section

	CustomFields         *[]AsanaCustomField   `json:"custom_fields"`
	Followers            *[]AsanaEntity        `json:"followers"`
	Parent               *AsanaTaskParent      `json:"parent"`
	Projects             []AsanaTaskProject    `json:"projects"`
	EffectiveMemberships []AsanaTaskMembership `json:"effective_memberships"` //Complete list of all direct and indirect memberships
	Tags                 []AsanaEntity         `json:"tags"`
	Workspace            AsanaEntity           `json:"workspace"`
	Url                  *string               `json:"permalink_url"` //URL that points directly to the object in Asana
}

type AsanaTaskBody struct {
	Data AsanaTask `json:"data"`
}
