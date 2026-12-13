package asana

type CreateTaskRequest struct {
	Data AsanaTaskRequest `json:"data"`
}

type AsanaTaskRequest struct {
	Name            string         `json:"name,omitempty"`
	ResourceSubtype string         `json:"resource_subtype,omitempty"` // "default_task", "milestone", "approval"
	ApprovalStatus  string         `json:"approval_status,omitempty"`  // "pending", "approved", "rejected", "changes_requested"
	Assignee        *string        `json:"assignee,omitempty"`         // User GID, "me", or email
	AssigneeSection *string        `json:"assignee_section,omitempty"` // Section GID in My Tasks
	AssigneeStatus  string         `json:"assignee_status,omitempty"`  // Deprecated: "today", "upcoming", "later", "new", "inbox"
	Completed       *bool          `json:"completed,omitempty"`
	CompletedBy     *AsanaEntity   `json:"completed_by,omitempty"`
	CustomFields    map[string]any `json:"custom_fields,omitempty"` // Key: custom field GID; Value: string, float64, []string, DateValue, or nil
	DueAt           *string        `json:"due_at,omitempty"`        // ISO 8601 UTC timestamp, e.g. "2026-12-20T14:30:00.000Z"
	DueOn           *string        `json:"due_on,omitempty"`        // "YYYY-MM-DD"
	External        *AsanaExternal `json:"external,omitempty"`
	Followers       []string       `json:"followers,omitempty"` // Array of user GIDs
	HTMLNotes       string         `json:"html_notes,omitempty"`
	Liked           *bool          `json:"liked,omitempty"`
	Notes           string         `json:"notes,omitempty"`
	Parent          *string        `json:"parent,omitempty"`   // Parent task GID (creates a subtask)
	Projects        []string       `json:"projects,omitempty"` // Array of project GIDs
	StartAt         *string        `json:"start_at,omitempty"` // ISO 8601 UTC timestamp
	StartOn         *string        `json:"start_on,omitempty"` // "YYYY-MM-DD"
	Tags            []string       `json:"tags,omitempty"`     // Array of tag GIDs
	Workspace       string         `json:"workspace,omitempty"`
}

type AsanaExternal struct {
	GID  string `json:"gid,omitempty"`
	Data string `json:"data,omitempty"`
}

type CustomFieldsBuilder struct {
	Value map[string]any
}

func NewCustomFieldsBuilder() *CustomFieldsBuilder {
	return &CustomFieldsBuilder{
		Value: make(map[string]any, 0),
	}
}

func (b *CustomFieldsBuilder) AddTextValue(fieldId string, textValue string) {
	b.Value[fieldId] = textValue
}

func (b *CustomFieldsBuilder) AddMultiEnumValue(fieldId string, enumValueIds []string) {
	b.Value[fieldId] = enumValueIds
}

func (b *CustomFieldsBuilder) AddEnumValue(fieldId string, enumValueId string) {
	b.Value[fieldId] = enumValueId
}

func NewTask(name string, content string, contentIsMarkdown bool, customFields *CustomFieldsBuilder, projectIds []string) (*AsanaTaskRequest, error) {
	var customFieldsValue map[string]any
	if customFields != nil {
		customFieldsValue = customFields.Value
	}
	var err error
	var htmlContent string
	// The docs say to fill either htmlnotes _or_ notes, not both
	if contentIsMarkdown {
		htmlContent, err = MarkdownToAsanaHTML([]byte(content))
		if err != nil {
			return nil, err
		}
	}
	var textContent string
	if !contentIsMarkdown {
		textContent = content
	}

	return &AsanaTaskRequest{
		Name:            name,
		ResourceSubtype: "default_task",
		ApprovalStatus:  "pending",
		CustomFields:    customFieldsValue,
		HTMLNotes:       htmlContent,
		Notes:           textContent,
		Projects:        projectIds,
	}, nil
}
