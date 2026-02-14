package actions

import (
	"encoding/json"

	"github.com/merlinfuchs/discordgo"
)

const (
	LabelComponent         discordgo.ComponentType = 18
	FileUploadComponent    discordgo.ComponentType = 19
	RadioGroupComponent    discordgo.ComponentType = 21
	CheckboxGroupComponent discordgo.ComponentType = 22
	CheckboxComponent      discordgo.ComponentType = 23
)

type Label struct {
	ID          int                        `json:"id,omitempty"`
	Label       string                     `json:"label"`
	Description string                     `json:"description,omitempty"`
	Component   discordgo.MessageComponent `json:"component"`
}

func (c Label) Type() discordgo.ComponentType {
	return LabelComponent
}

func (c Label) MarshalJSON() ([]byte, error) {
	type label Label
	return json.Marshal(struct {
		label
		Type discordgo.ComponentType `json:"type"`
	}{
		label: label(c),
		Type:  c.Type(),
	})
}

type FileUpload struct {
	ID        int      `json:"id,omitempty"`
	CustomID  string   `json:"custom_id"`
	Values    []string `json:"values,omitempty"`
	MinValues *int     `json:"min_values,omitempty"`
	MaxValues int      `json:"max_values,omitempty"`
	Required  bool     `json:"required,omitempty"`
}

func (c FileUpload) Type() discordgo.ComponentType {
	return FileUploadComponent
}

func (c FileUpload) MarshalJSON() ([]byte, error) {
	type fileUpload FileUpload
	return json.Marshal(struct {
		fileUpload
		Type discordgo.ComponentType `json:"type"`
	}{
		fileUpload: fileUpload(c),
		Type:       c.Type(),
	})
}

type RadioGroup struct {
	ID       int                `json:"id,omitempty"`
	CustomID string             `json:"custom_id"`
	Options  []RadioGroupOption `json:"options,omitempty"`
	Value    string             `json:"value,omitempty"`
	Required bool               `json:"required,omitempty"`
}

func (c RadioGroup) Type() discordgo.ComponentType {
	return RadioGroupComponent
}

func (c RadioGroup) MarshalJSON() ([]byte, error) {
	type radioGroup RadioGroup
	return json.Marshal(struct {
		radioGroup
		Type discordgo.ComponentType `json:"type"`
	}{
		radioGroup: radioGroup(c),
		Type:       c.Type(),
	})
}

type RadioGroupOption struct {
	Label       string `json:"label"`
	Value       string `json:"value"`
	Description string `json:"description,omitempty"`
	Default     bool   `json:"default,omitempty"`
}

type CheckboxGroup struct {
	ID        int                   `json:"id,omitempty"`
	CustomID  string                `json:"custom_id"`
	Options   []CheckboxGroupOption `json:"options,omitempty"`
	Values    []string              `json:"values,omitempty"`
	MinValues *int                  `json:"min_values,omitempty"`
	MaxValues int                   `json:"max_values,omitempty"`
	Required  bool                  `json:"required,omitempty"`
}

func (c CheckboxGroup) Type() discordgo.ComponentType {
	return CheckboxGroupComponent
}

func (c CheckboxGroup) MarshalJSON() ([]byte, error) {
	type checkboxGroup CheckboxGroup
	return json.Marshal(struct {
		checkboxGroup
		Type discordgo.ComponentType `json:"type"`
	}{
		checkboxGroup: checkboxGroup(c),
		Type:          c.Type(),
	})
}

type CheckboxGroupOption struct {
	Label       string `json:"label"`
	Value       string `json:"value"`
	Description string `json:"description,omitempty"`
	Default     bool   `json:"default,omitempty"`
}

type Checkbox struct {
	ID       int    `json:"id,omitempty"`
	CustomID string `json:"custom_id"`
	Value    bool   `json:"value,omitempty"`
	Default  bool   `json:"default,omitempty"`
}

func (c Checkbox) Type() discordgo.ComponentType {
	return CheckboxComponent
}

func (c Checkbox) MarshalJSON() ([]byte, error) {
	type checkbox Checkbox
	return json.Marshal(struct {
		checkbox
		Type discordgo.ComponentType `json:"type"`
	}{
		checkbox: checkbox(c),
		Type:     c.Type(),
	})
}

func UnmarshalModalSubmitInteractionData(data []byte) discordgo.ModalSubmitInteractionData {
	var v struct {
		CustomID   string            `json:"custom_id"`
		Components []json.RawMessage `json:"components"`
	}
	_ = json.Unmarshal(data, &v)

	res := discordgo.ModalSubmitInteractionData{
		CustomID:   v.CustomID,
		Components: make([]discordgo.MessageComponent, len(v.Components)),
	}

	for i, raw := range v.Components {
		res.Components[i] = UnmarshalComponent(raw)
	}

	return res
}

func UnmarshalComponent(data []byte) discordgo.MessageComponent {
	var v struct {
		Type discordgo.ComponentType `json:"type"`
	}
	_ = json.Unmarshal(data, &v)

	switch v.Type {
	case discordgo.ActionsRowComponent:
		var c struct {
			Components []json.RawMessage `json:"components"`
			ID         int               `json:"id,omitempty"`
		}
		_ = json.Unmarshal(data, &c)
		ar := &discordgo.ActionsRow{ID: c.ID}
		for _, raw := range c.Components {
			ar.Components = append(ar.Components, UnmarshalComponent(raw))
		}
		return ar
	case discordgo.ButtonComponent:
		c := &discordgo.Button{}
		_ = json.Unmarshal(data, c)
		return c
	case discordgo.SelectMenuComponent, discordgo.ChannelSelectMenuComponent, discordgo.UserSelectMenuComponent,
		discordgo.RoleSelectMenuComponent, discordgo.MentionableSelectMenuComponent:
		c := &discordgo.SelectMenu{}
		_ = json.Unmarshal(data, c)
		return c
	case discordgo.TextInputComponent:
		c := &discordgo.TextInput{}
		_ = json.Unmarshal(data, c)
		return c
	case LabelComponent:
		var c struct {
			ID          int             `json:"id,omitempty"`
			Label       string          `json:"label"`
			Description string          `json:"description,omitempty"`
			Component   json.RawMessage `json:"component"`
		}
		_ = json.Unmarshal(data, &c)
		return &Label{
			ID:          c.ID,
			Label:       c.Label,
			Description: c.Description,
			Component:   UnmarshalComponent(c.Component),
		}
	case FileUploadComponent:
		c := &FileUpload{}
		_ = json.Unmarshal(data, c)
		return c
	case RadioGroupComponent:
		c := &RadioGroup{}
		_ = json.Unmarshal(data, c)
		return c
	case CheckboxGroupComponent:
		c := &CheckboxGroup{}
		_ = json.Unmarshal(data, c)
		return c
	case CheckboxComponent:
		c := &Checkbox{}
		_ = json.Unmarshal(data, c)
		return c
	}

	return nil
}

func UnmarshalInteraction(data []byte) (*discordgo.Interaction, error) {
	type interaction discordgo.Interaction
	var v struct {
		interaction
		Data json.RawMessage `json:"data"`
	}

	err := json.Unmarshal(data, &v)
	if err != nil {
		return nil, err
	}

	res := (*discordgo.Interaction)(&v.interaction)

	switch res.Type {
	case discordgo.InteractionApplicationCommand, discordgo.InteractionApplicationCommandAutocomplete:
		data := discordgo.ApplicationCommandInteractionData{}
		_ = json.Unmarshal(v.Data, &data)
		res.Data = data
	case discordgo.InteractionMessageComponent:
		data := discordgo.MessageComponentInteractionData{}
		_ = json.Unmarshal(v.Data, &data)
		res.Data = data
	case discordgo.InteractionModalSubmit:
		res.Data = UnmarshalModalSubmitInteractionData(v.Data)
	}

	return res, nil
}
