// Package controller 多模态媒体控制器（冒烟阶段：上传 / OCR / ASR）
package controller

import (
	"net/http"
	"path/filepath"
	"strings"

	"mini-app-backend/service"

	"github.com/gin-gonic/gin"
)

// UploadMedia 媒体上传：multipart/form-data，字段 file，query kind=image|audio
func UploadMedia(c *gin.Context) {
	kind := c.DefaultQuery("kind", "image")

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 1, "msg": "缺少上传文件"})
		return
	}

	res, err := service.SaveMedia(file, kind)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 1, "msg": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": res})
}

// OCRMedia 图片取字：入参 {url}，返回 {text, provider, cached}
func OCRMedia(c *gin.Context) {
	var body struct {
		URL string `json:"url"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || strings.TrimSpace(body.URL) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 1, "msg": "参数错误：缺少 url"})
		return
	}

	// 本地媒体（/media/xxx）转 data URI 内联：远程视觉模型无法访问本机地址
	// 外部 http(s) 地址则原样透传
	// 同时按图片内容 sha256 生成缓存键：同一张图重复取字直接复用，省一次视觉模型调用
	target := body.URL
	var cacheKey string
	if strings.HasPrefix(target, "/") {
		localPath := filepath.Join(service.MediaDir, filepath.Base(target))
		dataURI, hash, err := service.FileToDataURIWithHash(localPath)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"code": 1, "msg": "图片不存在或读取失败"})
			return
		}
		target = dataURI
		cacheKey = hash
	} else {
		// 外部图片：内容无法本地校验，退化为以 URL 文本作为缓存键
		cacheKey = service.Sha256Hex("url:" + target)
	}

	// 命中缓存：直接回放上次识别结果，本次不消耗 token
	if text, provider, ok := service.GetCache(service.CacheKindOCR, cacheKey); ok {
		c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
			"text": text, "provider": provider, "cached": true,
		}})
		return
	}

	text, provider, err := service.OCRText(target)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"code": 1, "msg": "识别失败：" + err.Error()})
		return
	}

	// 仅缓存真实识别结果（Mock 占位不缓存，避免配置好 Key 后仍命中旧占位内容）
	if provider != "mock" {
		service.SetCache(service.CacheKindOCR, cacheKey, text, provider)
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": gin.H{
		"text": text, "provider": provider, "cached": false,
	}})
}

// ASRMedia 语音转文字：multipart/form-data，字段 file
func ASRMedia(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 1, "msg": "缺少音频文件"})
		return
	}

	res, err := service.SaveMedia(file, "audio")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 1, "msg": err.Error()})
		return
	}

	audioPath := filepath.Join(service.MediaDir, filepath.Base(res.URL))
	text, provider, err := service.ASRText(audioPath, file.Filename)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"code": 1, "msg": "识别失败：" + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "ok",
		"data": gin.H{"text": text, "provider": provider, "url": res.URL},
	})
}
