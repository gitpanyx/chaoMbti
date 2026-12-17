// Package service 媒体文件落盘与校验（冒烟阶段：本地磁盘存储）
package service

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// MediaDir 本地媒体存储目录（相对后端运行目录），由 gin.Static 暴露为 /media
const MediaDir = "storage/media"

// MaxImageBytes / MaxAudioBytes 上传大小上限
const (
	MaxImageBytes = 5 << 20  // 5MB
	MaxAudioBytes = 10 << 20 // 10MB
)

// 扩展名白名单
var allowedImageExt = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true, ".bmp": true,
}
var allowedAudioExt = map[string]bool{
	".mp3": true, ".wav": true, ".m4a": true, ".aac": true, ".ogg": true,
	".webm": true, ".opus": true, ".amr": true, ".silk": true,
}

// MediaResult 上传结果（返回给前端）
type MediaResult struct {
	URL  string `json:"url"`  // 相对访问路径，如 /media/xxx.png
	Kind string `json:"kind"` // image | audio
	Mime string `json:"mime"` // 探测出的 MIME
	Size int64  `json:"size"` // 字节数
}

// SaveMedia 将上传文件校验并落盘到本地，返回可访问的相对 URL
// kind 为 image 或 audio，其他值一律按 image 处理
func SaveMedia(fh *multipart.FileHeader, kind string) (*MediaResult, error) {
	ext := strings.ToLower(filepath.Ext(fh.Filename))

	if kind == "audio" {
		if !allowedAudioExt[ext] {
			return nil, fmt.Errorf("不支持的音频格式：%s", ext)
		}
		if fh.Size > MaxAudioBytes {
			return nil, fmt.Errorf("音频超过 %dMB 限制", MaxAudioBytes>>20)
		}
	} else {
		kind = "image"
		if !allowedImageExt[ext] {
			return nil, fmt.Errorf("不支持的图片格式：%s", ext)
		}
		if fh.Size > MaxImageBytes {
			return nil, fmt.Errorf("图片超过 %dMB 限制", MaxImageBytes>>20)
		}
	}

	src, err := fh.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()

	// magic number 校验：读头部探测真实 MIME，仅对图片强校验（防伪造扩展名）
	head := make([]byte, 512)
	n, _ := io.ReadFull(src, head)
	head = head[:n]
	mime := http.DetectContentType(head)
	if kind == "image" && !strings.HasPrefix(mime, "image/") {
		return nil, fmt.Errorf("文件内容不是有效图片")
	}
	// 校验后把读取位置复位，保证后续完整写入
	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}

	if err := os.MkdirAll(MediaDir, 0o755); err != nil {
		return nil, err
	}
	name := fmt.Sprintf("%d_%s%s", time.Now().UnixNano(), randHex(4), ext)
	dst := filepath.Join(MediaDir, name)

	out, err := os.Create(dst)
	if err != nil {
		return nil, err
	}
	defer out.Close()
	if _, err := io.Copy(out, src); err != nil {
		return nil, err
	}

	return &MediaResult{URL: "/media/" + name, Kind: kind, Mime: mime, Size: fh.Size}, nil
}

// randHex 生成 n 字节的随机十六进制串（用于文件名去重）
func randHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "0000"
	}
	return hex.EncodeToString(b)
}

// FileToDataURI 把本地文件读成 data URI。
// 远程视觉模型无法访问本机 /media 地址，需内联为 base64 才能取到图片。
func FileToDataURI(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	mime := http.DetectContentType(data)
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

// FileToDataURIWithHash 读取本地文件，同时返回 data URI 与其内容 sha256。
// 一次读取即可完成「内联给视觉模型」与「按内容去重缓存」两件事。
func FileToDataURIWithHash(path string) (dataURI, hash string, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", "", err
	}
	mime := http.DetectContentType(data)
	hash = Sha256HexBytes(data)
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data), hash, nil
}
