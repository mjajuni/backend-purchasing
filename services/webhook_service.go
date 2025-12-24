package services

import (
	"bytes"
	"encoding/json"
	"net/http"
)

func SendWebhook(payload interface{}) {
	url := "https://webhook.site/your-url"
	data, _ := json.Marshal(payload)

	http.Post(url, "application/json", bytes.NewBuffer(data))
}
