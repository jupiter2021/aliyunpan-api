package openapi

import (
	"encoding/json"
	"testing"
)

func TestFileDownloadUrlResultUnmarshalStreamsUrl(t *testing.T) {
	body := []byte(`{
		"url": "",
		"streamsUrl": {
			"heic": "https://example.com/live.heic",
			"mov": "https://example.com/live.mov"
		}
	}`)

	result := &FileDownloadUrlResult{}
	if err := json.Unmarshal(body, result); err != nil {
		t.Fatalf("unmarshal streamsUrl: %v", err)
	}
	if result.StreamsUrl == nil {
		t.Fatal("expected StreamsUrl to be parsed")
	}
	if result.StreamsUrl.Heic != "https://example.com/live.heic" {
		t.Fatalf("unexpected heic stream: %q", result.StreamsUrl.Heic)
	}
	if result.StreamsUrl.Mov != "https://example.com/live.mov" {
		t.Fatalf("unexpected mov stream: %q", result.StreamsUrl.Mov)
	}
}

func TestFileDownloadUrlResultUnmarshalEmptyStreamsUrl(t *testing.T) {
	body := []byte(`{"url":"https://example.com/file.bin","streamsUrl":""}`)

	result := &FileDownloadUrlResult{}
	if err := json.Unmarshal(body, result); err != nil {
		t.Fatalf("unmarshal empty streamsUrl: %v", err)
	}
	if result.StreamsUrl != nil {
		t.Fatalf("expected nil StreamsUrl, got %#v", result.StreamsUrl)
	}
}
