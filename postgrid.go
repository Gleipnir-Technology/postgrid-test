package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// Address represents a mailing address used in letter requests
type Address struct {
	FirstName       string `json:"firstName,omitempty"`
	LastName        string `json:"lastName,omitempty"`
	CompanyName     string `json:"companyName,omitempty"`
	AddressLine1    string `json:"addressLine1,omitempty"`
	AddressLine2    string `json:"addressLine2,omitempty"`
	City            string `json:"city,omitempty"`
	ProvinceOrState string `json:"provinceOrState,omitempty"`
	PostalOrZip     string `json:"postalOrZip,omitempty"`
	CountryCode     string `json:"countryCode,omitempty"`
}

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

// CreateTemplateRequest represents the parameters for creating a new template
type CreateTemplateRequest struct {
	Description string `json:"description"`
	HTML        string `json:"html"`
}

// CreateLetterRequest represents the parameters for creating a new letter
type CreateLetterRequest struct {
	To             Address           `json:"to"`
	From           Address           `json:"from"`
	MergeVariables map[string]string `json:"mergeVariables"`
	Template       string            `json:"template"` // Template ID
}

// Letter represents a letter from the PostGrid API
type Letter struct {
	ID               string    `json:"id"`
	Object           string    `json:"object"`
	Live             bool      `json:"live"`
	AddressPlacement string    `json:"addressPlacement"`
	From             Contact   `json:"from"`
	To               Contact   `json:"to"`
	SendDate         string    `json:"sendDate"`
	Status           string    `json:"status"`
	Template         string    `json:"template"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
}

// PostGridClient is a simple API client for PostGrid
type PostGridClient struct {
	APIKey     string
	BaseURL    string
	HTTPClient *http.Client
}

/*
	{
	  "object": "list",
	  "limit": 10,
	  "skip": 0,
	  "totalCount": 1,
	  "data": [
	    {
	      "id": "template_c6HSqnsD1h2zoeHJ6Z9EEA",
	      "object": "template",
	      "live": false,
	      "deleted": false,
	      "description": "Test",
	      "html": "<b>Hello</b> updated world!",
	      "createdAt": "2020-11-12T23:15:46.750Z",
	      "updatedAt": "2020-11-12T23:16:36.142Z"
	    }
	  ]
	}
*/
type ResponseTemplateList struct {
	Object     string     `json:"object"`
	Limit      int        `json:"limit"`
	Skip       int        `json:"skip"`
	TotalCount int        `json:"totalCount"`
	Data       []Template `json:"data"`
}

// Template represents a template from the PostGrid API
type Template struct {
	ID          string    `json:"id"`
	Object      string    `json:"object"`
	Live        bool      `json:"live"`
	Deleted     bool      `json:"deleted"`
	Description string    `json:"description"`
	HTML        string    `json:"html"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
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

// CreateLetter creates a new letter using a template in the PostGrid API
func (c *PostGridClient) CreateLetter(letter *CreateLetterRequest) (*Letter, error) {
	request_body, err := json.Marshal(letter)
	if err != nil {
		return nil, fmt.Errorf("Failed to marshal letter request: %w", err)
	}
	// Create request
	url := fmt.Sprintf("%s/print-mail/v1/letters", c.BaseURL)
	req, err := http.NewRequest("POST", url, bytes.NewReader(request_body))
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
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	// Parse the response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %w", err)
	}

	var created_letter Letter
	log.Info().Bytes("body", body).Msg("unmarshalling")
	err = json.Unmarshal(body, &letter)
	if err != nil {
		return nil, fmt.Errorf("error unmarshaling JSON: %w", err)
	}

	debugSaveResponse(body)
	log.Info().Str("id", created_letter.ID).Msg("Made letter")

	return &created_letter, nil
}

// CreateTemplate creates a new template in the PostGrid API
func (c *PostGridClient) CreateTemplate(template *CreateTemplateRequest) (*Template, error) {
	// Create form data for URL-encoded request
	formData := url.Values{}
	formData.Add("description", template.Description)
	formData.Add("html", template.HTML)

	// Create request
	url := fmt.Sprintf("%s/print-mail/v1/templates", c.BaseURL)
	req, err := http.NewRequest("POST", url, strings.NewReader(formData.Encode()))
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	// Add headers
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("x-api-key", c.APIKey)
	req.Header.Set("Idempotency-Key", uuid.NewString()) // Generate unique idempotency key

	// Make the request
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error making request: %w", err)
	}
	defer resp.Body.Close()

	// Check for non-200 status codes
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	// Parse the response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %w", err)
	}

	var createdTemplate Template
	if err := json.Unmarshal(body, &createdTemplate); err != nil {
		return nil, fmt.Errorf("error unmarshaling JSON: %w", err)
	}

	return &createdTemplate, nil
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

// GetTemplates retrieves templates from the PostGrid API
func (c *PostGridClient) GetTemplates() (*ResponseTemplateList, error) {
	// Create request
	url := fmt.Sprintf("%s/print-mail/v1/templates", c.BaseURL)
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

	var templateList ResponseTemplateList
	if err := json.Unmarshal(body, &templateList); err != nil {
		return nil, fmt.Errorf("error unmarshaling JSON: %w", err)
	}

	return &templateList, nil
}
