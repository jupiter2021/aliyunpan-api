package aliyunpan

import (
	"encoding/json"
	"testing"
)

func TestGetFileDownloadUrlResultUnmarshalStreamsUrl(t *testing.T) {
	body := []byte(`{
		"url": "",
		"streams_url": {
			"heic": "https://example.com/live.heic",
			"mov": "https://example.com/live.mov"
		}
	}`)

	result := &GetFileDownloadUrlResult{}
	if err := json.Unmarshal(body, result); err != nil {
		t.Fatalf("unmarshal streams_url: %v", err)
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

func TestGetFileDownloadUrlResultUnmarshalOpenStreamsUrl(t *testing.T) {
	body := []byte(`{
		"url": "",
		"streamsUrl": {
			"jpeg": "https://example.com/live.jpg",
			"mov": "https://example.com/live.mov"
		}
	}`)

	result := &GetFileDownloadUrlResult{}
	if err := json.Unmarshal(body, result); err != nil {
		t.Fatalf("unmarshal streamsUrl: %v", err)
	}
	if result.StreamsUrl == nil {
		t.Fatal("expected StreamsUrl to be parsed")
	}
	if result.StreamsUrl.Jpeg != "https://example.com/live.jpg" {
		t.Fatalf("unexpected jpeg stream: %q", result.StreamsUrl.Jpeg)
	}
}

func TestGetFileDownloadUrlResultUnmarshalEmptyStreamsUrl(t *testing.T) {
	body := []byte(`{"url":"https://example.com/file.bin","streams_url":""}`)

	result := &GetFileDownloadUrlResult{}
	if err := json.Unmarshal(body, result); err != nil {
		t.Fatalf("unmarshal empty streams_url: %v", err)
	}
	if result.StreamsUrl != nil {
		t.Fatalf("expected nil StreamsUrl, got %#v", result.StreamsUrl)
	}
}
