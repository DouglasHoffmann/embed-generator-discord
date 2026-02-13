package parser

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/merlinfuchs/discordgo"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/api/access"
	"github.com/merlinfuchs/embed-generator/embedg-server/db/postgres"
	"github.com/merlinfuchs/embed-generator/embedg-server/util"
)

type ActionParser struct {
	accessManager *access.AccessManager
	pg            *postgres.PostgresStore
	state         *discordgo.State
}

func New(accessManager *access.AccessManager, pg *postgres.PostgresStore, state *discordgo.State) *ActionParser {
	return &ActionParser{
		accessManager: accessManager,
		pg:            pg,
		state:         state,
	}
}

func (m *ActionParser) ParseMessageComponents(data []actions.ComponentWithActions, allowedComponentTypes []int) ([]discordgo.MessageComponent, error) {
	components := make([]discordgo.MessageComponent, 0, len(data))

	for _, component := range data {
		parsed, err := m.ParseMessageComponent(component, allowedComponentTypes)
		if err != nil {
			return nil, err
		}

		components = append(components, parsed)
	}

	return components, nil
}

func (m *ActionParser) ParseMessageComponent(data actions.ComponentWithActions, allowedComponentTypes []int) (discordgo.MessageComponent, error) {
	if !slices.Contains(allowedComponentTypes, int(data.Type)) {
		return nil, fmt.Errorf("component type %d not allowed, you need to upgrade to a premium plan to use this component", data.Type)
	}

	switch data.Type {
	case discordgo.ActionsRowComponent:
		ar := discordgo.ActionsRow{
			ID:         data.ID,
			Components: make([]discordgo.MessageComponent, 0, len(data.Components)),
		}

		for _, component := range data.Components {
			parsed, err := m.ParseMessageComponent(component, allowedComponentTypes)
			if err != nil {
				return nil, err
			}

			ar.Components = append(ar.Components, parsed)
		}

		return ar, nil
	case discordgo.ButtonComponent:
		if data.Style == discordgo.LinkButton {
			return discordgo.Button{
				Label:    data.Label,
				Style:    data.Style,
				Disabled: data.Disabled,
				URL:      data.URL,
				Emoji:    data.Emoji,
			}, nil
		} else {
			return discordgo.Button{
				CustomID: "action:" + data.ActionSetID,
				Label:    data.Label,
				Style:    data.Style,
				Disabled: data.Disabled,
				Emoji:    data.Emoji,
			}, nil
		}
	case discordgo.SelectMenuComponent:
		options := make([]discordgo.SelectMenuOption, len(data.Options))
		for x, option := range data.Options {
			options[x] = discordgo.SelectMenuOption{
				Label:       option.Label,
				Value:       "action:" + option.ActionSetID,
				Description: option.Description,
				Default:     option.Default,
				Emoji:       option.Emoji,
			}
		}

		return discordgo.SelectMenu{
			MenuType:    discordgo.StringSelectMenu,
			CustomID:    "action:options:" + util.UniqueID(),
			Placeholder: data.Placeholder,
			MinValues:   data.MinValues,
			MaxValues:   data.MaxValues,
			Options:     options,
			Disabled:    data.Disabled,
		}, nil
	case discordgo.SectionComponent:
		se := discordgo.Section{
			Components: make([]discordgo.MessageComponent, 0, len(data.Components)),
		}

		for _, component := range data.Components {
			parsed, err := m.ParseMessageComponent(component, allowedComponentTypes)
			if err != nil {
				return nil, err
			}

			se.Components = append(se.Components, parsed)
		}

		if data.Accessory != nil {
			parsed, err := m.ParseMessageComponent(*data.Accessory, allowedComponentTypes)
			if err != nil {
				return nil, err
			}
			se.Accessory = parsed
		}

		return se, nil
	case discordgo.TextDisplayComponent:
		return discordgo.TextDisplay{
			Content: data.Content,
		}, nil
	case discordgo.ThumbnailComponent:
		if data.Media == nil {
			return nil, errors.New("media is required for thumbnail component")
		}

		var description *string
		if data.Description != "" {
			description = &data.Description
		}

		return discordgo.Thumbnail{
			Media:       discordgo.UnfurledMediaItem{URL: data.Media.URL},
			Description: description,
			Spoiler:     data.Spoiler,
		}, nil
	case discordgo.MediaGalleryComponent:
		items := make([]discordgo.MediaGalleryItem, len(data.Items))
		for x, item := range data.Items {
			var description *string
			if item.Description != "" {
				description = &item.Description
			}

			items[x] = discordgo.MediaGalleryItem{
				Media:       discordgo.UnfurledMediaItem{URL: item.Media.URL},
				Description: description,
				Spoiler:     item.Spoiler,
			}
		}

		return discordgo.MediaGallery{
			Items: items,
		}, nil
	case discordgo.FileComponentType:
		if data.File == nil {
			return nil, errors.New("file is required for file component")
		}

		return discordgo.FileComponent{
			File:    discordgo.UnfurledMediaItem{URL: data.File.URL},
			Spoiler: data.Spoiler,
		}, nil
	case discordgo.SeparatorComponent:
		var spacing *discordgo.SeparatorSpacingSize
		if data.Spacing != 0 {
			s := discordgo.SeparatorSpacingSize(data.Spacing)
			spacing = &s
		}

		return discordgo.Separator{
			Divider: &data.Divider,
			Spacing: spacing,
		}, nil
	case discordgo.ContainerComponent:
		var accentColor *int
		if data.AccentColor != 0 {
			accentColor = &data.AccentColor
		}

		c := discordgo.Container{
			Components:  make([]discordgo.MessageComponent, 0, len(data.Components)),
			AccentColor: accentColor,
			Spoiler:     data.Spoiler,
		}

		for _, component := range data.Components {
			parsed, err := m.ParseMessageComponent(component, allowedComponentTypes)
			if err != nil {
				return nil, err
			}

			c.Components = append(c.Components, parsed)
		}

		return c, nil
	case discordgo.TextInputComponent:
		return discordgo.TextInput{
			CustomID:    "action:" + data.ActionSetID,
			Label:       data.Label,
			Style:       discordgo.TextInputStyle(data.Style),
			Placeholder: data.Placeholder,
			Value:       data.Value,
			Required:    data.Required,
			MinLength:   data.MinLength,
			MaxLength:   data.MaxLength,
		}, nil
	case actions.LabelComponent:
		if data.Component == nil {
			return nil, errors.New("component is required for label component")
		}

		parsed, err := m.ParseMessageComponent(*data.Component, allowedComponentTypes)
		if err != nil {
			return nil, err
		}

		return actions.Label{
			ID:          data.ID,
			Label:       data.Label,
			Description: data.Description,
			Component:   parsed,
		}, nil
	case actions.FileUploadComponent:
		return actions.FileUpload{
			ID:        data.ID,
			CustomID:  "action:" + data.ActionSetID,
			MinValues: data.MinValues,
			MaxValues: data.MaxValues,
			Required:  data.Required,
		}, nil
	case actions.RadioGroupComponent:
		options := make([]actions.RadioGroupOption, len(data.Options))
		for x, option := range data.Options {
			options[x] = actions.RadioGroupOption{
				Label:       option.Label,
				Value:       "action:" + option.ActionSetID,
				Description: option.Description,
				Default:     option.Default,
			}
		}

		return actions.RadioGroup{
			ID:       data.ID,
			CustomID: "action:options:" + util.UniqueID(),
			Options:  options,
			Required: data.Required,
		}, nil
	case actions.CheckboxGroupComponent:
		options := make([]actions.CheckboxGroupOption, len(data.Options))
		for x, option := range data.Options {
			options[x] = actions.CheckboxGroupOption{
				Label:       option.Label,
				Value:       "action:" + option.ActionSetID,
				Description: option.Description,
				Default:     option.Default,
			}
		}

		return actions.CheckboxGroup{
			ID:        data.ID,
			CustomID:  "action:options:" + util.UniqueID(),
			Options:   options,
			MinValues: data.MinValues,
			MaxValues: data.MaxValues,
			Required:  data.Required,
		}, nil
	case actions.CheckboxComponent:
		return actions.Checkbox{
			ID:       data.ID,
			CustomID: "action:" + data.ActionSetID,
			Default:  data.Default,
		}, nil
	default:
		return nil, errors.New("invalid component type")
	}
}

func (m *ActionParser) UnparseMessageComponents(data []discordgo.MessageComponent) ([]actions.ComponentWithActions, error) {
	res := make([]actions.ComponentWithActions, 0, len(data))

	for _, comp := range data {
		parsed, err := m.UnparseMessageComponent(comp)
		if err != nil {
			return nil, err
		}
		res = append(res, parsed)
	}

	return res, nil
}

func (m *ActionParser) UnparseMessageComponent(data discordgo.MessageComponent) (actions.ComponentWithActions, error) {
	switch c := data.(type) {
	case *discordgo.ActionsRow:
		ar := actions.ComponentWithActions{
			Type:       discordgo.ActionsRowComponent,
			Components: make([]actions.ComponentWithActions, 0, len(c.Components)),
		}

		for _, comp := range c.Components {
			parsed, err := m.UnparseMessageComponent(comp)
			if err != nil {
				return actions.ComponentWithActions{}, err
			}
			ar.Components = append(ar.Components, parsed)
		}

		return ar, nil
	case *discordgo.Button:
		return actions.ComponentWithActions{
			Type:        discordgo.ButtonComponent,
			Disabled:    c.Disabled,
			Style:       c.Style,
			Label:       c.Label,
			Emoji:       c.Emoji,
			URL:         c.URL,
			ActionSetID: strings.TrimPrefix(c.CustomID, "action:"),
		}, nil
	case *discordgo.SelectMenu:
		options := make([]actions.ComponentSelectOptionWithActions, 0, len(c.Options))
		for _, option := range c.Options {
			options = append(options, actions.ComponentSelectOptionWithActions{
				Label:       option.Label,
				Description: option.Description,
				Emoji:       option.Emoji,
				Default:     option.Default,
				ActionSetID: strings.TrimPrefix(option.Value, "action:"),
			})
		}

		return actions.ComponentWithActions{
			Type:        discordgo.SelectMenuComponent,
			Disabled:    c.Disabled,
			Placeholder: c.Placeholder,
			MinValues:   c.MinValues,
			MaxValues:   c.MaxValues,
			Options:     options,
		}, nil
	case *discordgo.Section:
		se := actions.ComponentWithActions{
			Type:       discordgo.SectionComponent,
			Components: make([]actions.ComponentWithActions, 0, len(c.Components)),
		}

		for _, comp := range c.Components {
			parsed, err := m.UnparseMessageComponent(comp)
			if err != nil {
				return actions.ComponentWithActions{}, err
			}
			se.Components = append(se.Components, parsed)
		}

		if c.Accessory != nil {
			parsed, err := m.UnparseMessageComponent(c.Accessory)
			if err != nil {
				return actions.ComponentWithActions{}, err
			}
			se.Accessory = &parsed
		}

		return se, nil
	case *discordgo.TextDisplay:
		return actions.ComponentWithActions{
			Type:    discordgo.TextDisplayComponent,
			Content: c.Content,
		}, nil
	case *discordgo.Thumbnail:
		var description string
		if c.Description != nil {
			description = *c.Description
		}

		return actions.ComponentWithActions{
			Type:        discordgo.ThumbnailComponent,
			Media:       &actions.UnfurledMediaItem{URL: c.Media.URL},
			Description: description,
			Spoiler:     c.Spoiler,
		}, nil
	case *discordgo.MediaGallery:
		items := make([]actions.ComponentMediaGalleryItem, 0, len(c.Items))
		for _, item := range c.Items {
			var description string
			if item.Description != nil {
				description = *item.Description
			}

			items = append(items, actions.ComponentMediaGalleryItem{
				Media:       actions.UnfurledMediaItem{URL: item.Media.URL},
				Description: description,
				Spoiler:     item.Spoiler,
			})
		}

		return actions.ComponentWithActions{
			Type:  discordgo.MediaGalleryComponent,
			Items: items,
		}, nil
	case *discordgo.FileComponent:
		return actions.ComponentWithActions{
			Type:    discordgo.FileComponentType,
			File:    &actions.UnfurledMediaItem{URL: c.File.URL},
			Spoiler: c.Spoiler,
		}, nil
	case *discordgo.Separator:
		var divider bool
		if c.Divider != nil {
			divider = *c.Divider
		}

		var spacing int
		if c.Spacing != nil {
			spacing = int(*c.Spacing)
		}

		return actions.ComponentWithActions{
			Type:    discordgo.SeparatorComponent,
			Divider: divider,
			Spacing: spacing,
		}, nil
	case *discordgo.Container:
		components := make([]actions.ComponentWithActions, 0, len(c.Components))
		for _, comp := range c.Components {
			parsed, err := m.UnparseMessageComponent(comp)
			if err != nil {
				return actions.ComponentWithActions{}, err
			}
			components = append(components, parsed)
		}

		var accentColor int
		if c.AccentColor != nil {
			accentColor = *c.AccentColor
		}

		return actions.ComponentWithActions{
			Type:        discordgo.ContainerComponent,
			Components:  components,
			AccentColor: accentColor,
			Spoiler:     c.Spoiler,
		}, nil
	case *discordgo.TextInput:
		return actions.ComponentWithActions{
			Type:        discordgo.TextInputComponent,
			ActionSetID: strings.TrimPrefix(c.CustomID, "action:"),
			Label:       c.Label,
			Style:       discordgo.ButtonStyle(c.Style),
			Placeholder: c.Placeholder,
			Value:       c.Value,
			Required:    c.Required,
			MinLength:   c.MinLength,
			MaxLength:   c.MaxLength,
		}, nil
	case *actions.Label:
		parsed, err := m.UnparseMessageComponent(c.Component)
		if err != nil {
			return actions.ComponentWithActions{}, err
		}
		return actions.ComponentWithActions{
			Type:        actions.LabelComponent,
			ID:          c.ID,
			Label:       c.Label,
			Description: c.Description,
			Component:   &parsed,
		}, nil
	case *actions.FileUpload:
		return actions.ComponentWithActions{
			Type:        actions.FileUploadComponent,
			ID:          c.ID,
			ActionSetID: strings.TrimPrefix(c.CustomID, "action:"),
			MinValues:   c.MinValues,
			MaxValues:   c.MaxValues,
			Required:    c.Required,
		}, nil
	case *actions.RadioGroup:
		options := make([]actions.ComponentSelectOptionWithActions, len(c.Options))
		for x, option := range c.Options {
			options[x] = actions.ComponentSelectOptionWithActions{
				Label:       option.Label,
				Description: option.Description,
				Default:     option.Default,
				ActionSetID: strings.TrimPrefix(option.Value, "action:"),
			}
		}
		return actions.ComponentWithActions{
			Type:        actions.RadioGroupComponent,
			ID:          c.ID,
			ActionSetID: strings.TrimPrefix(c.CustomID, "action:"),
			Options:     options,
			Required:    c.Required,
		}, nil
	case *actions.CheckboxGroup:
		options := make([]actions.ComponentSelectOptionWithActions, len(c.Options))
		for x, option := range c.Options {
			options[x] = actions.ComponentSelectOptionWithActions{
				Label:       option.Label,
				Description: option.Description,
				Default:     option.Default,
				ActionSetID: strings.TrimPrefix(option.Value, "action:"),
			}
		}
		return actions.ComponentWithActions{
			Type:        actions.CheckboxGroupComponent,
			ID:          c.ID,
			ActionSetID: strings.TrimPrefix(c.CustomID, "action:"),
			Options:     options,
			MinValues:   c.MinValues,
			MaxValues:   c.MaxValues,
			Required:    c.Required,
		}, nil
	case *actions.Checkbox:
		return actions.ComponentWithActions{
			Type:        actions.CheckboxComponent,
			ID:          c.ID,
			ActionSetID: strings.TrimPrefix(c.CustomID, "action:"),
			Default:     c.Default,
		}, nil
	default:
		return actions.ComponentWithActions{}, fmt.Errorf("invalid component type: %T", c)
	}
}
