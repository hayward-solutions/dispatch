package handlers

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/hayward-solutions/dispatch.v2/internal/engine"
)

func TestReassembleList(t *testing.T) {
	tests := []struct {
		name string
		form url.Values
		want string
	}{
		{"no count", url.Values{}, `[]`},
		{"zero items", url.Values{"var_regions__count": {"0"}}, `[]`},
		{"only blank items", url.Values{
			"var_regions__count":   {"1"},
			"var_regions__list__0": {""},
		}, `[]`},
		{"skips blank items", url.Values{
			"var_regions__count":   {"3"},
			"var_regions__list__0": {"eu-west-2"},
			"var_regions__list__1": {""},
			"var_regions__list__2": {"us-east-1"},
		}, `["eu-west-2","us-east-1"]`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &http.Request{Form: tt.form}
			got, err := reassembleList(r, "regions", &engine.VarType{Kind: engine.TypeString})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}
