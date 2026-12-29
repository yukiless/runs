package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"strings"
	"time"
)

type Entry struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Sub         string `json:"sub"`
	Kind        string `json:"kind"`
	State       string `json:"state"`
	Access      string `json:"access"`
	Reason      string `json:"reason"`
	Location    string `json:"location"`
	Path        string `json:"path"`
	App         string `json:"app"`
	Scope       string `json:"scope"`
	Key         string `json:"key"`
	Instances   int    `json:"instances,omitempty"`
	source      string
	fingerprint string
	approval    []byte
	pid         uint32
	created     int64
	window      uintptr
}

type Scan struct {
	Entries []Entry  `json:"entries"`
	Issues  []string `json:"issues"`
}

func (s *Scan) warn(topic string) {
	for _, v := range s.Issues {
		if v == topic {
			return
		}
	}
	s.Issues = append(s.Issues, topic)
}

func digest(parts ...string) string {
	h := sha256.New()
	for _, v := range parts {
		fmt.Fprintf(h, "%d:%s", len(v), v)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func base(path string) string {
	path = strings.ReplaceAll(path, "/", "\\")
	return strings.ToLower(path[strings.LastIndexByte(path, '\\')+1:])
}

func executable(command string) string {
	s := strings.TrimSpace(command)
	if strings.HasPrefix(s, `"`) {
		p, _, found := strings.Cut(s[1:], `"`)
		if found {
			return p
		}
		return ""
	}
	for _, suffix := range []string{".exe", ".sys"} {
		if i := strings.Index(strings.ToLower(s), suffix); i >= 0 && i+4 <= len(s) {
			p := s[:i+4]
			if strings.HasSuffix(strings.ToLower(p), suffix) {
				return p
			}
		}
	}
	if fields := strings.Fields(s); len(fields) > 0 {
		return fields[0]
	}
	return ""
}

var critical = map[string]string{
	"bfe":                   "security",
	"bits":                  "updates",
	"cryptsvc":              "security",
	"csrss":                 "core",
	"ctfmon":                "core",
	"dcomlaunch":            "rpc",
	"dhcp":                  "network",
	"dnscache":              "network",
	"dwm":                   "core",
	"eventlog":              "events",
	"explorer":              "core",
	"fontdrvhost":           "core",
	"keyiso":                "security",
	"lanmanworkstation":     "network",
	"logonui":               "core",
	"lsass":                 "core",
	"lsm":                   "core",
	"mpssvc":                "security",
	"msiserver":             "updates",
	"msmpeng":               "security",
	"netlogon":              "network",
	"nissrv":                "security",
	"nlasvc":                "network",
	"nsi":                   "network",
	"ntoskrnl":              "core",
	"plugplay":              "devices",
	"power":                 "devices",
	"profsvc":               "core",
	"registry":              "core",
	"rpceptmapper":          "rpc",
	"rpcss":                 "rpc",
	"samss":                 "core",
	"schedule":              "schedule",
	"securityhealth":        "security",
	"securityhealthservice": "security",
	"securityhealthsystray": "security",
	"sense":                 "security",
	"services":              "core",
	"sgrmbroker":            "security",
	"shellexperiencehost":   "core",
	"sihost":                "core",
	"smss":                  "core",
	"sppsvc":                "security",
	"svchost":               "core",
	"system":                "core",
	"taskhostw":             "core",
	"trustedinstaller":      "updates",
	"userinit":              "core",
	"usermanager":           "core",
	"usosvc":                "updates",
	"waasmedicsvc":          "updates",
	"wdboot":                "security",
	"wdfilter":              "security",
	"wdnisdrv":              "security",
	"wdnissvc":              "security",
	"windefend":             "security",
	"wininit":               "core",
	"winlogon":              "core",
	"wlansvc":               "network",
	"wpcmon":                "security",
	"wpcmonsvc":             "security",
	"wscsvc":                "security",
	"wuauserv":              "updates",
}

func hazard(e Entry) string {
	key := strings.TrimSuffix(strings.ToLower(e.Key), ".exe")
	file := strings.TrimSuffix(base(e.Path), ".exe")
	if r := critical[key]; r != "" {
		return r
	}
	if r := critical[file]; r != "" && (file != "svchost" || e.Kind == "running") {
		return r
	}
	text := strings.ToLower(e.Key + " " + e.Name + " " + e.Path + " " + e.Location)
	for _, marker := range []string{
		"security", "defender", "antivirus", "antimalware", "anti-malware",
		"firewall", "parental", "family safety", "familyfeatures", "safekids",
		"safefamily", "bitdefender", "sophos", "crowdstrike", "malwarebytes",
		"eset security", "ekrn.exe", "avast", "avg antivirus", "kaspersky",
		"mcafee", "norton", "sentinelone", "trend micro", "falcon sensor",
		"bitlocker", "webroot", "qustodio", "bark.us", "f-secure",
		"forticlient", "endpoint protection", "windows filtering",
	} {
		if strings.Contains(text, marker) {
			return "security"
		}
	}
	switch e.Kind {
	case "drivers":
		return "driver"
	case "tasks":
		if strings.HasPrefix(strings.ToLower(e.Location), `\microsoft\`) {
			return "windowsTask"
		}
	case "services":
		if e.State == "boot" || e.State == "system" {
			return "core"
		}
	}
	if e.source == "RunOnce" || e.source == "RunOnce32" {
		return "once"
	}
	if strings.Contains(strings.ToLower(e.Path), `\windows\`) {
		return "windows"
	}
	return ""
}

var consumer = map[string]string{
	"acrotray.exe":                  "Adobe Acrobat",
	"adobe creative cloud.exe":      "Creative Cloud",
	"adobecollabsync.exe":           "Adobe Collaboration Synchronizer",
	"adobeipcbroker.exe":            "Adobe IPC Broker",
	"amazon music.exe":              "Amazon Music",
	"applemusic.exe":                "Apple Music",
	"battle.net.exe":                "Battle.net",
	"bethesdanetlauncher.exe":       "Bethesda Launcher",
	"bloxstrap.exe":                 "Bloxstrap",
	"brave.exe":                     "Brave",
	"canva.exe":                     "Canva",
	"capcut.exe":                    "CapCut",
	"ccxprocess.exe":                "Adobe CCXProcess",
	"chatgpt.exe":                   "ChatGPT",
	"chrome.exe":                    "Google Chrome",
	"claude.exe":                    "Claude",
	"code.exe":                      "Visual Studio Code",
	"creative cloud.exe":            "Creative Cloud",
	"curseforge.exe":                "CurseForge",
	"cursor.exe":                    "Cursor",
	"deezer.exe":                    "Deezer",
	"discord.exe":                   "Discord",
	"discordcanary.exe":             "Discord Canary",
	"discorddevelopment.exe":        "Discord Development",
	"discordptb.exe":                "Discord PTB",
	"docker desktop.exe":            "Docker Desktop",
	"dropbox.exe":                   "Dropbox",
	"dropboxlauncher.exe":           "Dropbox",
	"duckduckgo.exe":                "DuckDuckGo",
	"eaapp.exe":                     "EA app",
	"eadesktop.exe":                 "EA app",
	"ealauncher.exe":                "EA Launcher",
	"epicgameslauncher.exe":         "Epic Games Launcher",
	"everything.exe":                "Everything",
	"f.lux.exe":                     "f.lux",
	"figma.exe":                     "Figma",
	"firefox.exe":                   "Firefox",
	"fishstrap.exe":                 "Fishstrap",
	"flux.exe":                      "f.lux",
	"galaxyclient.exe":              "GOG Galaxy",
	"gamedvr.exe":                   "Game DVR",
	"githubdesktop.exe":             "GitHub Desktop",
	"gog galaxy.exe":                "GOG Galaxy",
	"googledrivefs.exe":             "Google Drive",
	"googledrivestandalone.exe":     "Google Drive",
	"googledrivesync.exe":           "Google Drive",
	"grammarly.desktop.exe":         "Grammarly",
	"greenshot.exe":                 "Greenshot",
	"guilded.exe":                   "Guilded",
	"icloudphotos.exe":              "iCloud Photos",
	"icloudservices.exe":            "iCloud",
	"icue.exe":                      "Corsair iCUE",
	"idm.exe":                       "Internet Download Manager",
	"idman.exe":                     "Internet Download Manager",
	"itunes.exe":                    "iTunes",
	"jetbrains-toolbox.exe":         "JetBrains Toolbox",
	"lghub.exe":                     "Logitech G HUB",
	"lightshot.exe":                 "Lightshot",
	"line.exe":                      "LINE",
	"logioptionsplus.exe":           "Logi Options+",
	"lunar client.exe":              "Lunar Client",
	"medal.exe":                     "Medal",
	"megasync.exe":                  "MEGA",
	"messenger.exe":                 "Messenger",
	"minecraftlauncher.exe":         "Minecraft Launcher",
	"modrinth app.exe":              "Modrinth App",
	"ms-teams.exe":                  "Microsoft Teams",
	"msedge.exe":                    "Microsoft Edge",
	"msi afterburner.exe":           "MSI Afterburner",
	"msiafterburner.exe":            "MSI Afterburner",
	"notepad++.exe":                 "Notepad++",
	"notion.exe":                    "Notion",
	"nvbackend.exe":                 "NVIDIA Backend",
	"nvidia app.exe":                "NVIDIA App",
	"nvidia geforce experience.exe": "GeForce Experience",
	"nvidia share.exe":              "NVIDIA Share",
	"obs.exe":                       "OBS Studio",
	"obs32.exe":                     "OBS Studio",
	"obs64.exe":                     "OBS Studio",
	"obsidian.exe":                  "Obsidian",
	"onedrive.exe":                  "Microsoft OneDrive",
	"opera.exe":                     "Opera",
	"opera_autoupdate.exe":          "Opera Updater",
	"operagx.exe":                   "Opera GX",
	"outplayed.exe":                 "Outplayed",
	"overwolf.exe":                  "Overwolf",
	"overwolflauncher.exe":          "Overwolf",
	"playnite.desktopapp.exe":       "Playnite",
	"plex media server.exe":         "Plex Media Server",
	"plex.exe":                      "Plex",
	"postman.exe":                   "Postman",
	"powertoys.exe":                 "PowerToys",
	"protondrive.exe":               "Proton Drive",
	"qbittorrent.exe":               "qBittorrent",
	"radeonsoftware.exe":            "AMD Software",
	"raycast.exe":                   "Raycast",
	"razer synapse 3.exe":           "Razer Synapse",
	"razerappengine.exe":            "Razer Synapse",
	"riotclientservices.exe":        "Riot Client",
	"roblox.exe":                    "Roblox",
	"robloxplayer.exe":              "Roblox",
	"robloxplayerbeta.exe":          "Roblox",
	"robloxplayerinstaller.exe":     "Roblox Installer",
	"robloxplayerlauncher.exe":      "Roblox Launcher",
	"robloxstudiobeta.exe":          "Roblox Studio",
	"robloxstudioinstaller.exe":     "Roblox Studio Installer",
	"rockstargameslauncher.exe":     "Rockstar Games Launcher",
	"rtss.exe":                      "RivaTuner Statistics Server",
	"sharex.exe":                    "ShareX",
	"signal.exe":                    "Signal",
	"skype.exe":                     "Skype",
	"slack.exe":                     "Slack",
	"snagit32.exe":                  "Snagit",
	"spotify.exe":                   "Spotify",
	"steam.exe":                     "Steam",
	"steelseriesgg.exe":             "SteelSeries GG",
	"steelseriesggclient.exe":       "SteelSeries GG",
	"streamdeck.exe":                "Stream Deck",
	"streamlabs obs.exe":            "Streamlabs Desktop",
	"teams.exe":                     "Microsoft Teams",
	"teamspeak.exe":                 "TeamSpeak",
	"telegram.exe":                  "Telegram",
	"tidal.exe":                     "TIDAL",
	"tiktok.exe":                    "TikTok",
	"todoist.exe":                   "Todoist",
	"transmission-qt.exe":           "Transmission",
	"ts3client_win64.exe":           "TeamSpeak",
	"twitch.exe":                    "Twitch",
	"ubisoftconnect.exe":            "Ubisoft Connect",
	"ubisoftgamelauncher.exe":       "Ubisoft Game Launcher",
	"upc.exe":                       "Ubisoft Connect",
	"utorrent.exe":                  "µTorrent",
	"viber.exe":                     "Viber",
	"vivaldi.exe":                   "Vivaldi",
	"vivaldi_proxy.exe":             "Vivaldi",
	"vlc.exe":                       "VLC",
	"voicemoddesktop.exe":           "Voicemod",
	"wallpaper32.exe":               "Wallpaper Engine",
	"wallpaper64.exe":               "Wallpaper Engine",
	"warp.exe":                      "Warp",
	"webex.exe":                     "Webex",
	"wechat.exe":                    "WeChat",
	"whatsapp.exe":                  "WhatsApp",
	"whatsapp.root.exe":             "WhatsApp",
	"wps.exe":                       "WPS Office",
	"yandex.exe":                    "Yandex Browser",
	"zen.exe":                       "Zen Browser",
	"zoom.exe":                      "Zoom",
}

func recognized(path string) string {
	if app := consumer[base(path)]; app != "" {
		return app
	}
	lower := strings.ToLower(path)
	for _, app := range []string{
		"Discord", "DiscordCanary", "DiscordPTB", "Slack", "Notion",
		"Teams", "Figma", "Postman", "Signal", "Medal",
		"WhatsApp", "GitHubDesktop", "Guilded", "Claude", "TIDAL", "Outplayed",
	} {
		if strings.HasSuffix(lower, `\`+strings.ToLower(app)+`\update.exe`) {
			return consumer[strings.ToLower(app)+".exe"]
		}
	}
	return ""
}

func classify(e *Entry, signed bool) {
	e.Access = "readonly"
	if r := hazard(*e); r != "" {
		e.Reason = r
		e.Access = "protected"
		return
	}
	switch {
	case e.Kind == "tasks" || e.Kind == "services":
		e.Reason = e.Kind
	case e.Scope != "user":
		e.Reason = "machine"
	case e.State == "unknown":
		e.Reason = "unknown"
	case e.Kind == "running" && e.window == 0:
		e.Reason = "noWindow"
	case e.App == "":
		e.Reason = "unsupported"
	case !signed:
		e.Reason = "unverified"
	case e.Kind == "logon" && (e.source == "Run" || e.source == "StartupFolder") && (e.State == "enabled" || e.State == "disabled"):
		e.Access = "editable"
		e.Reason = "startup"
	case e.Kind == "running" && e.window != 0:
		e.Access = "closable"
		e.Reason = "close"
	default:
		e.Reason = "unverified"
	}
}

func approvalState(data []byte) string {
	if data == nil {
		return "enabled"
	}
	if len(data) != 12 {
		return "unknown"
	}
	switch binary.LittleEndian.Uint32(data) {
	case 2:
		return "enabled"
	case 3:
		return "disabled"
	}
	return "unknown"
}

func nextApproval(state string, now time.Time) []byte {
	data := make([]byte, 12)
	if state == "enabled" {
		data[0] = 3
		binary.LittleEndian.PutUint64(data[4:], uint64(now.UnixNano()/100+116444736000000000))
	} else if state == "disabled" {
		data[0] = 2
	} else {
		return nil
	}
	return data
}
