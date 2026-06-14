package icefire

import (
	"testing"
)

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "icefire" {
		t.Errorf("Scheme = %q, want icefire", info.Scheme)
	}
	if len(info.Hosts) == 0 || info.Hosts[0] != Host {
		t.Errorf("Hosts = %v, want [%s]", info.Hosts, Host)
	}
	if info.Identity.Binary != "icefire" {
		t.Errorf("Identity.Binary = %q, want icefire", info.Identity.Binary)
	}
}

func TestClassify(t *testing.T) {
	typ, id, err := Domain{}.Classify("583")
	if err != nil {
		t.Fatalf("Classify: %v", err)
	}
	if typ != "character" {
		t.Errorf("type = %q, want character", typ)
	}
	if id != "583" {
		t.Errorf("id = %q, want 583", id)
	}
}

func TestLocate(t *testing.T) {
	got, err := Domain{}.Locate("character", "583")
	if err != nil {
		t.Fatalf("Locate: %v", err)
	}
	if got == "" {
		t.Error("Locate returned empty URL")
	}
}
