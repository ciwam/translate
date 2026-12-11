package offline

import "testing"

func TestLookupBuiltin(t *testing.T) {
	if got := Lookup("apple"); got != "苹果" {
		t.Errorf("Lookup(apple)=%q", got)
	}
	if got := Lookup("APPLE"); got != "苹果" {
		t.Errorf("case-insensitive: %q", got)
	}
	if got := Lookup("苹果"); got != "apple" {
		t.Errorf("Lookup(苹果)=%q", got)
	}
	if got := Lookup("permission denied"); got != "没有权限" {
		t.Errorf("phrase: %q", got)
	}
	if got := Lookup("not-a-dictionary-word"); got != "" {
		t.Errorf("unknown must be empty: %q", got)
	}
}

func TestUserGlossaryWins(t *testing.T) {
	SetUserGlossary("apple = 我要的自定义译法\n自定义词 = custom")
	if got := Lookup("apple"); got != "我要的自定义译法" {
		t.Errorf("user glossary must win: %q", got)
	}
	if got := Lookup("自定义词"); got != "custom" {
		t.Errorf("user zh term: %q", got)
	}
	if got := Lookup("hello"); got != "你好" {
		t.Errorf("builtin fallback: %q", got)
	}
}

func TestParseGlossaryArrows(t *testing.T) {
	SetUserGlossary("kernel -> 内核\n内核 -> kernel")
	if got := Lookup("kernel"); got != "内核" {
		t.Errorf("arrow en: %q", got)
	}
	if got := Lookup("内核"); got != "kernel" {
		t.Errorf("arrow zh: %q", got)
	}
}

func TestCedict(t *testing.T) {
	if got := CedictLookupEn("deployment"); got != "部署" {
		t.Errorf("cedict en: %q", got)
	}
	if got := CedictLookupZh("苹果"); got == "" {
		t.Error("cedict zh 苹果 must resolve")
	}
}
