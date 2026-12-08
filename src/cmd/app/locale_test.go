package main

import "testing"

func TestUILanguageMustMatchEmbeddedLocalePack(t *testing.T) {
	for _, language := range []string{"en", "ru"} {
		if !validUILanguage(language) {
			t.Fatalf("embedded locale %q was rejected", language)
		}
	}
	for _, language := range []string{"", "xx", "../en", "en/ru", "en-us", "en-US"} {
		if validUILanguage(language) {
			t.Fatalf("unsupported locale %q was accepted", language)
		}
	}
}
