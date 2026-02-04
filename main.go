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
	// Create a new PostGrid client
	client := NewPostGridClient(config.PostgridAPIKey)

	// Get contacts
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
}
