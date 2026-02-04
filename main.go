package main

import (
	"fmt"
	"os"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func main() {
	config, err := parseConfig()
	if err != nil {
		fmt.Printf("Failed to parse config: %v", err)
		os.Exit(1)
	}

	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	templates_map, err := loadTemplatesMap()
	if err != nil {
		log.Error().Err(err).Msg("Failed to parse templates")
		os.Exit(2)
	}

	// Create a new PostGrid client
	client := NewPostGridClient(config.PostgridAPIKey)

	// Get contacts
	/*
		contacts, err := client.GetContacts()
		if err != nil {
			log.Error().Err(err).Msg("Failed to get contacts")
			return
		}

		// Print the results
		log.Info().Int("count", len(contacts.Data)).Int("total", contacts.TotalCount).Msg("Found contacts")
		for _, contact := range contacts.Data {
			fmt.Printf("- %s %s in %s, %s\n",
				contact.FirstName,
				contact.CompanyName,
				contact.City,
				contact.CountryCode)
		}
	*/
	templates, err := client.GetTemplates()
	if err != nil {
		log.Error().Err(err).Msg("Failed to get templates")
		os.Exit(3)
	}
	existing_templates_by_name := make(map[string]Template, 0)
	for _, t := range templates.Data {
		existing_templates_by_name[t.Description] = t
		log.Info().Str("name", t.Description).Msg("Found template")
	}
	for name, content := range templates_map {
		_, ok := existing_templates_by_name[name]
		if ok {
			continue
		}
		templateReq := &CreateTemplateRequest{
			Description: name,
			HTML:        content,
		}

		t, err := client.CreateTemplate(templateReq)
		if err != nil {
			log.Error().Err(err).Msg("Error creating template")
			return
		}
		log.Info().Str("id", t.ID).Msg("Created template")
		existing_templates_by_name[name] = *t
	}
	templateID := existing_templates_by_name["template/pool-compliance-letter.html"].ID
	letterReq := &CreateLetterRequest{
		To: Address{
			FirstName:       "Ben",
			LastName:        "Sperry",
			CompanyName:     "Delta MVCD",
			AddressLine1:    "456 Nowhere",
			AddressLine2:    "floor 13",
			City:            "Visalia",
			ProvinceOrState: "CA",
			PostalOrZip:     "91234",
		},
		From: Address{
			FirstName:       "Eli",
			LastName:        "Ribble",
			CompanyName:     "Gleipnir",
			AddressLine1:    "123 Somewhere",
			AddressLine2:    "floor 7",
			City:            "Gilbert",
			ProvinceOrState: "AZ",
			PostalOrZip:     "85219",
		},
		MergeVariables: map[string]string{
			"AerialPhotoDate": "yesterday",
			"AerialPhotoUrl":  "https://contracosta.news/wp-content/uploads/2023/04/Contra-Costa-Mosquito-Vector-Pools.gif",
			"CurrentDate":     "Feb 6, 2025",
			"DueDate":         "tomorrow",
			"OfficialName":    "Mr T",
			"PropertyAddress": "11235 Fibonacci Lane",
			"ReportID":        "ABC-123",
			"Reasons":         "<li>Your pool is visibly green</li><li>Your neighbors sent us pics of you, you dirty, dirty beast.</li>",
		},
		Template: templateID,
	}

	letter, err := client.CreateLetter(letterReq)
	if err != nil {
		log.Error().Err(err).Msg("Error creating letter")
		os.Exit(4)
	}

	log.Info().Str("id", letter.ID).Str("id", letter.ID).Str("object", letter.Object).Bool("live", letter.Live).Str("addressplacement", letter.AddressPlacement).Str("from", letter.From.ID).Str("to", letter.To.ID).Str("senddate", letter.SendDate).Str("status", letter.Status).Str("template", letter.Template).Time("createdat", letter.CreatedAt).Time("updatedat", letter.UpdatedAt).Msg("Created letter")
}
