package bot

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/merlinfuchs/discordgo"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions"
	"github.com/merlinfuchs/embed-generator/embedg-server/actions/handler"
)

func (b *Bot) handleComponentInteraction(s *discordgo.Session, i handler.Interaction, data discordgo.MessageComponentInteractionData) {
	if strings.HasPrefix(data.CustomID, "embed:") {
		b.handleEmbedComponentInteraction(s, i, data)
	} else {
		textResponse(s, i, "This component is not supported anymore. Please update the message at <https://message.style> to fix this.")
	}
}

func (b *Bot) handleEmbedComponentInteraction(s *discordgo.Session, i handler.Interaction, data discordgo.MessageComponentInteractionData) {
	var currentEmbed discordgo.MessageEmbed
	if len(i.Interaction().Message.Embeds) > 0 {
		currentEmbed = *i.Interaction().Message.Embeds[0]
	}

	switch data.CustomID {
	case "embed:cancel":
		i.Respond(&discordgo.InteractionResponseData{
			Content: "You have cancalled the embed editor.",
		}, discordgo.InteractionResponseUpdateMessage)
	case "embed:submit":
		modalResponse(s, i, "Send Embed", "embed:send", []discordgo.MessageComponent{
			actions.Label{
				Label: "Username",
				Component: discordgo.TextInput{
					CustomID:    "username",
					MaxLength:   80,
					Placeholder: "Embed Generator",
					Style:       discordgo.TextInputShort,
				},
			},
			actions.Label{
				Label: "Avatar URL",
				Component: discordgo.TextInput{
					CustomID:    "avatar_url",
					Placeholder: "https://example.com/image.png",
					Style:       discordgo.TextInputShort,
				},
			},
		})
	case "embed:author":
		var currentAuthor discordgo.MessageEmbedAuthor
		if currentEmbed.Author != nil {
			currentAuthor = *currentEmbed.Author
		}

		modalResponse(s, i, "Edit Embed Author", "embed:update", []discordgo.MessageComponent{
			actions.Label{
				Label: "Name",
				Component: discordgo.TextInput{
					CustomID:  "embed:author:name",
					MaxLength: 256,
					Value:     currentAuthor.Name,
					Style:     discordgo.TextInputShort,
				},
			},
			actions.Label{
				Label: "URL",
				Component: discordgo.TextInput{
					CustomID:    "embed:author:url",
					Placeholder: "https://example.com",
					Value:       currentAuthor.URL,
					Style:       discordgo.TextInputShort,
				},
			},
			actions.Label{
				Label: "Icon URL",
				Component: discordgo.TextInput{
					CustomID:    "embed:author:icon_url",
					Placeholder: "https://example.com/image.png",
					Value:       currentAuthor.IconURL,
					Style:       discordgo.TextInputShort,
				},
			},
		})
	case "embed:title":
		modalResponse(s, i, "Edit Embed Title", "embed:update", []discordgo.MessageComponent{
			actions.Label{
				Label: "Title",
				Component: discordgo.TextInput{
					CustomID:  "embed:title",
					MaxLength: 256,
					Value:     currentEmbed.Title,
					Style:     discordgo.TextInputShort,
				},
			},
		})
	case "embed:description":
		modalResponse(s, i, "Edit Embed Description", "embed:update", []discordgo.MessageComponent{
			actions.Label{
				Label: "Description",
				Component: discordgo.TextInput{
					CustomID: "embed:description",
					Value:    currentEmbed.Description,
					Style:    discordgo.TextInputParagraph,
				},
			},
		})
	case "embed:color":
		modalResponse(s, i, "Edit Embed Color", "embed:update", []discordgo.MessageComponent{
			actions.Label{
				Label: "Color",
				Component: discordgo.TextInput{
					CustomID:  "embed:color",
					MaxLength: 7,
					Value:     fmt.Sprintf("#%06x", currentEmbed.Color),
					Style:     discordgo.TextInputShort,
				},
			},
		})
	case "embed:image":
		var currentImage discordgo.MessageEmbedImage
		if currentEmbed.Image != nil {
			currentImage = *currentEmbed.Image
		}

		modalResponse(s, i, "Edit Embed Image", "embed:update", []discordgo.MessageComponent{
			actions.Label{
				Label: "Image URL",
				Component: discordgo.TextInput{
					CustomID:    "embed:image",
					Value:       currentImage.URL,
					Placeholder: "https://example.com/image.png",
					Style:       discordgo.TextInputShort,
				},
			},
		})
	case "embed:thumbnail":
		var currentThumbnail discordgo.MessageEmbedThumbnail
		if currentEmbed.Thumbnail != nil {
			currentThumbnail = *currentEmbed.Thumbnail
		}

		modalResponse(s, i, "Edit Embed Image", "embed:update", []discordgo.MessageComponent{
			actions.Label{
				Label: "Thumbnail URL",
				Component: discordgo.TextInput{
					CustomID:    "embed:thumbnail",
					Value:       currentThumbnail.URL,
					Placeholder: "https://example.com/image.png",
					Style:       discordgo.TextInputShort,
				},
			},
		})
	case "embed:footer":
		var currentFooter discordgo.MessageEmbedFooter
		if currentEmbed.Footer != nil {
			currentFooter = *currentEmbed.Footer
		}

		modalResponse(s, i, "Edit Embed Footer", "embed:update", []discordgo.MessageComponent{
			actions.Label{
				Label: "Text",
				Component: discordgo.TextInput{
					CustomID:  "embed:footer:text",
					MaxLength: 2048,
					Value:     currentFooter.Text,
					Style:     discordgo.TextInputShort,
				},
			},
			actions.Label{
				Label: "Icon URL",
				Component: discordgo.TextInput{
					CustomID:    "embed:footer:icon_url",
					Placeholder: "https://example.com/image.png",
					Value:       currentFooter.IconURL,
					Style:       discordgo.TextInputShort,
				},
			},
		})
	}
}

func (b *Bot) handleModalInteraction(s *discordgo.Session, i handler.Interaction, data discordgo.ModalSubmitInteractionData) {
	var currentEmbed discordgo.MessageEmbed
	if len(i.Interaction().Message.Embeds) > 0 {
		currentEmbed = *i.Interaction().Message.Embeds[0]
	}

	inputs := make(map[string]string)
	var handleComponent func(c discordgo.MessageComponent)
	handleComponent = func(c discordgo.MessageComponent) {
		switch comp := c.(type) {
		case *discordgo.ActionsRow:
			for _, child := range comp.Components {
				handleComponent(child)
			}
		case *discordgo.TextInput:
			inputs[comp.CustomID] = comp.Value
		case *actions.Label:
			handleComponent(comp.Component)
		}
	}

	for _, comp := range data.Components {
		handleComponent(comp)
	}

	switch data.CustomID {
	case "embed:update":
		for customID, value := range inputs {
			switch customID {
			case "embed:author:name":
				if currentEmbed.Author == nil {
					currentEmbed.Author = &discordgo.MessageEmbedAuthor{
						Name: value,
					}
				} else {
					currentEmbed.Author.Name = value
				}
			case "embed:author:url":
				if currentEmbed.Author == nil {
					currentEmbed.Author = &discordgo.MessageEmbedAuthor{
						URL: value,
					}
				} else {
					currentEmbed.Author.URL = value
				}
			case "embed:author:icon_url":
				if currentEmbed.Author == nil {
					currentEmbed.Author = &discordgo.MessageEmbedAuthor{
						IconURL: value,
					}
				} else {
					currentEmbed.Author.IconURL = value
				}
			case "embed:title":
				currentEmbed.Title = value
			case "embed:description":
				currentEmbed.Description = value
			case "embed:color":
				if len(value) == 7 {
					color, err := strconv.ParseInt(value[1:], 16, 0)
					if err == nil {
						currentEmbed.Color = int(color)
					}
				}
			case "embed:image":
				if currentEmbed.Image == nil {
					currentEmbed.Image = &discordgo.MessageEmbedImage{
						URL: value,
					}
				} else {
					currentEmbed.Image.URL = value
				}
			case "embed:thumbnail":
				if currentEmbed.Thumbnail == nil {
					currentEmbed.Thumbnail = &discordgo.MessageEmbedThumbnail{
						URL: value,
					}
				} else {
					currentEmbed.Thumbnail.URL = value
				}
			case "embed:footer:text":
				if currentEmbed.Footer == nil {
					currentEmbed.Footer = &discordgo.MessageEmbedFooter{
						Text: value,
					}
				} else {
					currentEmbed.Footer.Text = value
				}
			case "embed:footer:icon_url":
				if currentEmbed.Footer == nil {
					currentEmbed.Footer = &discordgo.MessageEmbedFooter{
						IconURL: value,
					}
				} else {
					currentEmbed.Footer.IconURL = value
				}
			}
		}
	case "embed:send":
		username := inputs["username"]
		avatarURL := inputs["avatar_url"]

		_, err := b.SendMessageToChannel(context.Background(), i.Interaction().ChannelID, &discordgo.WebhookParams{
			Username:  username,
			AvatarURL: avatarURL,
			Embeds:    []*discordgo.MessageEmbed{&currentEmbed},
		})
		if err != nil {
			textResponse(s, i, fmt.Sprintf("Failed to send message: `%e`", err))
			return
		}
	}

	i.Respond(&discordgo.InteractionResponseData{
		Embeds:     []*discordgo.MessageEmbed{&currentEmbed},
		Components: embedEditComponent(),
	}, discordgo.InteractionResponseUpdateMessage)
}

func modalResponse(s *discordgo.Session, i handler.Interaction, title string, customID string, components []discordgo.MessageComponent) {
	i.Respond(&discordgo.InteractionResponseData{
		Title:      title,
		CustomID:   customID,
		Components: components,
	}, discordgo.InteractionResponseModal)
}
