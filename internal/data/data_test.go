package data

import (
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestCleanCategory(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{"Men's Road Running Shoes", "Running"},
		{"Nike Basketball Footwear", "Basketball"},
		{"Chuteira Soccer Pro", "Soccer"},
		{"Casual Lifestyle Sneaker", "Men's shoes"},
	}

	for _, tc := range cases {
		if got := CleanCategory(tc.raw); got != tc.want {
			t.Errorf("CleanCategory(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestBsonToMap(t *testing.T) {
	docs := []bson.M{
		{"url": "https://nike.com/a"},
		{"url": "https://nike.com/b"},
		{"other": 123},
	}

	got := BsonToMap(docs, "url")
	if len(got) != 2 {
		t.Fatalf("expected 2 entries in map, got %d", len(got))
	}
	if _, ok := got["https://nike.com/a"]; !ok {
		t.Fatal("expected https://nike.com/a in map")
	}
}
