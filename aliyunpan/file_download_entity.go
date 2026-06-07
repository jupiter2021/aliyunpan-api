package aliyunpan

import (
	"encoding/json"
	"net/http"
)

type (
	DownloadFuncCallback func(httpMethod, fullUrl string, headers map[string]string) (resp *http.Response, err error)

	// FileDownloadRange 分片。0-100,101-200,201-300...
	FileDownloadRange struct {
		// 起始值，包含
		Offset int64
		// 结束值，包含
		End int64
	}

	// GetFileDownloadUrlParam 获取文件下载链接
	GetFileDownloadUrlParam struct {
		DriveId   string `json:"drive_id"`
		FileId    string `json:"file_id"`
		ExpireSec int    `json:"expire_sec"`
	}

	// GetFileDownloadUrlResult 获取文件下载链接返回值
	GetFileDownloadUrlResult struct {
		Method      string `json:"method"`
		Url         string `json:"url"`
		InternalUrl string `json:"internal_url"`
		CdnUrl      string `json:"cdn_url"`
		Expiration  string `json:"expiration"`
		Size        int64  `json:"size"`
		Ratelimit   struct {
			PartSpeed int64 `json:"part_speed"`
			PartSize  int64 `json:"part_size"`
		} `json:"ratelimit"`
		// StreamsUrl 文件是 livp 时有值，包含图片和视频两个下载流
		StreamsUrl  *ShareAlbumFileStreamUrlItem `json:"-"`
		Description string                       `json:"description"`
	}
)

// UnmarshalJSON parses both webapi streams_url and openapi streamsUrl responses.
func (r *GetFileDownloadUrlResult) UnmarshalJSON(data []byte) error {
	type alias GetFileDownloadUrlResult
	aux := struct {
		StreamsUrl      json.RawMessage `json:"streams_url"`
		StreamsUrlCamel json.RawMessage `json:"streamsUrl"`
		*alias
	}{
		alias: (*alias)(r),
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if stream, ok := parseDownloadStreamsUrl(aux.StreamsUrl); ok {
		r.StreamsUrl = stream
	} else if stream, ok := parseDownloadStreamsUrl(aux.StreamsUrlCamel); ok {
		r.StreamsUrl = stream
	}
	return nil
}

func parseDownloadStreamsUrl(raw json.RawMessage) (*ShareAlbumFileStreamUrlItem, bool) {
	if len(raw) == 0 || string(raw) == "null" || string(raw) == `""` {
		return nil, false
	}
	stream := &ShareAlbumFileStreamUrlItem{}
	if err := json.Unmarshal(raw, stream); err == nil {
		if stream.Heic != "" || stream.Jpeg != "" || stream.Mov != "" {
			return stream, true
		}
	}
	return nil, false
}
