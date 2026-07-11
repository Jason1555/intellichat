package ai

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
)

type OllamaRequest struct {
	Prompt string `json:"prompt"`
	Model  string `json:"model"`
	Stream bool   `json:"stream"`
}

type OllamaResponse struct {
	Response string `json:"response"`
}

func Ask(prompt string) (string, error) {
	data := OllamaRequest{
		Prompt: prompt,
		Model:  "teacher",
		Stream: false,
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return "", err
	}

	response, err := http.Post("http://localhost:11434/api/generate", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("Error with Ollama: %v", err)
		return "", err
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return "", err
	}

	var ollamaResponse OllamaResponse
	err = json.Unmarshal(body, &ollamaResponse)
	if err != nil {
		return "", err
	}

	return ollamaResponse.Response, nil
}
