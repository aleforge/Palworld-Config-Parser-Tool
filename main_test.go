package main

import (
	"strings"
	"testing"
)

const sampleINI = `[/Script/Pal.PalGameWorldSettings]
OptionSettings=(Difficulty=None,ServerName="Default Palworld Server",ServerDescription="",CrossplayPlatforms=(Steam,Xbox,PS5,Mac),RandomizerSeed=,BanListURL="https://api.palworldgame.com/api/banlist.txt")
`

func rawValue(content string, key string) string {
	search := key + "="
	pos := strings.Index(content, search)
	if pos == -1 {
		return "<missing>"
	}
	start := pos + len(search)
	end := valueEndIndex(content, start)
	return content[start:end]
}

func TestSetINIValueServerNameWithParenthesesIdempotent(t *testing.T) {
	name := "Palworld Roleplay 1.0 - Second Wind (Beta) Discord: ZvDHtkP3dx"
	content := []byte(sampleINI)

	setINIValue(&content, "ServerName", name, true)
	first := string(content)
	setINIValue(&content, "ServerName", name, true)
	second := string(content)

	if first != second {
		t.Fatalf("rewrite was not idempotent\nfirst:\n%s\nsecond:\n%s", first, second)
	}
	want := `"` + name + `"`
	if got := rawValue(second, "ServerName"); got != want {
		t.Fatalf("ServerName=%s, want %s", got, want)
	}
	if got := rawValue(second, "ServerDescription"); got != `""` {
		t.Fatalf("ServerDescription was clobbered: %s", got)
	}
}

func TestSetINIValueRepairsCorruptedServerName(t *testing.T) {
	name := "Palworld Roleplay 1.0 - Second Wind (Beta) Discord: ZvDHtkP3dx"
	leftover := `) Discord: ZvDHtkP3dx"`
	corrupted := `[/Script/Pal.PalGameWorldSettings]
OptionSettings=(Difficulty=None,ServerName="` + name + `"` + leftover + leftover + leftover + `,ServerDescription="Discord: ZvDHtkP3dx | Long-form RP based PvP",BanListURL="https://api.palworldgame.com/api/banlist.txt")
`
	content := []byte(corrupted)
	setINIValue(&content, "ServerName", name, true)

	got := string(content)
	if strings.Contains(got, `dx") Discord:`) {
		t.Fatalf("leftover corruption still present:\n%s", got)
	}
	want := `"` + name + `"`
	if raw := rawValue(got, "ServerName"); raw != want {
		t.Fatalf("ServerName=%s, want %s\nfile:\n%s", raw, want, got)
	}
	if !strings.Contains(got, `ServerName="`+name+`",ServerDescription=`) {
		t.Fatalf("ServerName was not followed by the next field:\n%s", got)
	}
	if raw := rawValue(got, "ServerDescription"); raw != `"Discord: ZvDHtkP3dx | Long-form RP based PvP"` {
		t.Fatalf("ServerDescription was clobbered: %s", raw)
	}
}

func TestSetINIValueServerNameWithComma(t *testing.T) {
	name := "Hello, World Community Server"
	content := []byte(sampleINI)
	setINIValue(&content, "ServerName", name, true)

	got := string(content)
	if raw := rawValue(got, "ServerName"); raw != `"`+name+`"` {
		t.Fatalf("ServerName=%s", raw)
	}
	if raw := rawValue(got, "ServerDescription"); raw != `""` {
		t.Fatalf("ServerDescription was clobbered: %s", raw)
	}
}

func TestSetINIValueCrossplayPlatformsTuple(t *testing.T) {
	content := []byte(sampleINI)
	value := "(Steam,Xbox,PS5,Mac)"
	setINIValue(&content, "CrossplayPlatforms", value, false)

	got := string(content)
	if raw := rawValue(got, "CrossplayPlatforms"); raw != value {
		t.Fatalf("CrossplayPlatforms=%s, want %s\nfile:\n%s", raw, value, got)
	}
	if raw := rawValue(got, "RandomizerSeed"); raw != "" {
		t.Fatalf("RandomizerSeed was clobbered: %q", raw)
	}

	setINIValue(&content, "CrossplayPlatforms", value, false)
	if string(content) != got {
		t.Fatalf("CrossplayPlatforms rewrite was not idempotent")
	}
}

func TestSetINIValueLastFieldNoTrailingComma(t *testing.T) {
	content := []byte(sampleINI)
	url := "https://example.com/banlist.txt"
	setINIValue(&content, "BanListURL", url, true)

	got := string(content)
	if raw := rawValue(got, "BanListURL"); raw != `"`+url+`"` {
		t.Fatalf("BanListURL=%s\nfile:\n%s", raw, got)
	}
	if !strings.HasSuffix(strings.TrimSpace(got), `")`) {
		t.Fatalf("OptionSettings closer missing:\n%s", got)
	}

	setINIValue(&content, "BanListURL", url, true)
	if string(content) != got {
		t.Fatalf("BanListURL rewrite was not idempotent")
	}
}

func TestSetINIValueEmptyUnquotedField(t *testing.T) {
	content := []byte(sampleINI)
	setINIValue(&content, "RandomizerSeed", "abc123", false)

	got := string(content)
	if raw := rawValue(got, "RandomizerSeed"); raw != "abc123" {
		t.Fatalf("RandomizerSeed=%q\nfile:\n%s", raw, got)
	}
	if raw := rawValue(got, "BanListURL"); raw != `"https://api.palworldgame.com/api/banlist.txt"` {
		t.Fatalf("BanListURL was clobbered: %s", raw)
	}

	setINIValue(&content, "RandomizerSeed", "", false)
	got = string(content)
	if raw := rawValue(got, "RandomizerSeed"); raw != "" {
		t.Fatalf("expected empty RandomizerSeed, got %q\nfile:\n%s", raw, got)
	}
}

func TestValueEndIndexQuotedParentheses(t *testing.T) {
	s := `ServerName="Palworld Roleplay 1.0 - Second Wind (Beta) Discord: ZvDHtkP3dx",ServerDescription="ok"`
	start := strings.Index(s, "=") + 1
	end := valueEndIndex(s, start)
	if s[end] != ',' {
		t.Fatalf("expected delimiter ',', got %q at %d in %s", s[end], end, s)
	}
	if got := s[start:end]; got != `"Palworld Roleplay 1.0 - Second Wind (Beta) Discord: ZvDHtkP3dx"` {
		t.Fatalf("value span = %s", got)
	}
}
