package main

import "strings"

func validUILanguage(language string) bool {
	if len(language) != 2 && len(language) != 5 {
		return false
	}
	for i := 0; i < len(language); i++ {
		c := language[i]
		if i == 2 && len(language) == 5 {
			if c != '-' {
				return false
			}
			continue
		}
		if len(language) == 5 && i > 2 {
			if c < 'A' || c > 'Z' {
				return false
			}
		} else if c < 'a' || c > 'z' {
			return false
		}
	}
	_, err := assets.ReadFile("locales/" + strings.TrimSpace(language) + ".json")
	return err == nil
}
