package main

import plugins "github.com/goharbormaster/harbormaster/pkg/plugins"

// Connection fields rendered by the host UI in every scope editor
// (Settings → Barrelmen, domain detail, cluster Barrelmen tab).
// Values arrive in Init keyed by schema key. Give every field a Hint:
// it is shown in the press-to-show info panel next to the label.
var ConnectionSchema = []plugins.ConnFieldSchema{
	{
		Key:         "endpoint",
		Label:       "Endpoint URL",
		Type:        "text",
		Placeholder: "https://hooks.example.com/harbormaster",
		Hint:        "URL that receives each alert as a JSON POST body (the full Alert struct). Use an https:// URL.",
		Required:    true,
	},
	{
		Key:   "token",
		Label: "Bearer token (optional)",
		Type:  "password",
		Hint:  "Optional bearer token sent as an Authorization header. Leave empty if the endpoint needs no auth.",
	},
}
