package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
		t.Fatal(err)
	}
	if health["agente"] != "ara1952" || health["porta"] != float64(19520) || health["ok"] != true {
		t.Fatalf("bad health: %v", health)
	}
	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	var r MenuResult
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		t.Fatal(err)
	}
	if len(r.Items) != 5 {
		t.Fatalf("demo items = %d", len(r.Items))
	}
}

func TestPostMenuAndError(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	body := `{"capacity_min":120,"items":[{"name":"Taco","price":18,"cost":5,"prep_min":4,"expected_sales":50}]}`
	resp, err := http.Post(srv.URL+"/api/menu", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var r MenuResult
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		t.Fatal(err)
	}
	if r.Items[0].Margin != 13 {
		t.Fatalf("margin = %v", r.Items[0].Margin)
	}
	resp, err = http.Post(srv.URL+"/api/menu", "application/json", strings.NewReader(`{"items":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 400 {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}
