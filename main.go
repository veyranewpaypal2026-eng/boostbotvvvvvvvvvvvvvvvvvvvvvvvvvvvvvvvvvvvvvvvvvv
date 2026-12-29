package main

import (
	"strings"

	"BoostTool/Core/Bot"
	"BoostTool/Core/Discord"
	KeyAuth "BoostTool/Core/Keyauth"
	"BoostTool/Core/Utils"

	title "github.com/lxi1400/GoTitle"
)

func main() {
	if err := KeyAuth.ValidateLicenseFile(); err != nil {
		Utils.LogError("License validation failed", "Error", err.Error())
		return
	}

	config, err := Utils.LoadConfig()
	if err != nil {
		Utils.LogError("Failed to load configuration", "Error", err.Error())
		return
	}

	windowTitle := "Boost Bot | V2.0.0"
	if supportServer := strings.TrimSpace(config.DiscordSettings.SupportServer); supportServer != "" {
		windowTitle += " | Support Server: " + supportServer
	}
	title.SetTitle(windowTitle)
	Utils.ClearScreen()
	Utils.PrintBanner()

	if config.CustomPersonalization.Onliner {
		go Discord.Websocket()
	}

	go Bot.Automation()
	Bot.StartBot()
}
