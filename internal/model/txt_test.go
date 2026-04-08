package model_test

import (
	"reflect"
	"testing"

	"github.com/tal/mdns-survey/internal/model"
)

func TestParseTXTLines(t *testing.T) {
	t.Parallel()
	got := model.ParseTXTLines([]string{"path=/", "a=b", "empty="})
	want := map[string]string{"path": "/", "a": "b", "empty": ""}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v want %#v", got, want)
	}
}
