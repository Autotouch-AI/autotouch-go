package autotouch_test

import (
	"context"
	"errors"
	"fmt"
	"log"

	autotouch "github.com/Autotouch-AI/autotouch-go"
)

func ExampleNewClientFromEnv() {
	client, err := autotouch.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	auth, err := client.Auth.Check(context.Background())
	if err != nil {
		var apiErr *autotouch.APIError
		if errors.As(err, &apiErr) && apiErr.IsAuthError() {
			log.Fatal("invalid or expired API key")
		}
		log.Fatal(err)
	}

	fmt.Println(auth.Email, auth.GrantedScopes)
}

func ExampleLeadsService_UpsertByEmail() {
	client, err := autotouch.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	lead, err := client.Leads.UpsertByEmail(context.Background(), "alex@acme.com", &autotouch.CreateLeadRequest{
		FirstName:     "Alex",
		LastName:      "Rivera",
		Title:         "VP of Sales",
		CompanyName:   "Acme Corp",
		CompanyDomain: "acme.com",
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(lead.ID, lead.PrimaryEmail())
}

func ExampleCompaniesService_Create() {
	client, err := autotouch.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	company, err := client.Companies.Create(context.Background(), &autotouch.CreateCompanyRequest{
		Name:          "Acme Corp",
		Domain:        "acme.com",
		Industry:      "Software",
		EmployeeCount: "120",
		City:          "New York",
		Country:       "United States",
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(company.ID, company.Domain)
}
