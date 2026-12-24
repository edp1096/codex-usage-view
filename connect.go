package main

var usagePages = [3]string{
	"https://chatgpt.com/codex/settings/usage",
	"https://opencode.ai/console",
	"https://commandcode.ai/usage",
}

const grantsPage = "https://platform.openai.com/settings/organization/billing/credit-grants"

func openGrants() { openPage(grantsPage) }

var openPage = launchBrowser
