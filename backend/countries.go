package main

import (
	_ "embed"
	"encoding/json"
	"strings"
)

type countryLabel struct {
	NameEN string `json:"name_en"`
	NameZH string `json:"name_zh"`
}

// countries.json is shared with the frontend's registration options and translations.
//
//go:embed countries.json
var countryCatalogJSON []byte

var countryCatalog = loadCountryCatalog()

func loadCountryCatalog() map[string]countryLabel {
	var countries map[string]countryLabel
	if err := json.Unmarshal(countryCatalogJSON, &countries); err != nil {
		panic("invalid embedded country catalog: " + err.Error())
	}
	return countries
}

func isValidUserCountry(country string) bool {
	_, ok := countryCatalog[strings.ToUpper(strings.TrimSpace(country))]
	return ok
}

func getCountryName(countryCode string) string {
	if country, ok := countryCatalog[strings.ToUpper(strings.TrimSpace(countryCode))]; ok {
		return country.NameZH + "(" + country.NameEN + ")"
	}
	return countryCode
}
