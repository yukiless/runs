package main

import (
	"embed"
	"encoding/base64"
	"encoding/json"
	"runs/internal/release"
	"strings"
)

var (
	appVersion   = release.Notes[0].Version
	repositoryID string
	releaseKey   string
)

func updateClient() release.Client {
	return release.Client{Repository: repositoryID, PublicKey: releaseKey, Version: appVersion}
}

//go:embed ui/*
var assets embed.FS

func asset(name string) string {
	data, err := assets.ReadFile("ui/" + name)
	if err != nil {
		panic(err)
	}
	return string(data)
}

func renderPage(token string, settings Settings) string {
	build, _ := json.Marshal(map[string]any{
		"version": appVersion, "updates": updateClient().Enabled(),
		"notes": release.Notes, "showNotes": release.Notes[0].NewerThan(settings.LastNotes),
	})
	notices, _ := json.Marshal(asset("notices.txt"))
	style := strings.NewReplacer(
		"__INTER__", base64.StdEncoding.EncodeToString([]byte(asset("inter.woff2"))),
		"__ARABIC__", base64.StdEncoding.EncodeToString([]byte(asset("arabic.woff2"))),
	).Replace(asset("style.css"))
	return strings.NewReplacer(
		"__BUILD__", string(build),
		"__STYLE__", style+asset("themes.css")+strings.ReplaceAll(asset("navigation.css"), "__SCENES__", base64.StdEncoding.EncodeToString([]byte(asset("scenes.webp")))),
		"__ICONS__", asset("icons.js"),
		"__STRINGS__", asset("languages.js"),
		"__APP__", strings.ReplaceAll(asset("app.js"), "__NAVIGATION__", asset("navigation.js")),
		"__TOKEN__", token,
		"__LANG__", settings.Language,
		"__THEME__", themeName(settings.Theme),
		"__THEMES__", asset("themes.js"),
		"__MARK__", asset("mark.svg"),
		"__PATCH_ART__", asset("patch.svg"),
		"__NOTICES__", string(notices),
	).Replace(asset("index.html"))
}
