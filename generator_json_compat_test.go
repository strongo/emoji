package main

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestGetGemoji_PreservesLegacyJSONSemantics(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[{"ALIASES":null,"Category":"smileys","DESCRIPTION":"grinning","Emoji":"😀","TAGS":["happy"]}]`))
	}))
	defer ts.Close()

	got, err := getGemoji(ts.URL)
	if err != nil {
		t.Fatalf("getGemoji: %v", err)
	}
	want := []GemojiEmoji{{
		Aliases:     nil,
		Category:    "smileys",
		Description: "grinning",
		Emoji:       "😀",
		Tags:        []string{"happy"},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("getGemoji() = %#v, want %#v", got, want)
	}
}
