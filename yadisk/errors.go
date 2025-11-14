package yadisk

import "fmt"

type APIError struct {
	Description string `json:"description"`
	Code        string `json:"error"`
}

func (e *APIError) Error() string {
	if e.Code == "" && e.Description == "" {
		return "Yandex.Disk API error"
	}
	return fmt.Sprintf("Yandex.Disk API error. Code: %s. Description: %s.", e.Code, e.Description)
}
