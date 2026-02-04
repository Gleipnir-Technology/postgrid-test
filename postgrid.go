package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// Contact represents a single contact from the PostGrid API
type Contact struct {
	ID              string    `json:"id"`
	Object          string    `json:"object"`
	Live            bool      `json:"live"`
	AddressLine1    string    `json:"addressLine1"`
	AddressLine2    string    `json:"addressLine2"`
	AddressStatus   string    `json:"addressStatus"`
	City            string    `json:"city"`
	CompanyName     string    `json:"companyName"`
	Country         string    `json:"country"`
	CountryCode     string    `json:"countryCode"`
	FirstName       string    `json:"firstName"`
	PostalOrZip     string    `json:"postalOrZip"`
	ProvinceOrState string    `json:"provinceOrState"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

// ContactListResponse represents the response from the contacts endpoint
type ContactListResponse struct {
	Object     string    `json:"object"`
	Limit      int       `json:"limit"`
	Skip       int       `json:"skip"`
	TotalCount int       `json:"totalCount"`
	Data       []Contact `json:"data"`
}

// PostGridClient is a simple API client for PostGrid
type PostGridClient struct {
	APIKey     string
	BaseURL    string
	HTTPClient *http.Client
}

// NewPostGridClient creates a new PostGrid API client
func NewPostGridClient(apiKey string) *PostGridClient {
	return &PostGridClient{
		APIKey:  apiKey,
		BaseURL: "https://api.postgrid.com",
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetContacts retrieves contacts from the PostGrid API
func (c *PostGridClient) GetContacts() (*ContactListResponse, error) {
	// Create request
	url := fmt.Sprintf("%s/print-mail/v1/contacts", c.BaseURL)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	// Add headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.APIKey)
	req.Header.Set("Idempotency-Key", uuid.NewString()) // Generate unique idempotency key

	// Make the request
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error making request: %w", err)
	}
	defer resp.Body.Close()

	// Check for non-200 status codes
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	// Parse the response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %w", err)
	}

	var contactsList ContactListResponse
	if err := json.Unmarshal(body, &contactsList); err != nil {
		return nil, fmt.Errorf("error unmarshaling JSON: %w", err)
	}

	return &contactsList, nil
}
