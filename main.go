package main

import (
	"fmt"
	"os"
)

func main() {
	config, err := parseConfig()
	if err != nil {
		fmt.Printf("Failed to parse config: %v", err)
		os.Exit(1)
	}

	templates_map, err := loadTemplatesMap()
	if err != nil {
		fmt.Printf("Failed to parse templates: %v", err)
		os.Exit(2)
	}

	// Create a new PostGrid client
	client := NewPostGridClient(config.PostgridAPIKey)

	// Get contacts
	/*
		contacts, err := client.GetContacts()
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}

		// Print the results
		fmt.Printf("Found %d contacts (total: %d)\n", len(contacts.Data), contacts.TotalCount)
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
		fmt.Printf("Failed to get templates: %v", err)
		os.Exit(3)
	}
	existing_templates_by_name := make(map[string]Template, 0)
	for _, t := range templates.Data {
		existing_templates_by_name[t.Description] = t
	}
	for name, _ := range templates_map {
		_, ok := existing_templates_by_name[name]
		if ok {
			continue
		}
		fmt.Printf("Need to add template %s\n", name)
	}
}
